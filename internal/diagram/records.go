package diagram

import (
	"fmt"
	"math/big"
	"strings"

	"github.com/hashicorp/hcl/v2"

	"github.com/axiomatic-design-hcl/adhcl/internal/model"
)

// Payload is the one JSON document that the page embeds. The field order is the key order of
// the JSON, so the bytes are the same for the same design. Every list is in authored order.
type Payload struct {
	Language           string                  `json:"language"`
	Fingerprint        string                  `json:"fingerprint"`
	Files              []string                `json:"files"`
	Design             DesignRecord            `json:"design"`
	Sources            []SourceRecord          `json:"sources"`
	Workloads          []WorkloadRecord        `json:"workloads"`
	Assumptions        []AssumptionRecord      `json:"assumptions"`
	Contexts           []ContextRecord         `json:"contexts"`
	Stakeholders       []StakeholderRecord     `json:"stakeholders"`
	Needs              []NeedRecord            `json:"needs"`
	Constraints        []ConstraintRecord      `json:"constraints"`
	FRs                []FRRecord              `json:"frs"`
	DPs                []DPRecord              `json:"dps"`
	ActiveFRIDs        []string                `json:"active_fr_ids"`
	ActiveDPIDs        []string                `json:"active_dp_ids"`
	LeafFRIDs          []string                `json:"leaf_fr_ids"`
	LeafDPIDs          []string                `json:"leaf_dp_ids"`
	Decisions          []DecisionRecord        `json:"decisions"`
	Couplings          []CouplingRecord        `json:"couplings"`
	States             []StateRecord           `json:"states"`
	Modules            []ModuleRecord          `json:"modules"`
	Flows              []FlowRecord            `json:"flows"`
	Scenarios          []ScenarioRecord        `json:"scenarios"`
	PVs                []PVRecord              `json:"pvs"`
	Influences         []ActiveInfluenceRecord `json:"influences"`
	InactiveInfluences []InfluenceRecord       `json:"inactive_influences"`
	Cells              []CellsRecord           `json:"cells"`
	Expects            []ExpectRecord          `json:"expects"`
	Snapshots          map[string]Snapshot     `json:"snapshots"`
	Nav                Nav                     `json:"nav"`
	Guide              Guide                   `json:"guide"`
	SourceTexts        []SourceText            `json:"source_texts"`
}

// Header is the common start of every authored record. A criterion or a candidate is nested in
// its owner and has no block type.
type Header struct {
	BlockType string   `json:"block_type,omitempty"`
	File      string   `json:"file"`
	Line      int      `json:"line"`
	EndLine   int      `json:"end_line"`
	Loc       string   `json:"loc"`
	ID        string   `json:"id"`
	Label     string   `json:"label"`
	Alias     string   `json:"alias,omitempty"`
	Origin    string   `json:"origin,omitempty"`
	Cites     []string `json:"cites,omitempty"`
}

// DesignRecord is the selected design root.
type DesignRecord struct {
	Header
	Boundary string `json:"boundary"`
	Level    string `json:"level,omitempty"`
	Workload string `json:"workload,omitempty"`
}

// SourceRecord is a source document.
type SourceRecord struct {
	Header
	Title string `json:"title"`
	URL   string `json:"url,omitempty"`
	DOI   string `json:"doi,omitempty"`
	Pages string `json:"pages,omitempty"`
}

// WorkloadRecord is an input population and exposure.
type WorkloadRecord struct {
	Header
	Description string `json:"description"`
}

// AssumptionRecord is a premise that the design asserts.
type AssumptionRecord struct {
	Header
	Statement string `json:"statement"`
	Status    string `json:"status,omitempty"`
}

// ContextRecord is a named operating condition.
type ContextRecord struct {
	Header
	Description string   `json:"description"`
	Assumes     []string `json:"assumes,omitempty"`
	Excludes    []string `json:"excludes,omitempty"`
	Workload    string   `json:"workload,omitempty"`
}

// StakeholderRecord is an affected person or group.
type StakeholderRecord struct {
	Header
	Role string `json:"role"`
}

// NeedRecord is a desired stakeholder outcome.
type NeedRecord struct {
	Header
	Statement   string `json:"statement"`
	Why         string `json:"why,omitempty"`
	Stakeholder string `json:"stakeholder,omitempty"`
}

