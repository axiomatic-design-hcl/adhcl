package diagram

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/axiomatic-design-hcl/adhcl/internal/validate"
)

const unconditionalKey = "unconditional"

func fixtureRequest(name string) validate.Request {
	return validate.Request{Path: filepath.Join("testdata", name), Profile: "source"}
}

// buildRecordsPayload assesses the request and builds a payload that has the request's snapshot active.
func buildRecordsPayload(t *testing.T, request validate.Request) Payload {
	t.Helper()
	key := request.Context
	if key == "" {
		key = unconditionalKey
	}
	payload, err := Build([]Run{{Key: key, Result: validate.Run(request)}}, key)
	if err != nil {
		t.Fatal(err)
	}
	return payload
}

// writeRecordsFixture writes model text to a temporary design file and returns its request.
func writeRecordsFixture(t *testing.T, text string) validate.Request {
	t.Helper()
	path := filepath.Join(t.TempDir(), "model.ad.hcl")
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	return validate.Request{Path: path, Profile: "source"}
}

// jsonObject marshals a value and decodes it again, so that a test sees the keys that the page sees.
func jsonObject(t *testing.T, value any) map[string]any {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	var object map[string]any
	if err := json.Unmarshal(data, &object); err != nil {
		t.Fatal(err)
	}
	return object
}

func recordsByID(t *testing.T, object map[string]any, key string) map[string]map[string]any {
	t.Helper()
	records := map[string]map[string]any{}
	for _, item := range object[key].([]any) {
		record := item.(map[string]any)
		records[record["id"].(string)] = record
	}
	return records
}

func findFR(t *testing.T, payload Payload, id string) FRRecord {
	t.Helper()
	for _, fr := range payload.FRs {
		if fr.ID == id {
			return fr
		}
	}
	t.Fatalf("fr %s missing", id)
	return FRRecord{}
}

func findDP(t *testing.T, payload Payload, id string) DPRecord {
	t.Helper()
	for _, dp := range payload.DPs {
		if dp.ID == id {
			return dp
		}
	}
	t.Fatalf("dp %s missing", id)
	return DPRecord{}
}

func findModule(t *testing.T, payload Payload, id string) ModuleRecord {
	t.Helper()
	for _, module := range payload.Modules {
		if module.ID == id {
			return module
		}
	}
	t.Fatalf("module %s missing", id)
	return ModuleRecord{}
}

func toStrings(value any) []string {
	var out []string
	items, _ := value.([]any)
	for _, item := range items {
		out = append(out, item.(string))
	}
	return out
}

func TestChildRequirementInheritsNeedFromAncestor(t *testing.T) {
	// Given a design whose child requirements state no need of their own
	request := fixtureRequest("inherit.ad.hcl")

	// When the payload is built
	payload := buildRecordsPayload(t, request)

	// Then the child records the inherited need and the FR that states it
	first := findFR(t, payload, "fr.first")
	if !slices.Equal(first.InheritedNeeds, []string{"need.outcome"}) || !slices.Equal(first.InheritedFrom, []string{"fr.root"}) {
		t.Errorf("fr.first inherits %v from %v", first.InheritedNeeds, first.InheritedFrom)
	}
	if len(first.DirectNeeds) != 0 {
		t.Errorf("fr.first states needs %v", first.DirectNeeds)
	}
	root := findFR(t, payload, "fr.root")
	if !slices.Equal(root.DirectNeeds, []string{"need.outcome"}) || len(root.InheritedNeeds) != 0 || len(root.InheritedFrom) != 0 {
		t.Errorf("fr.root needs: direct %v, inherited %v from %v", root.DirectNeeds, root.InheritedNeeds, root.InheritedFrom)
	}
}

