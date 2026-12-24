package diagram

import (
	"fmt"
	"slices"
	"strings"

	"github.com/axiomatic-design-hcl/adhcl/internal/assessment"
	"github.com/axiomatic-design-hcl/adhcl/internal/model"
	"github.com/axiomatic-design-hcl/adhcl/internal/result"
	"github.com/axiomatic-design-hcl/adhcl/internal/selection"
	"github.com/axiomatic-design-hcl/adhcl/internal/validate"
)

// unconditionalSnapshot is the key of the snapshot that has no operating context.
// A context ID always has a dot, so no context ID equals it.
const unconditionalSnapshot = "unconditional"

// masterScopeID is the ID of the assessed scope that holds every leaf FR and leaf DP.
const masterScopeID model.ID = "master"

// Finding tiers. A design finding asks the author to change the design. An evidence
// finding says that support or comparison evidence is missing.
const (
	tierDesign   = "design"
	tierEvidence = "evidence"
)

// Cell codes of a matrix grid.
const (
	cellDiagonal = "D"
	cellCycle    = "C"
	cellCross    = "X"
	cellNone     = "0"
	cellUnknown  = "?"
)

// Snapshot is the assessment of the design under one operating context.
type Snapshot struct {
	ContextID        string                  `json:"context_id,omitempty"`
	WorkloadID       string                  `json:"workload_id,omitempty"`
	Horizon          string                  `json:"horizon,omitempty"`
	ErrorCount       int                     `json:"error_count"`
	WarningCount     int                     `json:"warning_count"`
	FindingCounts    map[string]int          `json:"finding_counts"`
	Findings         []FindingRecord         `json:"findings"`
	SupportGapInf    []int                   `json:"support_gap_inf"`
	VerifiedCriteria []string                `json:"verified_criteria"`
	MatrixOrder      []string                `json:"matrix_order"`
	Matrices         map[string]MatrixRecord `json:"matrices"`
	Master           MatrixRecord            `json:"master"`
	Impacts          map[string]ImpactRecord `json:"impacts"`
}

// FindingRecord is one diagnostic with its tier and source location.
type FindingRecord struct {
	Code     string `json:"code"`
	Tier     string `json:"tier"`
	Severity string `json:"severity"`
	Subject  string `json:"subject"`
	Message  string `json:"message"`
	Loc      string `json:"loc"`
}

// MatrixRecord is the assessed FR and DP matrix of one scope, in design order. Stages group
// the DPs that can be built side by side. Trials hold one assessment for each known cross
// influence of a sibling scope, taken as if that influence had no effect.
// Junction is provisional when the classifier gave the scope no junction.
type MatrixRecord struct {
	Scope                string        `json:"scope"`
	Label                string        `json:"label"`
	Classification       string        `json:"classification"`
	Junction             string        `json:"junction"`
	JunctionProvisional  bool          `json:"junction_provisional"`
	HasKnownCycle        bool          `json:"has_known_cycle"`
	Cycles               [][]string    `json:"cycles"`
	OrderedDPs           []string      `json:"ordered_dps"`
	OrderedFRs           []string      `json:"ordered_frs"`
	Stages               [][]string    `json:"stages"`
	Grid                 [][]string    `json:"grid"`
	Conflicts            [][2]string   `json:"conflicts,omitempty"`
	TotalCells           int           `json:"total_cells"`
	MaterialCount        int           `json:"material_count"`
	ZeroCount            int           `json:"zero_count"`
	UnknownCount         int           `json:"unknown_count"`
	OffDiagMaterialCount int           `json:"off_diag_material_count"`
	Trials               []TrialRecord `json:"trials,omitempty"`
}

// TrialRecord is a scope assessed without the influence of FromDP on ToFR.
type TrialRecord struct {
	FromDP         string     `json:"from_dp"`
	ToFR           string     `json:"to_fr"`
	Classification string     `json:"classification"`
	Cycles         [][]string `json:"cycles"`
	OrderedDPs     []string   `json:"ordered_dps"`
	OrderedFRs     []string   `json:"ordered_frs"`
}

// ImpactRecord is the change impact of one active DP.
type ImpactRecord struct {
	AffectedFRs []string `json:"affected_frs"`
	PossibleFRs []string `json:"possible_frs"`
	Needs       []string `json:"needs"`
	Scenarios   []string `json:"scenarios"`
	Modules     []string `json:"modules"`
	PVs         []string `json:"pvs"`
}