// ConstraintRecord is a limit on acceptable solutions.
type ConstraintRecord struct {
	Header
	Statement string `json:"statement"`
	Kind      string `json:"kind,omitempty"`
}

// StateRecord is information that leaf controls own or read.
type StateRecord struct {
	Header
	Description string `json:"description"`
}

// FRRecord is a functional requirement. Need is absent when the FR omits the list.
type FRRecord struct {
	Header
	Statement      string            `json:"statement"`
	Need           *[]string         `json:"need,omitempty"`
	Parent         string            `json:"parent,omitempty"`
	BoundedBy      []string          `json:"bounded_by"`
	Criteria       []CriterionRecord `json:"criteria"`
	DirectNeeds    []string          `json:"direct_needs"`
	InheritedNeeds []string          `json:"inherited_needs"`
	InheritedFrom  []string          `json:"inherited_from,omitempty"`
	IsLeaf         bool              `json:"is_leaf"`
	Number         string            `json:"number,omitempty"`
}

// CriterionRecord is an acceptance condition of one FR. Predicate is empty for a qualitative criterion.
type CriterionRecord struct {
	Header
	FR            string `json:"fr"`
	Statement     string `json:"statement,omitempty"`
	Predicate     string `json:"predicate,omitempty"`
	Under         string `json:"under,omitempty"`
	AllocatedFrom string `json:"allocated_from,omitempty"`
}

// DPRecord is a design parameter. OwnsState is absent when the DP omits the list, and an
// empty list when the DP declares it empty. Number is empty for an inactive DP.
type DPRecord struct {
	Header
	Controls       []string  `json:"controls"`
	Responsibility string    `json:"responsibility"`
	Decision       string    `json:"decision"`
	Why            string    `json:"why,omitempty"`
	Role           string    `json:"role,omitempty"`
	OwnsState      *[]string `json:"owns_state,omitempty"`
	ReadsState     []string  `json:"reads_state,omitempty"`
	BoundedBy      []string  `json:"bounded_by,omitempty"`
	HoldsIf        []string  `json:"holds_if,omitempty"`
	ChildrenFRs    []string  `json:"children_frs"`
	IsLeaf         bool      `json:"is_leaf"`
	Number         string    `json:"number,omitempty"`
}

// DecisionRecord is a comparison of candidates for the same outcomes.
type DecisionRecord struct {
	Header
	Addresses   []string          `json:"addresses"`
	Selected    string            `json:"selected,omitempty"`
	Provisional bool              `json:"provisional,omitempty"`
	Why         string            `json:"why,omitempty"`
	Context     string            `json:"context,omitempty"`
	Workload    string            `json:"workload,omitempty"`
	Horizon     string            `json:"horizon,omitempty"`
	Candidates  []CandidateRecord `json:"candidates"`
}

// CandidateRecord is one alternative of a decision. Feasibility is the assessed result.
type CandidateRecord struct {
	Header
	Decision    string             `json:"decision"`
	DPs         []string           `json:"dps"`
	Version     string             `json:"version,omitempty"`
	Information *InformationRecord `json:"information,omitempty"`
	Feasibility string             `json:"feasibility,omitempty"`
}

// InformationRecord is the information block of a candidate.
type InformationRecord struct {
	Basis    string   `json:"basis"`
	Evidence []string `json:"evidence,omitempty"`
}

// CouplingRecord is residual coupling in one sibling set, with its feedback contract.
type CouplingRecord struct {
	Header
	Scope           string   `json:"scope"`
	Affects         []string `json:"affects,omitempty"`
	Reason          string   `json:"reason"`
	Condition       string   `json:"condition,omitempty"`
	Decision        string   `json:"decision,omitempty"`
	ResidualRisk    string   `json:"residual_risk,omitempty"`
	IterationBound  string   `json:"iteration_bound,omitempty"`
	Convergence     string   `json:"convergence,omitempty"`
	Stopping        string   `json:"stopping,omitempty"`
	FailureBehavior string   `json:"failure_behavior,omitempty"`
	NormalPractice  *bool    `json:"normal_practice,omitempty"`
}