func TestHierarchyNumbersSkipInactiveDP(t *testing.T) {
	// Given a design with one rejected DP that no snapshot activates
	request := fixtureRequest("inherit.ad.hcl")

	// When the payload is built
	payload := buildRecordsPayload(t, request)

	// Then active records have hierarchy numbers and the inactive DP has none
	numbers := map[string]string{}
	for _, fr := range payload.FRs {
		numbers[fr.ID] = fr.Number
	}
	for _, dp := range payload.DPs {
		numbers[dp.ID] = dp.Number
	}
	want := map[string]string{"fr.root": "1", "fr.first": "1.1", "fr.second": "1.2", "dp.root": "1", "dp.first": "1.1", "dp.second": "1.2", "dp.unused": ""}
	for id, number := range want {
		if numbers[id] != number {
			t.Errorf("%s number = %q, want %q", id, numbers[id], number)
		}
	}
	for id, record := range recordsByID(t, jsonObject(t, payload), "dps") {
		if _, has := record["number"]; has != (id != "dp.unused") {
			t.Errorf("%s: number key present = %v", id, has)
		}
	}
}

func TestLeavesAndActivityFollowTheSnapshot(t *testing.T) {
	// Given a design with two levels and one inactive DP
	request := fixtureRequest("inherit.ad.hcl")

	// When the payload is built
	payload := buildRecordsPayload(t, request)

	// Then the active and leaf lists follow the snapshot, and the records mark their leaves
	if want := []string{"fr.root", "fr.first", "fr.second"}; !slices.Equal(payload.ActiveFRIDs, want) {
		t.Errorf("active FRs = %v, want %v", payload.ActiveFRIDs, want)
	}
	if want := []string{"dp.root", "dp.first", "dp.second"}; !slices.Equal(payload.ActiveDPIDs, want) {
		t.Errorf("active DPs = %v, want %v", payload.ActiveDPIDs, want)
	}
	if want := []string{"fr.first", "fr.second"}; !slices.Equal(payload.LeafFRIDs, want) {
		t.Errorf("leaf FRs = %v, want %v", payload.LeafFRIDs, want)
	}
	if want := []string{"dp.first", "dp.second"}; !slices.Equal(payload.LeafDPIDs, want) {
		t.Errorf("leaf DPs = %v, want %v", payload.LeafDPIDs, want)
	}
	if findFR(t, payload, "fr.root").IsLeaf || !findFR(t, payload, "fr.first").IsLeaf || findDP(t, payload, "dp.root").IsLeaf || findDP(t, payload, "dp.unused").IsLeaf {
		t.Error("leaf marks disagree with the leaf lists")
	}
	if want := []string{"fr.first", "fr.second"}; !slices.Equal(findDP(t, payload, "dp.root").ChildrenFRs, want) {
		t.Errorf("children of dp.root = %v, want %v", findDP(t, payload, "dp.root").ChildrenFRs, want)
	}
}

func TestActiveDPsFollowTheCandidateNotTheLifecycle(t *testing.T) {
	// Given a request for the candidate whose DP has the lifecycle proposed
	request := fixtureRequest("systems.ad.hcl")
	request.Candidate = "decision.reporting.candidate.stream"

	// When the payload is built
	payload := buildRecordsPayload(t, request)

	// Then that DP is active, its lifecycle stays proposed, and the selected DP is inactive
	if !slices.Contains(payload.ActiveDPIDs, "dp.report_stream") || slices.Contains(payload.ActiveDPIDs, "dp.report_job") {
		t.Errorf("active DPs = %v", payload.ActiveDPIDs)
	}
	if got := findDP(t, payload, "dp.report_stream").Decision; got != "proposed" {
		t.Errorf("decision of dp.report_stream = %q, want proposed", got)
	}
	if payload.Nav.Candidate != "decision.reporting.candidate.stream" {
		t.Errorf("nav candidate = %q", payload.Nav.Candidate)
	}
}

