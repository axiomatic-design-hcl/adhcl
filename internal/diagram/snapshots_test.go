package diagram

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"slices"
	"testing"

	"github.com/axiomatic-design-hcl/adhcl/internal/result"
	"github.com/axiomatic-design-hcl/adhcl/internal/validate"
)

const snapshotSpecExample = "../../testdata/spec/examples/requirements_hcl.ad.hcl"

func snapshotFixture(name string) string { return filepath.Join("testdata", name) }

func assessSnapshotFixture(t *testing.T, path, context string) validate.Result {
	t.Helper()
	return validate.Run(validate.Request{Path: path, Profile: "source", Context: context})
}

// snapshotRuns assesses the design once without a context and once for each declared context.
func snapshotRuns(t *testing.T, path string) []Run {
	t.Helper()
	unconditional := assessSnapshotFixture(t, path, "")
	if unconditional.Snapshot == nil {
		t.Fatalf("fixture %s is blocked: %+v", path, unconditional.Findings)
	}
	runs := []Run{{Key: unconditionalSnapshot, Result: unconditional}}
	for _, context := range unconditional.Snapshot.Graph.Core.Contexts {
		runs = append(runs, Run{Key: string(context.ID), Result: assessSnapshotFixture(t, path, string(context.ID))})
	}
	return runs
}

func snapBuild(t *testing.T, path string) (map[string]Snapshot, []NavContext) {
	t.Helper()
	runs := snapshotRuns(t, path)
	return newBuilder(runs[0].Result).snapshots(runs)
}

func snapUnconditional(t *testing.T, path string) Snapshot {
	t.Helper()
	snapshots, _ := snapBuild(t, path)
	return snapshots[unconditionalSnapshot]
}

// snapCellCode returns the code of one cell of a matrix record, found by its FR and DP IDs.
func snapCellCode(t *testing.T, matrix MatrixRecord, fr, dp string) string {
	t.Helper()
	row, column := slices.Index(matrix.OrderedFRs, fr), slices.Index(matrix.OrderedDPs, dp)
	if row < 0 || column < 0 {
		t.Fatalf("scope %s has no cell (%s, %s): frs %v dps %v", matrix.Scope, fr, dp, matrix.OrderedFRs, matrix.OrderedDPs)
	}
	return matrix.Grid[row][column]
}

func TestSnapshotsHoldOneEntryForUnconditionalAndEachAssessedContext(t *testing.T) {
	// Given a design that declares two contexts, one of which names a workload that the design does not
	runs := snapshotRuns(t, snapshotSpecExample)
	if runs[2].Result.Snapshot != nil {
		t.Fatal("the process_failure context must be blocked")
	}

	// When the snapshots are built
	snapshots, contexts := newBuilder(runs[0].Result).snapshots(runs)

	// Then each assessed key has a snapshot whose context ID matches the key
	keys := make([]string, 0, len(snapshots))
	for key, snapshot := range snapshots {
		keys = append(keys, key)
		want := key
		if key == unconditionalSnapshot {
			want = ""
		}
		if snapshot.ContextID != want {
			t.Errorf("snapshot %s has context_id %q, want %q", key, snapshot.ContextID, want)
		}
	}
	slices.Sort(keys)
	if want := []string{"context.semantic_changes", "unconditional"}; !slices.Equal(keys, want) {
		t.Fatalf("snapshot keys = %v, want %v", keys, want)
	}
	if got := snapshots["context.semantic_changes"].WorkloadID; got != "workload.semantic_changes" {
		t.Fatalf("workload_id = %q", got)
	}
	// And the navigation lists unconditional first, then the contexts in authored order
	var navKeys []string
	for _, context := range contexts {
		navKeys = append(navKeys, context.Key)
	}
	if want := []string{"unconditional", "context.semantic_changes", "context.process_failure"}; !slices.Equal(navKeys, want) {
		t.Fatalf("navigation keys = %v, want %v", navKeys, want)
	}
	if contexts[0].ID != "" || contexts[1].ID != "context.semantic_changes" || !contexts[0].Available || !contexts[1].Available {
		t.Fatalf("navigation = %+v", contexts)
	}
	// And the blocked context is unavailable with the message of its first finding
	if blocked := contexts[2]; blocked.Available || blocked.Reason != runs[2].Result.Findings[0].Message || blocked.Reason == "" {
		t.Fatalf("blocked context = %+v", blocked)
	}
}