// ModuleRecord is a realization module or a composite module. OwnsState follows the presence
// rule of DPRecord.
type ModuleRecord struct {
	Header
	Realizes         []string  `json:"realizes"`
	Contains         []string  `json:"contains,omitempty"`
	Within           string    `json:"within,omitempty"`
	Inputs           []string  `json:"inputs,omitempty"`
	Outputs          []string  `json:"outputs,omitempty"`
	Invariants       []string  `json:"invariants,omitempty"`
	OwnsState        *[]string `json:"owns_state,omitempty"`
	Dependencies     []string  `json:"dependencies"`
	FailureBehavior  string    `json:"failure_behavior,omitempty"`
	AcceptanceChecks []string  `json:"acceptance_checks,omitempty"`
}

// FlowRecord is an ordered runtime sequence. A step is one module ID, or a list of module IDs
// that run in any order.
type FlowRecord struct {
	Header
	Owner  string       `json:"owner,omitempty"`
	Input  string       `json:"input,omitempty"`
	Output string       `json:"output,omitempty"`
	After  []string     `json:"after,omitempty"`
	Steps  []any        `json:"steps"`
	Loops  []LoopRecord `json:"loops,omitempty"`
}

// LoopRecord is one feedback loop of a flow.
type LoopRecord struct {
	After  string `json:"after"`
	BackTo string `json:"back_to"`
	When   string `json:"when"`
	Bound  string `json:"bound,omitempty"`
}

// ScenarioRecord is a change, operational, or failure case that serves as an acceptance check.
type ScenarioRecord struct {
	Header
	Kind             string   `json:"kind"`
	Verifies         []string `json:"verifies"`
	Vary             []string `json:"vary,omitempty"`
	ExpectAffected   []string `json:"expect_affected,omitempty"`
	ExpectUnaffected []string `json:"expect_unaffected,omitempty"`
	Steps            []string `json:"steps,omitempty"`
	Description      string   `json:"description,omitempty"`
	Under            string   `json:"under,omitempty"`
}

// PVRecord is a process variable that realizes design parameters.
type PVRecord struct {
	Header
	Realizes []string `json:"realizes,omitempty"`
	Kind     string   `json:"kind,omitempty"`
	Address  string   `json:"address,omitempty"`
	Note     string   `json:"note,omitempty"`
}

// InfluenceRecord is one influence expanded to one source DP.
type InfluenceRecord struct {
	FromDP          string   `json:"from_dp"`
	ToFR            string   `json:"to_fr"`
	Effect          string   `json:"effect"`
	Mechanism       string   `json:"mechanism,omitempty"`
	Because         string   `json:"because,omitempty"`
	MechanismSource string   `json:"mechanism_source,omitempty"`
	SourceLocator   string   `json:"source_locator,omitempty"`
	Under           string   `json:"under,omitempty"`
	HoldsIf         []string `json:"holds_if,omitempty"`
	Cites           []string `json:"cites,omitempty"`
	File            string   `json:"file"`
	Line            int      `json:"line"`
	EndLine         int      `json:"end_line"`
	Loc             string   `json:"loc"`
}

// ActiveInfluenceRecord is an influence of the active snapshot. Idx is its position in the list.
type ActiveInfluenceRecord struct {
	InfluenceRecord
	Idx int `json:"idx"`
}

// CellsRecord is the default effect of the unlisted cells of one sibling set.
type CellsRecord struct {
	Header
	Scope    string `json:"scope"`
	Unlisted string `json:"unlisted"`
	Because  string `json:"because,omitempty"`
}

// ExpectRecord is an asserted classification of one scope. Order is absent when the block omits it.
type ExpectRecord struct {
	Header
	Scope          string    `json:"scope"`
	Classification string    `json:"classification"`
	Order          *[]string `json:"order,omitempty"`
	Basis          string    `json:"basis,omitempty"`
	Under          string    `json:"under,omitempty"`
}

// location states where a block starts as file:line. The file is relative to the input.
func (b *builder) location(r hcl.Range) string {
	if r.Filename == "" {
		return ""
	}
	return fmt.Sprintf("%s:%d", b.relative(r.Filename), r.Start.Line)
}

func containsRef(refs []model.Ref, id model.ID) bool {
	for _, ref := range refs {
		if ref.Target == id {
			return true
		}
	}
	return false
}