func TestOwnsStateIsAbsentWhenOmittedAndEmptyWhenDeclared(t *testing.T) {
	// Given DPs that omit owns_state, declare it empty, and declare it, and the same three cases for modules
	payload := buildRecordsPayload(t, writeRecordsFixture(t, presenceModel))

	// When the records are encoded
	object := jsonObject(t, payload)
	dps, modules := recordsByID(t, object, "dps"), recordsByID(t, object, "modules")

	// Then an omitted list has no key, and a declared empty list is []
	if _, has := dps["dp.omitted"]["owns_state"]; has {
		t.Error("dp.omitted has an owns_state key")
	}
	if got, has := dps["dp.empty"]["owns_state"]; !has || len(got.([]any)) != 0 {
		t.Errorf("dp.empty owns_state = %v, present %v", got, has)
	}
	if got := dps["dp.owner"]["owns_state"]; !slices.Equal(toStrings(got), []string{"state.held"}) {
		t.Errorf("dp.owner owns_state = %v", got)
	}
	if _, has := modules["module.omitted"]["owns_state"]; has {
		t.Error("module.omitted has an owns_state key")
	}
	if got, has := modules["module.empty"]["owns_state"]; !has || len(got.([]any)) != 0 {
		t.Errorf("module.empty owns_state = %v, present %v", got, has)
	}
	if got := modules["module.owner"]["owns_state"]; !slices.Equal(toStrings(got), []string{"state.held"}) {
		t.Errorf("module.owner owns_state = %v", got)
	}
}

func TestListsThatTheAppIndexesAreEmptyNotNull(t *testing.T) {
	// Given records that state no criteria, bounds, needs, controls, realizations, or checks
	payload := buildRecordsPayload(t, writeRecordsFixture(t, presenceModel))

	// When the payload is encoded
	object := jsonObject(t, payload)

	// Then each unguarded list is an array
	required := map[string][]string{
		"frs":       {"criteria", "direct_needs", "inherited_needs", "bounded_by"},
		"dps":       {"controls", "children_frs"},
		"modules":   {"realizes", "dependencies"},
		"scenarios": {"verifies"},
	}
	for key, fields := range required {
		records, _ := object[key].([]any)
		if len(records) == 0 {
			t.Fatalf("%s is empty in the fixture", key)
		}
		for _, item := range records {
			record := item.(map[string]any)
			for _, field := range fields {
				if _, isList := record[field].([]any); !isList {
					t.Errorf("%s %v: %s = %v, want a list", key, record["id"], field, record[field])
				}
			}
		}
	}
	for _, key := range []string{"files", "sources", "workloads", "assumptions", "contexts", "stakeholders", "needs", "constraints", "active_fr_ids", "active_dp_ids", "leaf_fr_ids", "leaf_dp_ids", "decisions", "couplings", "states", "flows", "pvs", "influences", "inactive_influences", "cells", "expects"} {
		if _, isList := object[key].([]any); !isList {
			t.Errorf("%s = %v, want a list", key, object[key])
		}
	}
}

func TestFlowStepsKeepGroupsAsLists(t *testing.T) {
	// Given a flow with one single step and one group of two steps
	payload := buildRecordsPayload(t, writeRecordsFixture(t, presenceModel))

	// When the flow is encoded
	flows := jsonObject(t, payload)["flows"].([]any)
	steps := flows[0].(map[string]any)["steps"].([]any)

	// Then the single step is a string and the group is a list
	if len(steps) != 2 || steps[0] != "module.owner" || !slices.Equal(toStrings(steps[1]), []string{"module.omitted", "module.empty"}) {
		t.Errorf("steps = %v", steps)
	}
}

func TestCriterionRecordStatesPredicateAndOwner(t *testing.T) {
	// Given criteria with and without a metric, operator, and value
	payload := buildRecordsPayload(t, fixtureRequest("systems.ad.hcl"))

	// When the FR records are built
	route := findFR(t, payload, "fr.route")
	intake := findFR(t, payload, "fr.intake")
	capture := findFR(t, payload, "fr.capture_call")

	// Then a measurable criterion has a predicate, a qualitative one has none, and allocation is kept
	if len(route.Criteria) != 1 || route.Criteria[0].Predicate != "p95 arrival time <= 15 minutes" || route.Criteria[0].FR != "fr.route" {
		t.Errorf("fr.route criteria: %+v", route.Criteria)
	}
	if len(intake.Criteria) != 1 || intake.Criteria[0].Predicate != "" || intake.Criteria[0].Statement == "" {
		t.Errorf("fr.intake criteria: %+v", intake.Criteria)
	}
	if got := capture.Criteria[0].AllocatedFrom; got != "fr.intake.criterion.usable" {
		t.Errorf("allocated_from = %q", got)
	}
	if got := capture.Criteria[0]; got.Label != "capture_time" || got.Line == 0 || got.Loc == "" {
		t.Errorf("criterion header: %+v", got.Header)
	}
}