func TestSnapshotsListBlockedContextWithoutSnapshot(t *testing.T) {
	// Given a run for a declared context that the assessment blocked
	runs := snapshotRuns(t, snapshotFixture("verified.ad.hcl"))
	blocked := assessSnapshotFixture(t, snapshotFixture("verified.ad.hcl"), "context.missing")
	if blocked.Snapshot != nil || len(blocked.Findings) == 0 {
		t.Fatalf("an unknown context must block the assessment: %+v", blocked)
	}
	runs[2].Result = blocked

	// When the snapshots are built
	snapshots, contexts := newBuilder(runs[0].Result).snapshots(runs)

	// Then the blocked context is unavailable with the message of its first finding
	if len(contexts) != 3 || contexts[2].Key != "context.second" {
		t.Fatalf("navigation = %+v", contexts)
	}
	if contexts[2].Available || contexts[2].Reason != blocked.Findings[0].Message {
		t.Fatalf("blocked context = %+v, want reason %q", contexts[2], blocked.Findings[0].Message)
	}
	// And it has no snapshot, while the other contexts keep theirs
	if _, ok := snapshots["context.second"]; ok {
		t.Fatal("a blocked context has a snapshot")
	}
	if len(snapshots) != 2 || !contexts[0].Available || !contexts[1].Available {
		t.Fatalf("snapshots = %d, navigation = %+v", len(snapshots), contexts)
	}
}

func TestSnapshotsKeepJSONBytesStableAcrossBuilds(t *testing.T) {
	// Given the same runs
	runs := snapshotRuns(t, snapshotSpecExample)

	// When two builders marshal the snapshots
	first, _ := newBuilder(runs[0].Result).snapshots(runs)
	second, _ := newBuilder(runs[0].Result).snapshots(runs)
	firstJSON, err := json.Marshal(first)
	if err != nil {
		t.Fatal(err)
	}
	secondJSON, err := json.Marshal(second)
	if err != nil {
		t.Fatal(err)
	}

	// Then the bytes are equal
	if !bytes.Equal(firstJSON, secondJSON) {
		t.Fatal("snapshot JSON differs between builds")
	}
}

func TestSnapshotsEmitEmptyListsAsArrays(t *testing.T) {
	// Given a snapshot with no cycle, no verified criterion, and no impact conflict
	snapshot := snapUnconditional(t, snapshotFixture("verified.ad.hcl"))

	// When it is marshaled
	data, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatal(err)
	}

	// Then empty lists are arrays and an absent context is omitted
	for _, want := range []string{`"verified_criteria":[]`, `"cycles":[]`, `"support_gap_inf":[`} {
		if !bytes.Contains(data, []byte(want)) {
			t.Errorf("JSON lacks %s: %s", want, data)
		}
	}
	if bytes.Contains(data, []byte(`"context_id"`)) {
		t.Errorf("unconditional snapshot has a context_id: %s", data)
	}
}

func TestSnapshotsVerifyCriterionOnlyUnderItsContext(t *testing.T) {
	// Given a scenario with steps under the second workload and a scenario without steps
	snapshots, _ := snapBuild(t, snapshotFixture("verified.ad.hcl"))

	// When the verified criteria of each snapshot are read
	// Then only the context of the second workload verifies the criterion, and the empty scenario verifies nothing
	if got := snapshots["context.second"].VerifiedCriteria; !slices.Equal(got, []string{"fr.x.criterion.checked"}) {
		t.Errorf("second context verifies %v", got)
	}
	for _, key := range []string{unconditionalSnapshot, "context.first"} {
		if got := snapshots[key].VerifiedCriteria; len(got) != 0 {
			t.Errorf("%s verifies %v", key, got)
		}
	}
}