func text(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

// labelOf is the part of an identity after its last dot.
func labelOf(id model.ID) string {
	name := string(id)
	return name[strings.LastIndex(name, ".")+1:]
}

// refIDs lists the targets of references. The result is never nil, so that it encodes as a list.
func refIDs(refs []model.Ref) []string {
	ids := make([]string, 0, len(refs))
	for _, ref := range refs {
		ids = append(ids, string(ref.Target))
	}
	return ids
}

// modelIDs lists identities as text. The result is never nil.
func modelIDs(ids []model.ID) []string {
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		out = append(out, string(id))
	}
	return out
}

// refID is the target of an optional reference, or empty text.
func refID(ref *model.Ref) string {
	if ref == nil {
		return ""
	}
	return string(ref.Target)
}

// optionalRefIDs keeps the difference between an omitted list and an empty list.
func optionalRefIDs(list model.Optional[model.Ref]) *[]string {
	if !list.Present {
		return nil
	}
	ids := refIDs(list.Items)
	return &ids
}

func originText(origin *model.Origin) string {
	if origin == nil {
		return ""
	}
	return string(*origin)
}

func (b *builder) header(blockType string, h model.Header) Header {
	return Header{
		BlockType: blockType,
		File:      b.relative(h.File),
		Line:      h.Range.Start.Line,
		EndLine:   h.Range.End.Line,
		Loc:       b.location(h.Range),
		ID:        string(h.ID),
		Label:     labelOf(h.ID),
		Alias:     text(h.Alias),
		Origin:    originText(h.Origin),
		Cites:     refIDs(h.Cites),
	}
}

// bigText states a number of the model as text, in the form that criterionValue uses.
func bigText(value *big.Float) string {
	return value.Text('g', -1)
}

func (b *builder) design() DesignRecord {
	for _, design := range b.core.Designs {
		if design.ID != b.graph.Design {
			continue
		}
		record := DesignRecord{Header: b.header("design", design.Header), Boundary: design.Boundary, Level: text(design.Level)}
		if design.Workload != nil {
			record.Workload = string(design.Workload.Target)
		}
		return record
	}
	return DesignRecord{}
}

func (b *builder) sources() []SourceRecord {
	records := make([]SourceRecord, 0, len(b.core.Sources))
	for _, source := range b.core.Sources {
		records = append(records, SourceRecord{Header: b.header("source", source.Header), Title: source.Title, URL: text(source.URL), DOI: text(source.DOI), Pages: text(source.Pages)})
	}
	return records
}

func (b *builder) workloads() []WorkloadRecord {
	records := make([]WorkloadRecord, 0, len(b.core.Workloads))
	for _, workload := range b.core.Workloads {
		records = append(records, WorkloadRecord{Header: b.header("workload", workload.Header), Description: workload.Description})
	}
	return records
}

func (b *builder) assumptions() []AssumptionRecord {
	records := make([]AssumptionRecord, 0, len(b.core.Assumptions))
	for _, assumption := range b.core.Assumptions {
		record := AssumptionRecord{Header: b.header("assumption", assumption.Header), Statement: assumption.Statement}
		if assumption.Status != nil {
			record.Status = string(*assumption.Status)
		}
		records = append(records, record)
	}
	return records
}

func (b *builder) contexts() []ContextRecord {
	records := make([]ContextRecord, 0, len(b.core.Contexts))
	for _, context := range b.core.Contexts {
		records = append(records, ContextRecord{Header: b.header("context", context.Header), Description: context.Description, Assumes: refIDs(context.Assumes), Excludes: refIDs(context.Excludes), Workload: refID(context.Workload)})
	}
	return records
}

func (b *builder) stakeholders() []StakeholderRecord {
	records := make([]StakeholderRecord, 0, len(b.core.Stakeholders))
	for _, stakeholder := range b.core.Stakeholders {
		records = append(records, StakeholderRecord{Header: b.header("stakeholder", stakeholder.Header), Role: stakeholder.Role})
	}
	return records
}

func (b *builder) needRecords() []NeedRecord {
	records := make([]NeedRecord, 0, len(b.core.Needs))
	for _, need := range b.core.Needs {
		records = append(records, NeedRecord{Header: b.header("need", need.Header), Statement: need.Statement, Why: text(need.Why), Stakeholder: refID(need.Stakeholder)})
	}
	return records
}

