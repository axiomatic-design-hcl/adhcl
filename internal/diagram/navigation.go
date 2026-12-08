package diagram

import (
	"slices"

	"github.com/axiomatic-design-hcl/adhcl/internal/assessment"
	"github.com/axiomatic-design-hcl/adhcl/internal/model"
	"github.com/axiomatic-design-hcl/adhcl/internal/selection"
)

// Nav holds what the app needs and cannot read from the records without a hard-coded
// literal: identity, the operating contexts, and the presets of the views.
type Nav struct {
	Title           string       `json:"title"`
	ToolVersion     string       `json:"tool_version"`
	Profile         string       `json:"profile"`
	Candidate       string       `json:"candidate"`
	DefaultContext  string       `json:"default_context"`
	Contexts        []NavContext `json:"contexts"`
	DefaultScope    string       `json:"default_scope"`
	Branches        []Branch     `json:"branches"`
	DefaultSingleFR string       `json:"default_single_fr"`
}

// NavContext is one entry of the operating-context switcher. ID is empty for the unconditional
// snapshot. Reason is empty when the context is available.
type NavContext struct {
	Key       string `json:"key"`
	ID        string `json:"id"`
	Label     string `json:"label"`
	Available bool   `json:"available"`
	Reason    string `json:"reason"`
}

// Branch is one top-level branch of the FR tree. FRs are the focus targets of the
// requirement diagram: the next level under the active DPs of the branch FR, or the branch FR
// itself when it has none.
type Branch struct {
	FR  string   `json:"fr"`
	FRs []string `json:"frs"`
}

// nav derives the presets from the active run. The FR and DP sets of a scope do not depend on the
// operating context, so the active snapshot is enough.
func (b *builder) nav(active string, snapshots map[string]Snapshot, contexts []NavContext, leafFRs []string) Nav {
	nav := Nav{
		Title:          string(b.graph.Design) + " · adhcl workbench",
		ToolVersion:    b.res.ToolVersion,
		Profile:        b.res.Profile,
		Candidate:      b.res.Candidate,
		DefaultContext: active,
		Contexts:       contexts,
		DefaultScope:   defaultScope(snapshots[active]),
		Branches:       topBranches(b.graph, b.res.Snapshot),
	}
	if len(leafFRs) > 0 {
		nav.DefaultSingleFR = leafFRs[0]
	}
	return nav
}

// defaultScope is the first sibling scope with more than one FR, or the first scope.
func defaultScope(snapshot Snapshot) string {
	for _, scope := range snapshot.MatrixOrder {
		if len(snapshot.Matrices[scope].OrderedFRs) > 1 {
			return scope
		}
	}
	if len(snapshot.MatrixOrder) > 0 {
		return snapshot.MatrixOrder[0]
	}
	return ""
}

// topBranches lists the top-level FR branches. With several root FRs, each root is a branch.
// With one root FR, each FR of the child sibling sets of its active DPs is a branch, but only
// when that FR has an active child sibling set of its own.
func topBranches(graph *model.Graph, snapshot *selection.Snapshot) []Branch {
	set, _ := graph.SiblingSet(graph.Design)
	branches := []Branch{}
	if len(set.FRs) != 1 {
		for _, fr := range set.FRs {
			branches = append(branches, Branch{FR: string(fr), FRs: nextLevel(graph, snapshot, fr)})
		}
		return branches
	}
	for _, fr := range activeChildFRs(graph, snapshot, set.FRs[0]) {
		if children := activeChildFRs(graph, snapshot, fr); len(children) > 0 {
			branches = append(branches, Branch{FR: string(fr), FRs: modelIDs(children)})
		}
	}
	return branches
}

// nextLevel lists the FRs under the active DPs of the FR, or the FR itself when it has none.
func nextLevel(graph *model.Graph, snapshot *selection.Snapshot, fr model.ID) []string {
	if children := activeChildFRs(graph, snapshot, fr); len(children) > 0 {
		return modelIDs(children)
	}
	return []string{string(fr)}
}