// snapshots builds one snapshot for each run that has an assessment, keyed by the key
// of the run. It also lists every run for the context switcher: unconditional first,
// then the declared contexts in authored order. A run whose assessment is blocked is
// listed as unavailable and has no snapshot. A declared context without a run is not listed.
func (b *builder) snapshots(runs []Run) (map[string]Snapshot, []NavContext) {
	snapshots := make(map[string]Snapshot, len(runs))
	contexts := make([]NavContext, 0, len(runs))
	for _, key := range b.snapshotKeys() {
		index := slices.IndexFunc(runs, func(run Run) bool { return run.Key == key })
		if index < 0 {
			continue
		}
		contexts = append(contexts, navContextOf(runs[index]))
		if runs[index].Result.Snapshot != nil {
			snapshots[key] = b.snapshot(runs[index].Result)
		}
	}
	return snapshots, contexts
}

// snapshotKeys lists the snapshot keys in switcher order.
func (b *builder) snapshotKeys() []string {
	keys := []string{unconditionalSnapshot}
	for _, context := range b.core.Contexts {
		keys = append(keys, string(context.ID))
	}
	return keys
}

func navContextOf(run Run) NavContext {
	context := NavContext{Key: run.Key, Label: run.Key[strings.LastIndex(run.Key, ".")+1:], Available: run.Result.Snapshot != nil}
	if run.Key != unconditionalSnapshot {
		context.ID = run.Key
	}
	if !context.Available && len(run.Result.Findings) > 0 {
		context.Reason = run.Result.Findings[0].Message
	}
	return context
}

// snapshot builds the snapshot of one assessed run.
func (b *builder) snapshot(res validate.Result) Snapshot {
	selected := res.Snapshot
	snapshot := Snapshot{
		ContextID:        string(selected.Context),
		WorkloadID:       string(selected.Workload),
		Horizon:          selected.Horizon,
		VerifiedCriteria: snapshotIDs(assessment.VerifiedCriteria(selected)),
		Impacts:          impactRecords(selected, res.Scopes),
	}
	b.addFindings(&snapshot, res)
	b.addMatrices(&snapshot, res.Scopes)
	return snapshot
}

// --- Findings ---

// findingTier gives the tier of a finding code: evidence for the codes that report
// missing support or comparison evidence, design for every other code.
func findingTier(code string) string {
	switch code {
	case result.CodeSupportGap, result.CodeUnresolvedFeasibility, result.CodeInfeasibleCandidate,
		result.CodeInvalidEvidence, result.CodeIncomparableEvidence:
		return tierEvidence
	}
	return tierDesign
}

// gapKey identifies the support gap finding of one influence by its subject and message.
type gapKey struct{ subject, message string }

// addFindings counts every finding, lists the findings except the influence support
// gaps, and records the index of each influence that has a support gap.
func (b *builder) addFindings(snapshot *Snapshot, res validate.Result) {
	snapshot.FindingCounts = map[string]int{}
	snapshot.Findings = []FindingRecord{}
	snapshot.SupportGapInf = []int{}
	influences := influenceGapKeys(res.Snapshot)
	isInfluenceGap := make(map[gapKey]bool, len(influences))
	for _, key := range influences {
		isInfluenceGap[key] = true
	}
	reported := map[gapKey]bool{}
	for _, finding := range res.Findings {
		snapshot.FindingCounts[finding.Code]++
		switch finding.Severity {
		case result.Error:
			snapshot.ErrorCount++
		case result.Warning:
			snapshot.WarningCount++
		}
		if key := (gapKey{finding.Subject, finding.Message}); finding.Code == result.CodeSupportGap && isInfluenceGap[key] {
			reported[key] = true
			continue
		}
		snapshot.Findings = append(snapshot.Findings, b.findingRecord(finding))
	}
	for idx, key := range influences {
		if reported[key] {
			snapshot.SupportGapInf = append(snapshot.SupportGapInf, idx)
		}
	}
}

func (b *builder) findingRecord(finding result.Finding) FindingRecord {
	record := FindingRecord{
		Code:     finding.Code,
		Tier:     findingTier(finding.Code),
		Severity: string(finding.Severity),
		Subject:  finding.Subject,
		Message:  finding.Message,
	}
	if finding.Range != nil {
		record.Loc = b.location(*finding.Range)
	}
	return record
}