func (b *builder) constraints() []ConstraintRecord {
	records := make([]ConstraintRecord, 0, len(b.core.Constraints))
	for _, constraint := range b.core.Constraints {
		records = append(records, ConstraintRecord{Header: b.header("constraint", constraint.Header), Statement: constraint.Statement, Kind: text(constraint.Kind)})
	}
	return records
}

func (b *builder) states() []StateRecord {
	records := make([]StateRecord, 0, len(b.core.States))
	for _, state := range b.core.States {
		records = append(records, StateRecord{Header: b.header("state", state.Header), Description: state.Description})
	}
	return records
}

// frRecords builds the FR records. leaves holds the active leaf FRs.
func (b *builder) frRecords(leaves map[model.ID]bool) []FRRecord {
	records := make([]FRRecord, 0, len(b.core.FRs))
	for i := range b.core.FRs {
		fr := &b.core.FRs[i]
		record := FRRecord{
			Header:         b.header("fr", fr.Header),
			Statement:      fr.Statement,
			Need:           optionalRefIDs(fr.Need),
			Parent:         refID(fr.Parent),
			BoundedBy:      refIDs(fr.BoundedBy),
			Criteria:       b.criteria(fr),
			DirectNeeds:    refIDs(fr.Need.Items),
			InheritedNeeds: []string{},
			IsLeaf:         leaves[fr.ID],
			Number:         b.numbers[fr.ID],
		}
		if trace := b.needs[fr.ID]; trace.Inherited() {
			record.InheritedNeeds, record.InheritedFrom = modelIDs(trace.Needs), modelIDs(trace.From)
		}
		records = append(records, record)
	}
	return records
}

func (b *builder) criteria(fr *model.FR) []CriterionRecord {
	records := make([]CriterionRecord, 0, len(fr.Criteria))
	for i := range fr.Criteria {
		criterion := &fr.Criteria[i]
		records = append(records, CriterionRecord{
			Header:        b.header("", criterion.Header),
			FR:            string(b.criterionFR[criterion.ID]),
			Statement:     text(criterion.Statement),
			Predicate:     criterionPredicate(criterion),
			Under:         refID(criterion.Under),
			AllocatedFrom: refID(criterion.AllocatedFrom),
		})
	}
	return records
}

// dpRecords builds the DP records. leaves holds the active leaf DPs.
func (b *builder) dpRecords(leaves map[model.ID]bool) []DPRecord {
	records := make([]DPRecord, 0, len(b.core.DPs))
	for i := range b.core.DPs {
		dp := &b.core.DPs[i]
		records = append(records, DPRecord{
			Header:         b.header("dp", dp.Header),
			Controls:       refIDs(dp.Controls),
			Responsibility: dp.Responsibility,
			Decision:       string(dp.Decision),
			Why:            text(dp.Why),
			Role:           text(dp.Role),
			OwnsState:      optionalRefIDs(dp.OwnsState),
			ReadsState:     refIDs(dp.ReadsState),
			BoundedBy:      refIDs(dp.BoundedBy),
			HoldsIf:        refIDs(dp.HoldsIf),
			ChildrenFRs:    modelIDs(b.graph.Children[dp.ID]),
			IsLeaf:         leaves[dp.ID],
			Number:         b.numbers[dp.ID],
		})
	}
	return records
}

func (b *builder) decisions() []DecisionRecord {
	feasibility := make(map[model.ID]string, len(b.res.Candidates))
	for _, assessed := range b.res.Candidates {
		feasibility[assessed.Candidate] = assessed.Feasibility
	}
	records := make([]DecisionRecord, 0, len(b.core.Decisions))
	for _, d := range b.core.Decisions {
		record := DecisionRecord{
			Header:      b.header("decision", d.Header),
			Addresses:   refIDs(d.Addresses),
			Selected:    text(d.Selected),
			Provisional: d.Provisional != nil && *d.Provisional,
			Why:         text(d.Why),
			Context:     refID(d.Context),
			Workload:    refID(d.Workload),
			Horizon:     text(d.Horizon),
			Candidates:  make([]CandidateRecord, 0, len(d.Candidates)),
		}
		for _, c := range d.Candidates {
			candidate := CandidateRecord{Header: b.header("", c.Header), Decision: string(d.ID), DPs: refIDs(c.DPs), Version: text(c.Version), Feasibility: feasibility[c.ID]}
			if c.Information != nil {
				candidate.Information = &InformationRecord{Basis: string(c.Information.Basis), Evidence: refIDs(c.Information.Evidence)}
			}
			record.Candidates = append(record.Candidates, candidate)
		}
		records = append(records, record)
	}
	return records
}