// activeChildFRs lists the active FRs that the active DPs controlling the FR parent, without repeats.
func activeChildFRs(graph *model.Graph, snapshot *selection.Snapshot, fr model.ID) []model.ID {
	var children []model.ID
	for _, dp := range graph.Controllers[fr] {
		if !snapshot.ActiveDPs[dp] {
			continue
		}
		for _, child := range graph.Children[dp] {
			if snapshot.ActiveFRs[child] && !slices.Contains(children, child) {
				children = append(children, child)
			}
		}
	}
	return children
}

// Guide holds the text that explains finding codes, junctions, and classifications.
type Guide struct {
	Codes           map[string]CodeGuide                 `json:"codes"`
	Junctions       map[string]string                    `json:"junctions"`
	Classifications map[assessment.Classification]string `json:"classifications"`
}

// newGuide builds the guide. The tier of each code comes from findingTier, so that the
// page and the snapshots agree.
func newGuide() Guide {
	codes := make(map[string]CodeGuide, len(codeGuides))
	for code, guide := range codeGuides {
		guide.Tier = findingTier(code)
		codes[code] = guide
	}
	return Guide{Codes: codes, Junctions: junctionMeaning, Classifications: classificationMeaning}
}

// classificationMeaning tells the team what a matrix classification means for its work.
var classificationMeaning = map[assessment.Classification]string{
	assessment.Uncoupled:  "Each DP affects only its own FR. You can set the DPs in any order.",
	assessment.Decoupled:  "The matrix is triangular. Set the DPs in the order below, and each FR stays under control.",
	assessment.Coupled:    "The DPs affect the FRs of other DPs in a cycle. A change to one DP needs a check of the other FRs, and tuning can repeat.",
	assessment.Unresolved: "Some cells have no declared effect (?), or the FRs and DPs do not pair. The tool cannot classify this matrix until the model declares them.",
}

// junctionMeaning explains the module junction of each classification.
var junctionMeaning = map[string]string{
	"S": "S (summation): run the modules in any order and combine the results.",
	"C": "C (control): settle and run the modules in the design order.",
	"F": "F (feedback): the modules adjust each other, so the work can repeat.",
}

// CodeGuide explains one finding code. Bulk marks a code that counts many rows with no single
// artifact to add, so the risk badge does not count it.
type CodeGuide struct {
	Meaning string `json:"meaning"`
	Action  string `json:"action"`
	Tier    string `json:"tier"`
	Bulk    bool   `json:"bulk"`
}