func TestSnapshotsOrderScopesByHierarchyAndLabelThem(t *testing.T) {
	// Given a two-level design
	snapshot := snapUnconditional(t, snapshotFixture("inherit.ad.hcl"))

	// When the matrices are read
	// Then the sibling scopes follow the hierarchy, and the master is separate
	if want := []string{"design.inherit", "dp.root"}; !slices.Equal(snapshot.MatrixOrder, want) {
		t.Fatalf("matrix_order = %v, want %v", snapshot.MatrixOrder, want)
	}
	if _, ok := snapshot.Matrices["master"]; ok {
		t.Fatal("the master is in the sibling matrices")
	}
	if snapshot.Master.Scope != "master" || snapshot.Master.Label != "All leaf FRs and leaf DPs" {
		t.Fatalf("master = %+v", snapshot.Master)
	}
	if got := snapshot.Matrices["design.inherit"].Label; got != "Level 1" {
		t.Errorf("root label = %q", got)
	}
	if got := snapshot.Matrices["dp.root"].Label; got != "Level 2, under dp.root" {
		t.Errorf("child label = %q", got)
	}
}

func TestSnapshotsGiveDecoupledScopeControlJunctionAndDesignOrderGrid(t *testing.T) {
	// Given a decoupled scope where the first DP affects the second requirement
	snapshot := snapUnconditional(t, snapshotFixture("inherit.ad.hcl"))

	// When the scope record is read
	scope := snapshot.Matrices["dp.root"]

	// Then the junction is C and not provisional
	if scope.Classification != "decoupled" || scope.Junction != "C" || scope.JunctionProvisional {
		t.Fatalf("scope = %+v", scope)
	}
	// And the design order pairs each requirement with its DP, with the codes D, 0, X, D
	if !slices.Equal(scope.OrderedDPs, []string{"dp.first", "dp.second"}) || !slices.Equal(scope.OrderedFRs, []string{"fr.first", "fr.second"}) {
		t.Fatalf("order = %v / %v", scope.OrderedFRs, scope.OrderedDPs)
	}
	want := [][]string{{"D", "0"}, {"X", "D"}}
	if !slices.EqualFunc(scope.Grid, want, slices.Equal[[]string]) {
		t.Fatalf("grid = %v, want %v", scope.Grid, want)
	}
	if scope.TotalCells != 4 || scope.MaterialCount != 3 || scope.ZeroCount != 1 || scope.UnknownCount != 0 || scope.OffDiagMaterialCount != 1 {
		t.Fatalf("counts = %+v", scope)
	}
	if scope.HasKnownCycle || len(scope.Cycles) != 0 {
		t.Fatalf("cycles = %v", scope.Cycles)
	}
}

func TestSnapshotsChooseJunctionOfEachScopeKind(t *testing.T) {
	// Given scopes that are uncoupled, coupled, and unresolved with a cycle, with a cross effect, and with neither
	snapshot := snapUnconditional(t, snapshotFixture("junctions.ad.hcl"))
	tests := []struct {
		scope, classification, junction string
		provisional, cycle              bool
	}{
		{"design.junctions", "uncoupled", "S", false, false},
		{"dp.b", "coupled", "F", false, true},
		{"dp.a", "unresolved", "F", true, true},
		{"dp.c", "unresolved", "C", true, false},
		{"dp.d", "unresolved", "S", true, false},
	}
	for _, tc := range tests {
		t.Run(tc.scope, func(t *testing.T) {
			// When the scope record is read
			scope, ok := snapshot.Matrices[tc.scope]
			if !ok {
				t.Fatalf("no scope %s in %v", tc.scope, snapshot.MatrixOrder)
			}

			// Then the junction follows the classifier, or the provisional rule when unresolved
			if scope.Classification != tc.classification || scope.Junction != tc.junction || scope.JunctionProvisional != tc.provisional || scope.HasKnownCycle != tc.cycle {
				t.Fatalf("scope = %+v", scope)
			}
		})
	}
}