func (b *builder) couplings() []CouplingRecord {
	records := make([]CouplingRecord, 0, len(b.core.Couplings))
	for _, c := range b.core.Couplings {
		record := CouplingRecord{
			Header:          b.header("coupling", c.Header),
			Scope:           string(c.Scope.Target),
			Affects:         refIDs(c.Affects),
			Reason:          c.Reason,
			Condition:       text(c.Condition),
			Decision:        text(c.Decision),
			ResidualRisk:    text(c.ResidualRisk),
			Convergence:     text(c.Convergence),
			Stopping:        text(c.Stopping),
			FailureBehavior: text(c.FailureBehavior),
			NormalPractice:  c.NormalPractice,
		}
		if c.IterationBound != nil {
			record.IterationBound = bigText(c.IterationBound)
		}
		records = append(records, record)
	}
	return records
}

func (b *builder) moduleRecords() []ModuleRecord {
	records := make([]ModuleRecord, 0, len(b.core.Modules))
	for _, m := range b.core.Modules {
		records = append(records, ModuleRecord{
			Header:           b.header("module", m.Header),
			Realizes:         refIDs(m.Realizes.Items),
			Contains:         refIDs(m.Contains.Items),
			Within:           refID(m.Within),
			Inputs:           m.Inputs.Items,
			Outputs:          m.Outputs.Items,
			Invariants:       m.Invariants.Items,
			OwnsState:        optionalRefIDs(m.OwnsState),
			Dependencies:     refIDs(m.Dependencies.Items),
			FailureBehavior:  text(m.FailureBehavior),
			AcceptanceChecks: refIDs(m.AcceptanceChecks.Items),
		})
	}
	return records
}

func (b *builder) flows() []FlowRecord {
	records := make([]FlowRecord, 0, len(b.core.Flows))
	for _, f := range b.core.Flows {
		record := FlowRecord{Header: b.header("flow", f.Header), Owner: refID(f.Owner), Input: text(f.Input), Output: text(f.Output), After: refIDs(f.After), Steps: flowSteps(f.Steps)}
		for _, loop := range f.Loops {
			looped := LoopRecord{After: string(loop.After.Target), BackTo: string(loop.BackTo.Target), When: loop.When}
			if loop.Bound != nil {
				looped.Bound = bigText(loop.Bound)
			}
			record.Loops = append(record.Loops, looped)
		}
		records = append(records, record)
	}
	return records
}

// flowSteps keeps a step with one reference as a string, and a group as a list of strings.
func flowSteps(steps [][]model.Ref) []any {
	out := make([]any, 0, len(steps))
	for _, group := range steps {
		if len(group) == 1 {
			out = append(out, string(group[0].Target))
			continue
		}
		out = append(out, refIDs(group))
	}
	return out
}

func (b *builder) scenarios() []ScenarioRecord {
	records := make([]ScenarioRecord, 0, len(b.core.Scenarios))
	for _, s := range b.core.Scenarios {
		records = append(records, ScenarioRecord{
			Header:           b.header("scenario", s.Header),
			Kind:             string(s.Kind),
			Verifies:         refIDs(s.Verifies.Items),
			Vary:             refIDs(s.Vary),
			ExpectAffected:   refIDs(s.ExpectAffected),
			ExpectUnaffected: refIDs(s.ExpectUnaffected),
			Steps:            s.Steps.Items,
			Description:      text(s.Description),
			Under:            refID(s.Under),
		})
	}
	return records
}

func (b *builder) pvs() []PVRecord {
	records := make([]PVRecord, 0, len(b.core.PVs))
	for _, pv := range b.core.PVs {
		records = append(records, PVRecord{Header: b.header("pv", pv.Header), Realizes: refIDs(pv.Realizes), Kind: text(pv.Kind), Address: text(pv.Address), Note: text(pv.Note)})
	}
	return records
}