// codeGuides holds a plain meaning and an action for every diagnostic code. The tier is set by newGuide.
var codeGuides = map[string]CodeGuide{
	"input_failure":                {Meaning: "The tool cannot read an input file, or the file is outside the allowed set.", Action: "Make sure that the path exists and that each file ends in .ad.hcl."},
	"invalid_syntax":               {Meaning: "A file is not valid HCL, or an expression is not allowed.", Action: "Correct the syntax at the location."},
	"invalid_structure":            {Meaning: "A block or field does not match the schema, for example an unknown field.", Action: "Correct the field name, type, or value at the location."},
	"duplicate_identity":           {Meaning: "Two records or files use the same name.", Action: "Give each record a unique label."},
	"invalid_reference":            {Meaning: "A reference names a record that does not exist or has the wrong kind.", Action: "Correct the reference."},
	"invalid_hierarchy":            {Meaning: "The FR and DP tree has a cycle, an unreachable record, or a wrong parent.", Action: "Correct the parent and controls links."},
	"invalid_selection":            {Meaning: "The selected candidate or conditions contradict each other.", Action: "Select one valid candidate and context."},
	"conflicting_influence":        {Meaning: "Two records state both an effect and no effect for the same cell.", Action: "Keep one effect for the cell, or add conditions that separate them."},
	"ambiguous_pairing":            {Meaning: "The DPs can pair with the FRs in more than one way.", Action: "Change controls so that each FR has exactly one DP."},
	"uncontrolled_requirement":     {Meaning: "An FR has no DP that controls it.", Action: "Add a DP that controls the FR."},
	"redundant_control":            {Meaning: "A DP has no FR of its own in the pairing.", Action: "Remove the extra DP or pair it with an FR."},
	"ineffective_control":          {Meaning: "A DP has no effect on the FR that it controls.", Action: "Choose a DP that changes its FR."},
	"conflicting_ownership":        {Meaning: "Two leaf DPs own the same state, or two modules realize the same DP.", Action: "Give each state and each DP one owner."},
	"incomplete_criterion":         {Meaning: "A requirement or criterion has no metric, operator, and value. Nobody can test it with a number.", Action: "Add a metric, an operator, a value, and a unit.", Bulk: true},
	"incomplete_module_contract":   {Meaning: "A leaf DP has no module, or its module contract is incomplete, for example no inputs.", Action: "Add the module or the missing contract fields."},
	"missing_leaf_scenario":        {Meaning: "A leaf requirement has no scenario with steps that tests its criteria.", Action: "Add a scenario that verifies the criteria of the leaf."},
	"incomplete_feedback_contract": {Meaning: "A coupled scope repeats work without a complete coupling record.", Action: "Add the iteration bound, convergence, stopping rule, and failure behavior."},
	"unresolved_refinement":        {Meaning: "A parent-level effect has no matching effects between the child FRs and child DPs.", Action: "Declare the child-level effects that explain the parent effect.", Bulk: true},
	"unresolved_applicability":     {Meaning: "A condition or a rejected assumption leaves a required link unknown.", Action: "Resolve the condition or review the assumption."},
	"unresolved_influence":         {Meaning: "A matrix has cells with no declared effect, so the tool cannot classify it.", Action: "Declare the effect (material or none) for each ? cell."},
	"shared_resource_review_gap":   {Meaning: "DPs share state, a resource, or a PV, and the model does not assess the effect.", Action: "Declare the effect between the DPs that share the item."},
	"support_gap":                  {Meaning: "A claimed effect or assumption has no reviewed support.", Action: "Add a review, a source, or evidence for the claim."},
	"unresolved_feasibility":       {Meaning: "A candidate has no conclusive evidence that it meets all criteria and constraints.", Action: "Record trial evidence for the candidate."},
	"infeasible_candidate":         {Meaning: "Evidence shows that a candidate fails a required criterion or constraint.", Action: "Change or reject the candidate."},
	"invalid_evidence":             {Meaning: "An evidence record breaks the evidence rules, for example more failures than trials.", Action: "Correct the evidence record."},
	"incomparable_evidence":        {Meaning: "The candidates have no common outcomes or conditions, so the tool cannot compare them.", Action: "Record evidence for the same outcomes and conditions."},
	"failed_expectation":           {Meaning: "An expected classification or order does not match the assessed matrix.", Action: "Correct the design or the expectation."},
	"invalid_attachment":           {Meaning: "An extension file breaks its contract.", Action: "Correct the extension file."},
	"unavailable_owner":            {Meaning: "No tool is available for a required extension.", Action: "Install the owner tool or remove the extension."},
	"owner_failure":                {Meaning: "The tool for an extension cannot finish its work.", Action: "Read the message and correct the extension input."},
	"duplicate_binding":            {Meaning: "A binding repeats the address of a PV.", Action: "Remove the repeated binding."},
	"binding_mismatch":             {Meaning: "Observations contradict a required binding.", Action: "Correct the binding or the implementation."},
	"behavior_target_missing":      {Meaning: "A behavior revision does not have the required target.", Action: "Add the target to the behavior model."},
	"unavailable_external_input":   {Meaning: "Required observation data or a behavior revision is not available.", Action: "Supply the external input."},
	"render_failure":               {Meaning: "The tool cannot render or write the report.", Action: "Make sure that the output path is writable."},
}