func TestRecordHeaderCarriesBlockTypeLabelAndLocation(t *testing.T) {
	// Given a design with a need and an FR
	payload := buildRecordsPayload(t, fixtureRequest("inherit.ad.hcl"))

	// When the header fields are read
	fr := findFR(t, payload, "fr.root")

	// Then the header names the block kind, the label, and the file position
	file := "inherit.ad.hcl"
	if fr.BlockType != "fr" || fr.Label != "root" || fr.File != file || fr.Line == 0 || fr.Loc != file+":"+strconv.Itoa(fr.Line) {
		t.Errorf("header: %+v", fr.Header)
	}
	if payload.Design.ID != "design.inherit" || payload.Design.BlockType != "design" || payload.Design.Boundary == "" {
		t.Errorf("design: %+v", payload.Design)
	}
	if !slices.Equal(payload.Files, []string{file}) {
		t.Errorf("files = %v", payload.Files)
	}
}

func TestInfluencesSplitByActiveEndpoints(t *testing.T) {
	// Given a design with one rejected DP that has an influence
	payload := buildRecordsPayload(t, writeRecordsFixture(t, presenceModel))

	// When the influences are expanded
	// Then the active ones come first with their position, and the inactive one has no position
	if len(payload.Influences) != 2 || payload.Influences[0].Idx != 0 || payload.Influences[1].Idx != 1 {
		t.Fatalf("influences: %+v", payload.Influences)
	}
	if first := payload.Influences[0]; first.FromDP != "dp.omitted" || first.ToFR != "fr.omitted" || first.Effect != "material" || first.Mechanism == "" || first.Loc == "" {
		t.Errorf("first influence: %+v", first)
	}
	if len(payload.InactiveInfluences) != 1 || payload.InactiveInfluences[0].FromDP != "dp.retired" {
		t.Fatalf("inactive influences: %+v", payload.InactiveInfluences)
	}
	if _, has := jsonObject(t, payload)["inactive_influences"].([]any)[0].(map[string]any)["idx"]; has {
		t.Error("inactive influence has idx")
	}
}

func TestDecisionCandidatesCarryFeasibilityAndInformation(t *testing.T) {
	// Given a decision with a measured candidate and an unknown candidate
	payload := buildRecordsPayload(t, fixtureRequest("systems.ad.hcl"))

	// When the decision record is built
	if len(payload.Decisions) != 1 {
		t.Fatalf("decisions: %d", len(payload.Decisions))
	}
	decision := payload.Decisions[0]

	// Then candidates keep their order, parent, DPs, information, and assessed feasibility
	if decision.Selected != "batch" || len(decision.Candidates) != 2 {
		t.Fatalf("decision: %+v", decision)
	}
	batch, stream := decision.Candidates[0], decision.Candidates[1]
	if batch.ID != "decision.reporting.candidate.batch" || batch.Decision != "decision.reporting" || !slices.Equal(batch.DPs, []string{"dp.report_job"}) || batch.Version != "v1" {
		t.Errorf("batch: %+v", batch)
	}
	if batch.Information == nil || batch.Information.Basis != "measured" || !slices.Equal(batch.Information.Evidence, []string{"evidence.batch_trial"}) {
		t.Errorf("batch information: %+v", batch.Information)
	}
	if stream.Information == nil || stream.Information.Basis != "unknown" || len(stream.Information.Evidence) != 0 {
		t.Errorf("stream information: %+v", stream.Information)
	}
	if batch.Feasibility == "" || stream.Feasibility == "" {
		t.Errorf("feasibility: batch %q, stream %q", batch.Feasibility, stream.Feasibility)
	}
}

