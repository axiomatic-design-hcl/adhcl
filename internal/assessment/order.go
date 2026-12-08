package assessment

import (
	"slices"

	"github.com/axiomatic-design-hcl/adhcl/internal/model"
)

// DisplayOrder returns the DPs of a scope in the order that a reader follows. A scope that has
// a design order returns it. Without one, a scope with a pairing orders the DPs by the known
// material precedence of the paired cells: each precedence cycle is one unit that sits at its
// first member, every edge between units runs forward, and ties go to the lowest authored
// index. A scope without a pairing keeps the authored order. The result must not be changed.
func DisplayOrder(scope ScopeResult) []model.ID {
	if len(scope.Order) > 0 {
		return scope.Order
	}
	if len(scope.Pairing) == 0 {
		return scope.Matrix.DPs
	}
	return condensedOrder(scope)
}

// DisplayAxes returns the FRs and DPs of a scope in display order. The FR at each position is
// the FR that the scope pairs with the DP at that position. FRs without a paired DP follow in
// authored order. A scope without a pairing keeps the authored order of both axes. The results
// must not be changed.
func DisplayAxes(scope ScopeResult) (frs, dps []model.ID) {
	dps = DisplayOrder(scope)
	if len(scope.Pairing) == 0 {
		return scope.Matrix.FRs, dps
	}
	owner := make(map[model.ID]model.ID, len(scope.Pairing))
	for fr, dp := range scope.Pairing {
		owner[dp] = fr
	}
	frs = make([]model.ID, 0, len(scope.Matrix.FRs))
	placed := make(map[model.ID]bool, len(scope.Pairing))
	for _, dp := range dps {
		if fr, ok := owner[dp]; ok {
			frs = append(frs, fr)
			placed[fr] = true
		}
	}
	for _, fr := range scope.Matrix.FRs {
		if !placed[fr] {
			frs = append(frs, fr)
		}
	}
	return frs, dps
}

// condensedOrder orders the DPs by running Kahn's algorithm on the precedence edges between
// the strongly connected units of the scope.
func condensedOrder(scope ScopeResult) []model.ID {
	dps := scope.Matrix.DPs
	edges := pairedPrecedence(scope)
	units := precedenceUnits(edges)
	unitOf := make([]int, len(dps))
	for unit, members := range units {
		for _, member := range members {
			unitOf[member] = unit
		}
	}
	unitEdges := make([][]int, len(units))
	for from, targets := range edges {
		for _, to := range targets {
			if unitOf[from] != unitOf[to] {
				unitEdges[unitOf[from]] = append(unitEdges[unitOf[from]], unitOf[to])
			}
		}
	}
	order := make([]model.ID, 0, len(dps))
	for _, unit := range topologicalOrder(unitEdges) {
		order = append(order, idsAt(dps, units[unit])...)
	}
	return order
}

// pairedPrecedence returns, for each DP index, the DP indices that must follow it. DP a
// precedes DP b when a materially affects the FR that the scope pairs with b. Conflicting
// cells are not known effects, so they add no edge.
func pairedPrecedence(scope ScopeResult) [][]int {
	dps := scope.Matrix.DPs
	index := indexByID(dps)
	edges := make([][]int, len(dps))
	for _, fr := range scope.Matrix.FRs {
		target, paired := index[scope.Pairing[fr]]
		if !paired {
			continue
		}
		for source, dp := range dps {
			if source != target && isKnownMaterial(scope.Matrix.Cell(fr, dp)) {
				edges[source] = append(edges[source], target)
			}
		}
	}
	return edges
}

// precedenceUnits groups the DP indices into strongly connected units. Each unit lists its
// members in ascending order, and the units run in order of their first member.
func precedenceUnits(edges [][]int) [][]int {
	units := stronglyConnectedComponents(edges)
	for _, members := range units {
		slices.Sort(members)
	}
	slices.SortFunc(units, func(a, b []int) int { return a[0] - b[0] })
	return units
}
