package diagram

import (
	"slices"
	"testing"

	"github.com/axiomatic-design-hcl/adhcl/internal/assessment"
	"github.com/axiomatic-design-hcl/adhcl/internal/result"
	"github.com/axiomatic-design-hcl/adhcl/internal/validate"
)

func branchesOf(t *testing.T, request validate.Request) []Branch {
	t.Helper()
	res := validate.Run(request)
	if res.Snapshot == nil {
		t.Fatalf("request is blocked: %+v", res.Findings)
	}
	return topBranches(res.Snapshot.Graph, res.Snapshot)
}

func TestTopBranchesAreTheRootsWhenThereAreSeveral(t *testing.T) {
	// Given a design with three root FRs, of which one has no child level
	request := fixtureRequest("systems.ad.hcl")

	// When the branches are derived
	branches := branchesOf(t, request)

	// Then each root is a branch, and the focus targets are the next level, or the root itself
	want := []Branch{
		{FR: "fr.intake", FRs: []string{"fr.capture_call", "fr.validate_address"}},
		{FR: "fr.route", FRs: []string{"fr.plan_route", "fr.balance_load"}},
		{FR: "fr.report", FRs: []string{"fr.report"}},
	}
	if !equalBranches(branches, want) {
		t.Errorf("branches = %+v, want %+v", branches, want)
	}
}

func TestTopBranchesDescendOneLevelFromASingleRoot(t *testing.T) {
	// Given a design with one root FR, two non-leaf Level-1 FRs, and one leaf Level-1 FR
	request := writeRecordsFixture(t, singleRootModel)

	// When the branches are derived
	branches := branchesOf(t, request)

	// Then the non-leaf Level-1 FRs are the branches, and the leaf Level-1 FR is not
	want := []Branch{
		{FR: "fr.left", FRs: []string{"fr.left_a", "fr.left_b"}},
		{FR: "fr.right", FRs: []string{"fr.right_a"}},
	}
	if !equalBranches(branches, want) {
		t.Errorf("branches = %+v, want %+v", branches, want)
	}
}

func TestTopBranchesAreEmptyWhenTheSingleRootHasOnlyLeafChildren(t *testing.T) {
	// Given a design with one root FR whose children are leaves
	request := fixtureRequest("inherit.ad.hcl")

	// When the payload is built
	payload := buildRecordsPayload(t, request)

	// Then there is no branch, and the JSON still holds a list
	if len(payload.Nav.Branches) != 0 {
		t.Errorf("branches = %+v", payload.Nav.Branches)
	}
	if _, isList := jsonObject(t, payload.Nav)["branches"].([]any); !isList {
		t.Error("nav.branches is not a list")
	}
}

func TestNavPresetsDescribeTheActiveRun(t *testing.T) {
	// Given a two-level design assessed with a tool version
	request := fixtureRequest("inherit.ad.hcl")
	request.Version = "9.9.9"

	// When the payload is built
	payload := buildRecordsPayload(t, request)

	// Then the navigation names the title, version, profile, context, scope, and single-FR preset
	nav := payload.Nav
	if nav.Title != "design.inherit · adhcl workbench" || nav.ToolVersion != "9.9.9" || nav.Profile != "source" || nav.Candidate != "" {
		t.Errorf("nav identity: %+v", nav)
	}
	if nav.DefaultContext != unconditionalKey {
		t.Errorf("default context = %q", nav.DefaultContext)
	}
	if nav.DefaultScope != "dp.root" {
		t.Errorf("default scope = %q, want the first scope with more than one FR", nav.DefaultScope)
	}
	if nav.DefaultSingleFR != "fr.first" {
		t.Errorf("default single FR = %q", nav.DefaultSingleFR)
	}
}

func TestNavDefaultContextIsTheRequestedContext(t *testing.T) {
	// Given a request for a declared context
	request := fixtureRequest("systems.ad.hcl")
	request.Context = "context.normal"

	// When the payload is built
	payload := buildRecordsPayload(t, request)

	// Then that context opens first, and the scope with several FRs is the default
	if payload.Nav.DefaultContext != "context.normal" {
		t.Errorf("default context = %q", payload.Nav.DefaultContext)
	}
	if payload.Nav.DefaultScope != "design.dispatch" {
		t.Errorf("default scope = %q", payload.Nav.DefaultScope)
	}
}