func (b *builder) cells() []CellsRecord {
	records := make([]CellsRecord, 0, len(b.core.Cells))
	for _, c := range b.core.Cells {
		records = append(records, CellsRecord{Header: b.header("cells", c.Header), Scope: string(c.Scope.Target), Unlisted: string(c.Unlisted), Because: text(c.Because)})
	}
	return records
}

func (b *builder) expects() []ExpectRecord {
	records := make([]ExpectRecord, 0, len(b.core.Expects))
	for _, e := range b.core.Expects {
		record := ExpectRecord{Header: b.header("expect", e.Header), Scope: string(e.Scope.Target), Classification: string(e.Classification), Order: optionalRefIDs(e.Order), Under: refID(e.Under)}
		if e.Basis != nil {
			record.Basis = string(*e.Basis)
		}
		records = append(records, record)
	}
	return records
}

// influences expands each influence to one record for each source DP. A record whose source DP
// and target FR are active belongs to the active snapshot and keeps its position there. Any
// other record is inactive.
func (b *builder) influences() ([]ActiveInfluenceRecord, []InfluenceRecord) {
	snapshot := b.res.Snapshot
	active := make([]ActiveInfluenceRecord, 0, len(snapshot.Influences))
	for i, applied := range snapshot.Influences {
		active = append(active, ActiveInfluenceRecord{InfluenceRecord: b.influenceRecord(applied.Record, applied.From, applied.To), Idx: i})
	}
	inactive := make([]InfluenceRecord, 0)
	for i := range b.core.Influences {
		influence := &b.core.Influences[i]
		for _, from := range influence.From {
			if !snapshot.ActiveDPs[from.Target] || !snapshot.ActiveFRs[influence.To.Target] {
				inactive = append(inactive, b.influenceRecord(influence, from.Target, influence.To.Target))
			}
		}
	}
	return active, inactive
}

func (b *builder) influenceRecord(influence *model.Influence, from, to model.ID) InfluenceRecord {
	record := InfluenceRecord{
		FromDP:        string(from),
		ToFR:          string(to),
		Effect:        string(influence.Effect),
		Mechanism:     text(influence.Mechanism),
		Because:       text(influence.Because),
		SourceLocator: text(influence.SourceLocator),
		Under:         refID(influence.Under),
		HoldsIf:       refIDs(influence.HoldsIf),
		Cites:         refIDs(influence.Cites),
		File:          b.relative(influence.File),
		Line:          influence.Range.Start.Line,
		EndLine:       influence.Range.End.Line,
		Loc:           b.location(influence.Range),
	}
	if influence.MechanismSource != nil {
		record.MechanismSource = string(*influence.MechanismSource)
	}
	return record
}

// criterionPredicate states a measurable criterion as metric, operator, value, and unit. It is
// empty when the criterion has no metric, operator, or value.
func criterionPredicate(c *model.Criterion) string {
	if c.Metric == nil || c.Op == nil || c.Value == nil {
		return ""
	}
	parts := []string{*c.Metric, string(*c.Op), criterionValue(*c.Value)}
	if c.Unit != nil {
		parts = append(parts, *c.Unit)
	}
	return strings.Join(parts, " ")
}

func criterionValue(v model.CriterionValue) string {
	switch v.Kind {
	case model.ValueNumber, model.ValueString, model.ValueBool:
		return scalarValue(v.Scalar)
	case model.ValueList:
		values := make([]string, 0, len(v.List))
		for _, s := range v.List {
			values = append(values, scalarValue(s))
		}
		return strings.Join(values, ", ")
	case model.ValueInterval:
		if v.Interval.Min != nil && v.Interval.Max != nil {
			return v.Interval.Min.Text('g', -1) + " – " + v.Interval.Max.Text('g', -1)
		}
	}
	return ""
}

func scalarValue(v model.Scalar) string {
	switch v.Kind {
	case model.ValueNumber:
		if v.Number != nil {
			return v.Number.Text('g', -1)
		}
	case model.ValueString:
		return v.Text
	case model.ValueBool:
		return fmt.Sprint(v.Flag)
	}
	return ""
}
