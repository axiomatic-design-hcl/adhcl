package diagram

import (
	"fmt"
	"slices"
	"strings"

	"github.com/axiomatic-design-hcl/adhcl/internal/assessment"
	"github.com/axiomatic-design-hcl/adhcl/internal/model"
)

const (
	// candidateInfix sits between a decision ID and the short name of its candidate.
	candidateInfix = ".candidate."
	// estimateSeparator joins the estimates of one candidate, one per evidence block.
	estimateSeparator = "; "
)

// RTMView is the view of diagram D6. It has one row for each criterion of each active FR.
type RTMView struct {
	Rows     []RTMRow
	Complete int // rows whose chain reaches a scenario with evidence
}

// RTMRow follows one criterion from the need to the evidence. Empty lists are gaps.
type RTMRow struct {
	FR           Ref
	Parent       Ref // parent DP of the FR; empty ID when the FR has none
	Needs        []Ref
	Stakeholders []Ref
	Constraints  []Ref
	Criterion    Ref // empty ID when the FR has no criterion
	Condition    string
	DPs          []Ref
	Modules      []Ref
	PVs          []Ref
	Scenarios    []RTMScenario
	Complete     bool
}

// RTMScenario is one scenario that verifies the row. Evidence is empty when no
// evidence block names the scenario.
type RTMScenario struct {
	Scenario Ref
	Evidence []RTMEvidence
}

// RTMEvidence is one evidence block with its estimate from the assessment, if any.
type RTMEvidence struct {
	Evidence Ref
	Estimate string
}

// HasData reports whether D6 has anything to draw.
func (v RTMView) HasData() bool { return len(v.Rows) > 0 }

// rtm has one row for each criterion of each active FR. An FR with no criterion keeps one
// row with no criterion, so that the missing criterion stays visible.
func (b *builder) rtm() RTMView {
	var view RTMView
	for i := range b.core.FRs {
		fr := &b.core.FRs[i]
		if !b.isActiveFR(fr.ID) {
			continue
		}
		for _, row := range b.rtmRowsOf(fr) {
			view.Rows = append(view.Rows, row)
			if row.Complete {
				view.Complete++
			}
		}
	}
	return view
}

func (b *builder) rtmRowsOf(fr *model.FR) []RTMRow {
	if len(fr.Criteria) == 0 {
		return []RTMRow{b.rtmRow(fr, nil)}
	}
	rows := make([]RTMRow, 0, len(fr.Criteria))
	for i := range fr.Criteria {
		rows = append(rows, b.rtmRow(fr, &fr.Criteria[i]))
	}
	return rows
}

func (b *builder) rtmRow(fr *model.FR, criterion *model.Criterion) RTMRow {
	needs := b.needs[fr.ID].Needs
	realizing := b.realizingDPs(fr.ID)
	row := RTMRow{
		FR:           b.ref(fr.ID),
		Parent:       b.parentRef(fr),
		Needs:        b.refs(needs),
		Stakeholders: b.modelRefs(b.stakeholdersOf(needs)),
		Constraints:  b.modelRefs(fr.BoundedBy),
		DPs:          b.refs(b.activeControllers(fr.ID)),
		Modules:      b.refs(b.modulesRealizing(realizing)),
		PVs:          b.refs(b.pvsRealizing(realizing)),
	}
	if criterion != nil {
		row.Criterion = b.ref(criterion.ID)
		row.Condition = criterionCondition(criterion)
		row.Scenarios = b.rtmScenarios(criterion.ID)
	}
	row.Complete = isCompleteRow(row)
	return row
}

// isCompleteRow reports whether the chain from criterion to evidence has no gap. Validation
// gives every active FR a need, so the need needs no check.
func isCompleteRow(row RTMRow) bool {
	return row.Criterion.ID != "" && len(row.DPs) > 0 && len(row.Modules)+len(row.PVs) > 0 &&
		slices.ContainsFunc(row.Scenarios, hasEvidence)
}

func hasEvidence(scenario RTMScenario) bool { return len(scenario.Evidence) > 0 }

func (b *builder) parentRef(fr *model.FR) Ref {
	if fr.Parent == nil {
		return Ref{}
	}
	return b.ref(fr.Parent.Target)
}

// criterionCondition states the acceptance condition: the metric predicate of an
// operational criterion, or the statement of a qualitative one.
func criterionCondition(c *model.Criterion) string {
	if predicate := criterionPredicate(c); predicate != "" {
		return predicate
	}
	return text(c.Statement)
}

// stakeholdersOf lists the stakeholders of the needs, in the authored order of the needs.
func (b *builder) stakeholdersOf(needs []model.ID) []model.Ref {
	var stakeholders []model.Ref
	for i := range b.core.Needs {
		need := &b.core.Needs[i]
		if need.Stakeholder == nil || !slices.Contains(needs, need.ID) {
			continue
		}
		if !containsRef(stakeholders, need.Stakeholder.Target) {
			stakeholders = append(stakeholders, *need.Stakeholder)
		}
	}
	return stakeholders
}