func TestSnapshotsCodeCycleCellsAndCrossCellsApart(t *testing.T) {
	// Given an unresolved scope with a three-DP cycle, one more cross cell in it, and one cross cell outside it
	scope := snapUnconditional(t, snapshotFixture("junctions.ad.hcl")).Matrices["dp.a"]

	// When the cell codes are read by FR and DP
	// Then the four cross cells of the cycle are C and the outside cross cell is X
	for _, cell := range [][2]string{{"fr.a2", "dp.a1"}, {"fr.a3", "dp.a2"}, {"fr.a1", "dp.a3"}, {"fr.a1", "dp.a2"}} {
		if got := snapCellCode(t, scope, cell[0], cell[1]); got != "C" {
			t.Errorf("cell %v = %s, want C", cell, got)
		}
	}
	if got := snapCellCode(t, scope, "fr.a1", "dp.a4"); got != "X" {
		t.Errorf("cross cell outside the cycle = %s, want X", got)
	}
	// And paired cells are D, unlisted cells are ?, and the counts add up
	for _, id := range []string{"a1", "a2", "a3", "a4"} {
		if got := snapCellCode(t, scope, "fr."+id, "dp."+id); got != "D" {
			t.Errorf("paired cell %s = %s, want D", id, got)
		}
	}
	if got := snapCellCode(t, scope, "fr.a4", "dp.a1"); got != "?" {
		t.Errorf("unlisted cell = %s, want ?", got)
	}
	if scope.TotalCells != 16 || scope.MaterialCount != 9 || scope.OffDiagMaterialCount != 5 || scope.ZeroCount != 0 || scope.UnknownCount != 7 {
		t.Fatalf("counts = %+v", scope)
	}
	if !slices.Equal(scope.Cycles[0], []string{"dp.a1", "dp.a2", "dp.a3"}) || len(scope.Cycles) != 1 {
		t.Fatalf("cycles = %v", scope.Cycles)
	}
}

func TestSnapshotsDoNotCodePairedNoEffectCellAsDiagonal(t *testing.T) {
	// Given a scope whose only DP has no effect on its requirement
	scope := snapUnconditional(t, snapshotFixture("junctions.ad.hcl")).Matrices["dp.d"]

	// When the cell is read
	// Then it is 0, not D
	if got := snapCellCode(t, scope, "fr.d1", "dp.d1"); got != "0" {
		t.Fatalf("paired cell = %s, want 0", got)
	}
}