// influenceGapKeys returns, for each influence record of the payload, the subject and
// message that assessment.SupportGaps gives it when it has no reviewed support. The
// records are the influences expanded to one record for each active source DP, in
// authored order, so the position in the result is the idx of the record. The message
// belongs to the key because one block with several source DPs reports a gap for
// each source DP that has no premise of its own.
func influenceGapKeys(snapshot *selection.Snapshot) []gapKey {
	var keys []gapKey
	for _, influence := range snapshot.Graph.Core.Influences {
		subject := fmt.Sprintf("%s:%d-%d", influence.File, influence.Range.Start.Line, influence.Range.End.Line)
		for _, from := range influence.From {
			if !snapshot.ActiveDPs[from.Target] {
				continue
			}
			message := fmt.Sprintf("The claimed influence from %s to %s has no reviewed support.", from.Target, influence.To.Target)
			keys = append(keys, gapKey{subject, message})
		}
	}
	return keys
}

// --- Matrices ---

func (b *builder) addMatrices(snapshot *Snapshot, scopes []assessment.ScopeResult) {
	siblings, master := b.orderedScopes(scopes)
	snapshot.MatrixOrder = make([]string, 0, len(siblings))
	snapshot.Matrices = make(map[string]MatrixRecord, len(siblings))
	for _, scope := range siblings {
		id := string(scope.Matrix.Scope)
		snapshot.MatrixOrder = append(snapshot.MatrixOrder, id)
		record := b.matrixRecord(scope)
		record.Trials = trialRecords(scope)
		snapshot.Matrices[id] = record
	}
	snapshot.Master = b.matrixRecord(master)
}

// orderedScopes returns the assessed sibling scopes in hierarchy order and the master scope.
func (b *builder) orderedScopes(scopes []assessment.ScopeResult) ([]*assessment.ScopeResult, *assessment.ScopeResult) {
	byID := make(map[model.ID]*assessment.ScopeResult, len(scopes))
	for i := range scopes {
		byID[scopes[i].Matrix.Scope] = &scopes[i]
	}
	var ordered []*assessment.ScopeResult
	seen := map[model.ID]bool{}
	var walk func(model.ID)
	walk = func(scope model.ID) {
		if seen[scope] {
			return
		}
		seen[scope] = true
		if scoped := byID[scope]; scoped != nil {
			ordered = append(ordered, scoped)
		}
		set, ok := b.graph.SiblingSet(scope)
		if !ok {
			return
		}
		for _, fr := range set.FRs {
			for _, dp := range set.DPs {
				if b.controls(dp, fr) {
					walk(dp)
				}
			}
		}
	}
	walk(b.graph.Design)
	var master *assessment.ScopeResult
	for i := range scopes {
		scope := &scopes[i]
		switch {
		case seen[scope.Matrix.Scope]:
		case scope.Matrix.Scope == masterScopeID:
			master = scope
		default:
			ordered = append(ordered, scope)
		}
	}
	return ordered, master
}

func (b *builder) matrixLabel(id model.ID) string {
	switch {
	case id == masterScopeID:
		return "All leaf FRs and leaf DPs"
	case id == b.graph.Design:
		return "Level 1"
	}
	parent := string(id)
	if alias := b.aliases[id]; alias != "" {
		parent = alias
	}
	return fmt.Sprintf("Level %d, under %s", b.depths[id], parent)
}

func (b *builder) matrixRecord(scope *assessment.ScopeResult) MatrixRecord {
	id := scope.Matrix.Scope
	frs, dps := assessment.DisplayAxes(*scope)
	record := MatrixRecord{
		Scope:          string(id),
		Label:          b.matrixLabel(id),
		Classification: string(scope.Classification),
		HasKnownCycle:  len(scope.Cycles) > 0,
		Cycles:         snapshotIDLists(scope.Cycles),
		OrderedDPs:     snapshotIDs(dps),
		OrderedFRs:     snapshotIDs(frs),
		Stages:         snapshotIDLists(assessment.BuildStages(*scope)),
		Grid:           make([][]string, 0, len(frs)),
		TotalCells:     len(frs) * len(dps),
	}
	coder := newCellCoder(scope)
	for _, fr := range frs {
		row := make([]string, 0, len(dps))
		for _, dp := range dps {
			cell := scope.Matrix.Cell(fr, dp)
			code := coder.code(fr, dp, cell.Effect)
			if cell.Conflict {
				record.Conflicts = append(record.Conflicts, [2]string{string(fr), string(dp)})
			}
			record.count(code)
			row = append(row, code)
		}
		record.Grid = append(record.Grid, row)
	}
	record.chooseJunction(scope.Classification)
	return record
}