// activeControllers lists the active DPs that control the FR, in authored order.
func (b *builder) activeControllers(fr model.ID) []model.ID {
	var dps []model.ID
	for i := range b.core.DPs {
		dp := &b.core.DPs[i]
		if b.isActiveDP(dp.ID) && containsRef(dp.Controls, fr) {
			dps = append(dps, dp.ID)
		}
	}
	return dps
}

// realizingDPs is the set of active DPs whose modules and PVs realize an FR: its controllers
// and their active leaf descendants.
func (b *builder) realizingDPs(fr model.ID) map[model.ID]bool {
	realizing := map[model.ID]bool{}
	visited := map[model.ID]bool{}
	for _, dp := range b.activeControllers(fr) {
		realizing[dp] = true
		b.addLeafDescendants(dp, visited, realizing)
	}
	return realizing
}

// addLeafDescendants adds the active leaf DPs below the DP to leaves. Each DP is visited
// once, so a cycle stops.
func (b *builder) addLeafDescendants(dp model.ID, visited, leaves map[model.ID]bool) {
	if visited[dp] {
		return
	}
	visited[dp] = true
	for _, child := range b.graph.Children[dp] {
		if !b.isActiveFR(child) {
			continue
		}
		for _, descendant := range b.activeControllers(child) {
			if b.isLeafDP(descendant) {
				leaves[descendant] = true
			}
			b.addLeafDescendants(descendant, visited, leaves)
		}
	}
}

// isLeafDP reports whether no active FR has the DP as its parent.
func (b *builder) isLeafDP(dp model.ID) bool {
	return !slices.ContainsFunc(b.graph.Children[dp], b.isActiveFR)
}

func (b *builder) modulesRealizing(dps map[model.ID]bool) []model.ID {
	var ids []model.ID
	for i := range b.core.Modules {
		if realizesAny(b.core.Modules[i].Realizes.Items, dps) {
			ids = append(ids, b.core.Modules[i].ID)
		}
	}
	return ids
}

func (b *builder) pvsRealizing(dps map[model.ID]bool) []model.ID {
	var ids []model.ID
	for i := range b.core.PVs {
		if realizesAny(b.core.PVs[i].Realizes, dps) {
			ids = append(ids, b.core.PVs[i].ID)
		}
	}
	return ids
}

func realizesAny(refs []model.Ref, dps map[model.ID]bool) bool {
	return slices.ContainsFunc(refs, func(ref model.Ref) bool { return dps[ref.Target] })
}

// rtmScenarios lists the scenarios that verify the criterion, in authored order. A scenario
// verifies criteria only, never an FR.
func (b *builder) rtmScenarios(criterion model.ID) []RTMScenario {
	var scenarios []RTMScenario
	for i := range b.core.Scenarios {
		sc := &b.core.Scenarios[i]
		if containsRef(sc.Verifies.Items, criterion) {
			scenarios = append(scenarios, RTMScenario{Scenario: b.ref(sc.ID), Evidence: b.rtmEvidenceOf(sc.ID)})
		}
	}
	return scenarios
}

func (b *builder) rtmEvidenceOf(scenario model.ID) []RTMEvidence {
	var evidence []RTMEvidence
	for i := range b.core.Evidence {
		block := &b.core.Evidence[i]
		if block.Scenario.Target == scenario {
			evidence = append(evidence, RTMEvidence{Evidence: b.ref(block.ID), Estimate: b.estimateOf(block.ID)})
		}
	}
	return evidence
}

// estimateOf returns the estimate of one evidence block, or an empty string when the
// assessment has none.
func (b *builder) estimateOf(evidence model.ID) string {
	for _, result := range b.res.Candidates {
		for _, estimate := range result.Evidence {
			if estimate.Evidence == evidence {
				return estimateText(estimate)
			}
		}
	}
	return ""
}

func estimateText(e assessment.EvidenceEstimate) string {
	return fmt.Sprintf("best %s, worst %s", information(e.Best), information(e.Worst))
}

// TradeView is the view of diagram D12. It has one study for each decision.
type TradeView struct {
	Studies []TradeStudy
}

// TradeStudy compares the candidates of one decision against the FRs it addresses.
type TradeStudy struct {
	Decision    Ref
	Why         string
	Provisional bool
	Columns     []TradeColumn
	Rows        []TradeRow
}

// TradeColumn is one candidate. Estimate is empty when the assessment has no estimate.
type TradeColumn struct {
	Candidate   Ref
	Selected    bool
	Version     string
	Context     []Ref
	Workload    []Ref
	Horizon     string
	Basis       string // basis of the candidate's information block; empty when it has none
	Evidence    []Ref
	Feasibility string
	Estimate    string
}

// TradeRow is one FR that the decision addresses. Cells follow the study columns.
type TradeRow struct {
	FR       Ref
	Criteria []Ref
	Cells    []TradeCell
}