func TestCouplingRecordCarriesFeedbackContract(t *testing.T) {
	// Given a coupling with an iteration bound and a feedback contract
	payload := buildRecordsPayload(t, fixtureRequest("systems.ad.hcl"))

	// When the coupling record is built
	if len(payload.Couplings) != 1 {
		t.Fatalf("couplings: %d", len(payload.Couplings))
	}
	coupling := payload.Couplings[0]

	// Then the bound is a string, and every contract field is present
	if coupling.Scope != "dp.route_engine" || coupling.IterationBound != "2" || coupling.Convergence == "" || coupling.Stopping == "" || coupling.FailureBehavior == "" || coupling.ResidualRisk == "" {
		t.Errorf("coupling: %+v", coupling)
	}
	if !slices.Equal(coupling.Affects, []string{"fr.plan_route", "fr.balance_load"}) {
		t.Errorf("affects = %v", coupling.Affects)
	}
}

func TestModuleRecordsKeepCompositeStructure(t *testing.T) {
	// Given a composite module that contains three modules
	payload := buildRecordsPayload(t, fixtureRequest("systems.ad.hcl"))

	// When the module records are built
	core := findModule(t, payload, "module.dispatch_core")
	intake := findModule(t, payload, "module.intake")

	// Then the composite lists its members, and the contract of a member is kept
	if !slices.Equal(core.Contains, []string{"module.intake", "module.address", "module.routing"}) || len(core.Realizes) != 0 {
		t.Errorf("composite: %+v", core)
	}
	if !slices.Equal(intake.Realizes, []string{"dp.call_form"}) || len(intake.Inputs) != 1 || intake.FailureBehavior == "" {
		t.Errorf("intake: %+v", intake)
	}
}

func TestBlockTypeIsFixedPerRecordKind(t *testing.T) {
	// Given a payload that holds every simple record kind of the systems fixture
	payload := buildRecordsPayload(t, fixtureRequest("systems.ad.hcl"))

	// When the block types are collected
	got := map[string]bool{payload.Design.BlockType: true}
	for _, r := range payload.Stakeholders {
		got[r.BlockType] = true
	}
	for _, r := range payload.Needs {
		got[r.BlockType] = true
	}
	for _, r := range payload.Constraints {
		got[r.BlockType] = true
	}
	for _, r := range payload.Workloads {
		got[r.BlockType] = true
	}
	for _, r := range payload.Contexts {
		got[r.BlockType] = true
	}
	for _, r := range payload.States {
		got[r.BlockType] = true
	}
	for _, r := range payload.Decisions {
		got[r.BlockType] = true
	}
	for _, r := range payload.Couplings {
		got[r.BlockType] = true
	}
	for _, r := range payload.PVs {
		got[r.BlockType] = true
	}
	for _, r := range payload.Scenarios {
		got[r.BlockType] = true
	}

	// Then each kind carries its own block type
	for _, want := range []string{"design", "stakeholder", "need", "constraint", "workload", "context", "state", "decision", "coupling", "pv", "scenario"} {
		if !got[want] {
			t.Errorf("block type %q missing from %v", want, got)
		}
	}
}