// trialRecords assesses a paired scope once without each of its known cross influences.
func trialRecords(scope *assessment.ScopeResult) []TrialRecord {
	if len(scope.Pairing) == 0 {
		return nil
	}
	var records []TrialRecord
	frs, dps := assessment.DisplayAxes(*scope)
	for _, fr := range frs {
		for _, dp := range dps {
			cell := scope.Matrix.Cell(fr, dp)
			if scope.Pairing[fr] == dp || cell.Effect != assessment.EffectMaterial || cell.Conflict {
				continue
			}
			trial := assessment.WithoutInfluence(*scope, fr, dp)
			trialFRs, trialDPs := assessment.DisplayAxes(trial)
			records = append(records, TrialRecord{
				FromDP:         string(dp),
				ToFR:           string(fr),
				Classification: string(trial.Classification),
				Cycles:         snapshotIDLists(trial.Cycles),
				OrderedDPs:     snapshotIDs(trialDPs),
				OrderedFRs:     snapshotIDs(trialFRs),
			})
		}
	}
	return records
}

// count adds one cell to the counts of the matrix.
func (m *MatrixRecord) count(code string) {
	switch code {
	case cellDiagonal:
		m.MaterialCount++
	case cellCycle, cellCross:
		m.MaterialCount++
		m.OffDiagMaterialCount++
	case cellNone:
		m.ZeroCount++
	case cellUnknown:
		m.UnknownCount++
	}
}

// chooseJunction takes the junction from the classification. An unresolved scope has
// none, so a provisional junction follows from what the cells show: F for a known cycle,
// C for a known cross effect, and S otherwise.
func (m *MatrixRecord) chooseJunction(classification assessment.Classification) {
	if junction := assessment.Junction(classification); junction != "" {
		m.Junction = junction
		return
	}
	m.JunctionProvisional = true
	switch {
	case m.HasKnownCycle:
		m.Junction = "F"
	case m.OffDiagMaterialCount > 0:
		m.Junction = "C"
	default:
		m.Junction = "S"
	}
}

// cellCoder gives the code of each cell of one scope.
type cellCoder struct {
	pairing map[model.ID]model.ID
	cycleOf map[model.ID]int // DP -> index of its cycle
}

func newCellCoder(scope *assessment.ScopeResult) cellCoder {
	coder := cellCoder{pairing: scope.Pairing, cycleOf: map[model.ID]int{}}
	for i, cycle := range scope.Cycles {
		for _, dp := range cycle {
			coder.cycleOf[dp] = i
		}
	}
	return coder
}

// code gives D for a material effect of the paired DP, C for any other material effect
// between two DPs of one cycle, X for any other material effect, 0 for no effect, and
// ? for an unknown effect, an unresolved cell, or a conflict.
func (c cellCoder) code(fr, dp model.ID, effect assessment.Effect) string {
	switch effect {
	case assessment.EffectNone:
		return cellNone
	case assessment.EffectMaterial:
		paired := c.pairing[fr]
		switch {
		case paired == dp:
			return cellDiagonal
		case c.sameCycle(paired, dp):
			return cellCycle
		}
		return cellCross
	}
	return cellUnknown
}

func (c cellCoder) sameCycle(a, b model.ID) bool {
	first, okFirst := c.cycleOf[a]
	second, okSecond := c.cycleOf[b]
	return okFirst && okSecond && first == second
}

// --- Impacts ---

func impactRecords(snapshot *selection.Snapshot, scopes []assessment.ScopeResult) map[string]ImpactRecord {
	impacts := assessment.ImpactsAll(snapshot, scopes)
	records := make(map[string]ImpactRecord, len(impacts))
	for _, impact := range impacts {
		records[impact.DP] = ImpactRecord{
			AffectedFRs: nonNilList(impact.Affected),
			PossibleFRs: nonNilList(impact.Possible),
			Needs:       nonNilList(impact.Needs),
			Scenarios:   nonNilList(impact.Scenarios),
			Modules:     nonNilList(impact.Modules),
			PVs:         nonNilList(impact.PVs),
		}
	}
	return records
}

// nonNilList makes an absent list an empty list, so that it marshals as an array.
func nonNilList(list []string) []string {
	if list == nil {
		return []string{}
	}
	return list
}

func snapshotIDs(ids []model.ID) []string {
	list := make([]string, 0, len(ids))
	for _, id := range ids {
		list = append(list, string(id))
	}
	return list
}

func snapshotIDLists(groups [][]model.ID) [][]string {
	lists := make([][]string, 0, len(groups))
	for _, group := range groups {
		lists = append(lists, snapshotIDs(group))
	}
	return lists
}