func TestEveryFindingCodeHasGuideText(t *testing.T) {
	// Given the guide of a payload
	guide := newGuide()

	// When each finding code of the catalog is looked up
	// Then it has a meaning, an action, and a tier
	for _, code := range result.Codes() {
		entry, ok := guide.Codes[code]
		if !ok || entry.Meaning == "" || entry.Action == "" || (entry.Tier != tierDesign && entry.Tier != tierEvidence) {
			t.Errorf("code %s has an incomplete guide entry: %+v", code, entry)
		}
	}
}

func TestGuideTiersAndBulkCodes(t *testing.T) {
	// Given the guide of a payload
	guide := newGuide()

	// When the tier and bulk flag of chosen codes are read
	// Then evidence codes have the evidence tier, design codes have the design tier, and two codes are bulk
	for _, code := range []string{"support_gap", "unresolved_feasibility", "infeasible_candidate", "invalid_evidence", "incomparable_evidence"} {
		if got := guide.Codes[code].Tier; got != tierEvidence {
			t.Errorf("%s tier = %q, want evidence", code, got)
		}
	}
	if got := guide.Codes["missing_leaf_scenario"].Tier; got != tierDesign {
		t.Errorf("missing_leaf_scenario tier = %q, want design", got)
	}
	for _, code := range result.Codes() {
		wantBulk := code == "incomplete_criterion" || code == "unresolved_refinement"
		if guide.Codes[code].Bulk != wantBulk {
			t.Errorf("%s bulk = %v, want %v", code, guide.Codes[code].Bulk, wantBulk)
		}
	}
}

func TestGuideExplainsEveryJunctionAndClassification(t *testing.T) {
	// Given the guide of a payload
	guide := newGuide()

	// When the junction and classification sentences are read
	// Then each junction and each classification has text
	for _, junction := range []string{"S", "C", "F"} {
		if guide.Junctions[junction] == "" {
			t.Errorf("junction %s has no meaning", junction)
		}
	}
	for _, classification := range []assessment.Classification{assessment.Uncoupled, assessment.Decoupled, assessment.Coupled, assessment.Unresolved} {
		if guide.Classifications[classification] == "" {
			t.Errorf("classification %s has no meaning", classification)
		}
	}
}

func equalBranches(got, want []Branch) bool {
	return slices.EqualFunc(got, want, func(a, b Branch) bool { return a.FR == b.FR && slices.Equal(a.FRs, b.FRs) })
}

// singleRootModel has one root FR, two non-leaf Level-1 FRs, and one leaf Level-1 FR.
const singleRootModel = `
design "tree" {
  boundary = "A design with one root."
}

need "served" {
  statement = "The need that the root serves."
}

fr "root" {
  need      = [need.served]
  statement = "Root."
}

dp "root" {
  controls       = [fr.root]
  responsibility = "Root mechanism."
  decision       = "selected"
}

fr "left" {
  parent    = dp.root
  statement = "Left."
}

fr "right" {
  parent    = dp.root
  statement = "Right."
}

fr "tip" {
  parent    = dp.root
  statement = "A leaf at Level 1."
}

dp "left" {
  controls       = [fr.left]
  responsibility = "Left mechanism."
  decision       = "selected"
}

dp "right" {
  controls       = [fr.right]
  responsibility = "Right mechanism."
  decision       = "selected"
}

dp "tip" {
  controls       = [fr.tip]
  responsibility = "Tip mechanism."
  decision       = "selected"
}

fr "left_a" {
  parent    = dp.left
  statement = "Left A."
}

fr "left_b" {
  parent    = dp.left
  statement = "Left B."
}

fr "right_a" {
  parent    = dp.right
  statement = "Right A."
}

dp "left_a" {
  controls       = [fr.left_a]
  responsibility = "Left A mechanism."
  decision       = "selected"
}

dp "left_b" {
  controls       = [fr.left_b]
  responsibility = "Left B mechanism."
  decision       = "selected"
}

dp "right_a" {
  controls       = [fr.right_a]
  responsibility = "Right A mechanism."
  decision       = "selected"
}
`
