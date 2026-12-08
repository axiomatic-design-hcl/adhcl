package assessment

import (
	"github.com/axiomatic-design-hcl/adhcl/internal/model"
	"github.com/axiomatic-design-hcl/adhcl/internal/selection"
)

// LeafFRs returns the active leaf FRs in authored order. They are the rows of the master matrix.
func LeafFRs(snapshot *selection.Snapshot) []model.ID {
	var leaves []model.ID
	for _, fr := range snapshot.Graph.Core.FRs {
		if isLeafFR(snapshot, fr.ID) {
			leaves = append(leaves, fr.ID)
		}
	}
	return leaves
}

// LeafDPs returns the active leaf DPs in authored order. Each DP appears once,
// even when it controls several FRs. They are the columns of the master matrix.
func LeafDPs(snapshot *selection.Snapshot) []model.ID {
	var leaves []model.ID
	for _, dp := range snapshot.Graph.Core.DPs {
		if isLeafDP(snapshot, dp.ID) {
			leaves = append(leaves, dp.ID)
		}
	}
	return leaves
}