// TradeCell lists the DPs of one candidate that control the row's FR.
type TradeCell struct {
	DPs []TradeDP
}

// TradeDP is one DP in a cell. Inactive DPs are shown dashed.
type TradeDP struct {
	DP       Ref
	Inactive bool
}

// HasData reports whether D12 has anything to draw.
func (v TradeView) HasData() bool { return len(v.Studies) > 0 }

func (b *builder) trades() TradeView {
	var view TradeView
	for i := range b.core.Decisions {
		view.Studies = append(view.Studies, b.tradeStudy(&b.core.Decisions[i]))
	}
	return view
}

func (b *builder) tradeStudy(d *model.Decision) TradeStudy {
	study := TradeStudy{
		Decision:    b.ref(d.ID),
		Why:         text(d.Why),
		Provisional: d.Provisional != nil && *d.Provisional,
	}
	for i := range d.Candidates {
		study.Columns = append(study.Columns, b.tradeColumn(d, &d.Candidates[i]))
	}
	for _, fr := range d.Addresses {
		study.Rows = append(study.Rows, b.tradeRow(d, fr.Target))
	}
	return study
}

// tradeColumn takes the context, workload, and horizon of the candidate, and falls back
// to the decision's values when the candidate has none.
func (b *builder) tradeColumn(d *model.Decision, c *model.Candidate) TradeColumn {
	result := b.candidateResult(c.ID)
	return TradeColumn{
		Candidate:   b.ref(c.ID),
		Selected:    c.ID == selectedCandidate(d),
		Version:     text(c.Version),
		Context:     b.modelRefs(fallbackRef(c.Context, d.Context)),
		Workload:    b.modelRefs(fallbackRef(c.Workload, d.Workload)),
		Horizon:     fallbackText(c.Horizon, d.Horizon),
		Basis:       informationBasis(c.Information),
		Evidence:    b.refs(b.evidenceFor(c.ID)),
		Feasibility: result.Feasibility,
		Estimate:    candidateEstimate(result),
	}
}

// selectedCandidate returns the ID of the candidate that the decision selects, or the empty
// ID when it selects none. It follows the candidate ID form decision.D.candidate.C.
func selectedCandidate(d *model.Decision) model.ID {
	if d.Selected == nil {
		return ""
	}
	return model.ID(string(d.ID) + candidateInfix + *d.Selected)
}

func informationBasis(information *model.Information) string {
	if information == nil {
		return ""
	}
	return string(information.Basis)
}

func fallbackRef(own, fallback *model.Ref) []model.Ref {
	switch {
	case own != nil:
		return []model.Ref{*own}
	case fallback != nil:
		return []model.Ref{*fallback}
	}
	return nil
}

func fallbackText(own, fallback *string) string {
	if own != nil {
		return *own
	}
	return text(fallback)
}

func (b *builder) candidateResult(candidate model.ID) assessment.CandidateResult {
	for _, result := range b.res.Candidates {
		if result.Candidate == candidate {
			return result
		}
	}
	return assessment.CandidateResult{}
}

func candidateEstimate(result assessment.CandidateResult) string {
	texts := make([]string, 0, len(result.Evidence))
	for _, estimate := range result.Evidence {
		texts = append(texts, estimateText(estimate))
	}
	return strings.Join(texts, estimateSeparator)
}

func (b *builder) evidenceFor(candidate model.ID) []model.ID {
	var ids []model.ID
	for i := range b.core.Evidence {
		if b.core.Evidence[i].Candidate.Target == candidate {
			ids = append(ids, b.core.Evidence[i].ID)
		}
	}
	return ids
}

func (b *builder) tradeRow(d *model.Decision, fr model.ID) TradeRow {
	row := TradeRow{FR: b.ref(fr), Criteria: b.refs(b.criterionIDs(fr))}
	for i := range d.Candidates {
		row.Cells = append(row.Cells, b.tradeCell(&d.Candidates[i], fr))
	}
	return row
}

func (b *builder) criterionIDs(fr model.ID) []model.ID {
	record := b.frs[fr]
	if record == nil {
		return nil
	}
	ids := make([]model.ID, 0, len(record.Criteria))
	for _, criterion := range record.Criteria {
		ids = append(ids, criterion.ID)
	}
	return ids
}

// tradeCell lists the candidate's DPs that control the FR. Inactive DPs stay in the cell
// and are marked, so that the reader sees why the candidate is not active.
func (b *builder) tradeCell(c *model.Candidate, fr model.ID) TradeCell {
	var cell TradeCell
	for _, dp := range c.DPs {
		if b.controls(dp.Target, fr) {
			cell.DPs = append(cell.DPs, TradeDP{DP: b.ref(dp.Target), Inactive: !b.isActiveDP(dp.Target)})
		}
	}
	return cell
}

func (b *builder) isActiveFR(id model.ID) bool { return b.res.Snapshot.ActiveFRs[id] }
