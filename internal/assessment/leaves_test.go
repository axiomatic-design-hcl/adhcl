package assessment

import (
	"slices"
	"testing"

	"github.com/axiomatic-design-hcl/adhcl/internal/model"
)

func TestLeafFRsAndLeafDPsKeepOnlyActiveLeaves(t *testing.T) {
	// Given a branch with a parent FR, a child FR, a second leaf branch, and a proposed alternate DP.
	snapshot := hierarchyTestSnapshot(t, hierarchyTestDesign, hierarchyTestStoreTree, hierarchyTestReportBranch, hierarchyTestAlternateReporter)

	// When the active leaves are listed.
	frs := LeafFRs(snapshot)
	dps := LeafDPs(snapshot)

	// Then the parent FR, the parent DP, and the inactive DP are left out, in authored order.
	leavesTestRequireIDs(t, "leaf FRs", frs, "fr.cache_hit", "fr.report")
	leavesTestRequireIDs(t, "leaf DPs", dps, "dp.cache", "dp.reporter")
}

func TestLeafDPsListsASharedDPOnce(t *testing.T) {
	// Given one DP that controls two leaf FRs.
	snapshot := hierarchyTestSnapshot(t, hierarchyTestDesign, hierarchyTestSharedWriter)

	// When the active leaves are listed.
	frs := LeafFRs(snapshot)
	dps := LeafDPs(snapshot)

	// Then both FRs are leaves and the DP appears once.
	leavesTestRequireIDs(t, "leaf FRs", frs, "fr.capture", "fr.admit")
	leavesTestRequireIDs(t, "leaf DPs", dps, "dp.writer")
}

func leavesTestRequireIDs(t *testing.T, label string, got []model.ID, want ...model.ID) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Fatalf("%s = %v, want %v", label, got, want)
	}
}