func TestSnapshotsGiveEveryActiveDPAnImpact(t *testing.T) {
	// Given a design with a parent DP, two leaf DPs, and an inactive DP
	snapshot := snapUnconditional(t, snapshotFixture("inherit.ad.hcl"))

	// When the impacts are read
	// Then there is one impact for each active DP and none for the inactive DP
	keys := make([]string, 0, len(snapshot.Impacts))
	for key := range snapshot.Impacts {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	if want := []string{"dp.first", "dp.root", "dp.second"}; !slices.Equal(keys, want) {
		t.Fatalf("impact keys = %v, want %v", keys, want)
	}
	// And a parent DP takes its sibling column, while a leaf DP takes the master column
	if got := snapshot.Impacts["dp.root"].AffectedFRs; !slices.Equal(got, []string{"fr.root"}) {
		t.Errorf("dp.root affects %v", got)
	}
	first := snapshot.Impacts["dp.first"]
	if !slices.Equal(first.AffectedFRs, []string{"fr.first", "fr.second"}) || !slices.Equal(first.Needs, []string{"need.outcome"}) {
		t.Errorf("dp.first impact = %+v", first)
	}
}

func TestSnapshotsSplitInfluenceSupportGapsFromFindings(t *testing.T) {
	// Given one influence with a premise and one influence without support
	runs := snapshotRuns(t, snapshotFixture("support.ad.hcl"))
	snapshots, _ := newBuilder(runs[0].Result).snapshots(runs)
	got := snapshots[unconditionalSnapshot]

	// When the support gaps are read
	// Then the bare influence is listed by its index and the premise gap stays a finding
	if !slices.Equal(got.SupportGapInf, []int{1}) {
		t.Fatalf("support_gap_inf = %v, want [1]", got.SupportGapInf)
	}
	var gaps []FindingRecord
	for _, finding := range got.Findings {
		if finding.Code == result.CodeSupportGap {
			gaps = append(gaps, finding)
		}
	}
	if len(gaps) != 1 || gaps[0].Subject != "assumption.premise" || gaps[0].Tier != "evidence" || gaps[0].Severity != "warning" || gaps[0].Loc == "" {
		t.Fatalf("support gap findings = %+v", gaps)
	}
	// And the finding counts include both kinds
	if got.FindingCounts[result.CodeSupportGap] != 2 {
		t.Fatalf("finding_counts = %v", got.FindingCounts)
	}
}

func TestSnapshotsTierFindingsAndCountSeverities(t *testing.T) {
	// Given an assessment with a missing-scenario warning
	runs := snapshotRuns(t, filepath.Join("..", "..", "examples", "minimal.ad.hcl"))
	snapshots, _ := newBuilder(runs[0].Result).snapshots(runs)
	got := snapshots[unconditionalSnapshot]

	// When the findings are read
	// Then the finding has the design tier and a location
	found := false
	for _, finding := range got.Findings {
		if finding.Code == result.CodeMissingLeafScenario {
			found = true
			if finding.Tier != "design" || finding.Severity != "warning" || finding.Loc == "" {
				t.Errorf("finding = %+v", finding)
			}
		}
	}
	if !found {
		t.Fatal("no missing_leaf_scenario finding")
	}
	// And the influence support gaps are counted, not listed
	if len(got.SupportGapInf) == 0 || got.FindingCounts[result.CodeSupportGap] != len(got.SupportGapInf) {
		t.Fatalf("support_gap_inf = %v, counts = %v", got.SupportGapInf, got.FindingCounts)
	}
	for _, finding := range got.Findings {
		if finding.Code == result.CodeSupportGap {
			t.Errorf("an influence support gap is listed: %+v", finding)
		}
	}
	// And the severity counts equal the tally of the findings of the result
	var errors, warnings int
	for _, finding := range runs[0].Result.Findings {
		if finding.Severity == result.Error {
			errors++
		} else {
			warnings++
		}
	}
	if got.ErrorCount != errors || got.WarningCount != warnings {
		t.Fatalf("counts = %d errors, %d warnings; want %d and %d", got.ErrorCount, got.WarningCount, errors, warnings)
	}
}

func TestFindingTierSeparatesEvidenceFromDesign(t *testing.T) {
	// Given the finding codes of the evidence tier and two design codes
	evidence := []string{result.CodeSupportGap, result.CodeUnresolvedFeasibility, result.CodeInfeasibleCandidate, result.CodeInvalidEvidence, result.CodeIncomparableEvidence}
	design := []string{result.CodeMissingLeafScenario, result.CodeUnresolvedInfluence}

	// When the tier of each is read
	// Then the evidence codes are evidence and the others are design
	for _, code := range evidence {
		if got := findingTier(code); got != "evidence" {
			t.Errorf("tier of %s = %s", code, got)
		}
	}
	for _, code := range design {
		if got := findingTier(code); got != "design" {
			t.Errorf("tier of %s = %s", code, got)
		}
	}
}