func TestDisplayedPathsAreRelativeToTheInput(t *testing.T) {
	// Given a design in a directory with two member files, which the tool receives as absolute paths
	dir := t.TempDir()
	for name, content := range map[string]string{
		"first.ad.hcl":  "design \"paths\" {\n  boundary = \"A design in two files.\"\n}\n\nneed \"n\" {\n  statement = \"A need.\"\n}\n\nfr \"x\" {\n  need      = [need.n]\n  statement = \"X\"\n}\n",
		"second.ad.hcl": "dp \"x\" {\n  controls       = [fr.x]\n  responsibility = \"X\"\n  decision       = \"selected\"\n}\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	// When the payload is built from the directory
	payload := buildRecordsPayload(t, validate.Request{Path: dir, Profile: "source"})

	// Then files, records, and finding locations name the file relative to the directory
	if want := []string{"first.ad.hcl", "second.ad.hcl"}; !slices.Equal(payload.Files, want) {
		t.Errorf("files = %v, want %v", payload.Files, want)
	}
	if fr := findFR(t, payload, "fr.x"); fr.File != "first.ad.hcl" || !strings.HasPrefix(fr.Loc, "first.ad.hcl:") {
		t.Errorf("fr.x position: %q, %q", fr.File, fr.Loc)
	}
	if dp := findDP(t, payload, "dp.x"); dp.File != "second.ad.hcl" || !strings.HasPrefix(dp.Loc, "second.ad.hcl:") {
		t.Errorf("dp.x position: %q, %q", dp.File, dp.Loc)
	}
	located := 0
	for _, finding := range payload.Snapshots[unconditionalKey].Findings {
		if finding.Loc == "" {
			continue
		}
		located++
		if strings.HasPrefix(finding.Loc, dir) {
			t.Errorf("finding location %q is absolute", finding.Loc)
		}
	}
	if located == 0 {
		t.Error("no finding has a location")
	}
}

func TestRelativePathStaysUnchangedOutsideTheBase(t *testing.T) {
	// Given a base directory
	b := &builder{base: filepath.Join("work", "design")}

	// When paths under, equal to, beside, and above the base are shown
	// Then only a path under the base is shortened
	tests := map[string]string{
		filepath.Join("work", "design", "a.ad.hcl"):        "a.ad.hcl",
		filepath.Join("work", "design", "sub", "b.ad.hcl"): "sub/b.ad.hcl",
		filepath.Join("work", "other", "c.ad.hcl"):         filepath.Join("work", "other", "c.ad.hcl"),
		filepath.Join("work", "design2", "d.ad.hcl"):       filepath.Join("work", "design2", "d.ad.hcl"),
		"": "",
	}
	for name, want := range tests {
		if got := b.relative(name); got != want {
			t.Errorf("relative(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestInputBaseIsTheDirectoryOrTheContainingDirectory(t *testing.T) {
	// Given a directory input and a file input
	dir := t.TempDir()
	file := filepath.Join(dir, "model.ad.hcl")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}

	// When the base of each is derived
	// Then a directory is its own base, and a file has its containing directory
	if got := inputBase(dir); got != dir {
		t.Errorf("directory base = %q", got)
	}
	if got := inputBase(file); got != dir {
		t.Errorf("file base = %q", got)
	}
}

// presenceModel declares records with and without optional lists.
const presenceModel = `
design "presence" {
  boundary = "A design that tests optional lists."
}

state "held" {
  description = "Held data."
}

need "served" {
  statement = "The need that every root FR serves."
}

fr "omitted" {
  need      = [need.served]
  statement = "Omit the state list."

  criterion "checked" {
    statement = "The list is omitted."
  }
}

fr "empty" {
  need      = [need.served]
  statement = "Declare an empty state list."
}

fr "owner" {
  need      = [need.served]
  statement = "Own a state."
}

dp "omitted" {
  controls       = [fr.omitted]
  responsibility = "Omits owns_state."
  decision       = "selected"
}

dp "empty" {
  controls       = [fr.empty]
  responsibility = "Declares an empty owns_state."
  decision       = "selected"
  owns_state     = []
}

dp "owner" {
  controls       = [fr.owner]
  responsibility = "Owns a state."
  decision       = "selected"
  owns_state     = [state.held]
}

dp "retired" {
  controls       = [fr.omitted]
  responsibility = "A rejected mechanism."
  decision       = "rejected"
}

influence {
  from      = [dp.omitted]
  to        = fr.omitted
  effect    = "material"
  mechanism = "The mechanism sets the outcome."
}

influence {
  from      = [dp.empty, dp.retired]
  to        = fr.omitted
  effect    = "none"
  because   = "No shared data."
}

module "omitted" {
  realizes = [dp.omitted]
}

module "empty" {
  realizes   = [dp.empty]
  owns_state = []
}

module "owner" {
  realizes   = [dp.owner]
  owns_state = [state.held]
}

flow "run" {
  steps = [module.owner, [module.omitted, module.empty]]
}

scenario "smoke" {
  kind     = "operational"
  verifies = [fr.omitted.criterion.checked]
  steps    = ["Run it."]
}
`
