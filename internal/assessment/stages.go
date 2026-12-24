package assessment

import "github.com/axiomatic-design-hcl/adhcl/internal/model"

// BuildStages groups the DPs of a scope into stages that can be built one after another. A DP
// sits one stage after the last DP that is known to affect its paired FR, so the DPs of one
// stage are independent of each other, except for the members of one precedence cycle, which
// share a stage. DPs keep their authored order in a stage. A scope without a pairing has no
// stages.
func BuildStages(scope ScopeResult) [][]model.ID {
	if len(scope.Pairing) == 0 {
		return nil
	}
	edges := pairedPrecedence(scope)
	units := precedenceUnits(edges)
	unitOf := make([]int, len(edges))
	for unit, members := range units {
		for _, member := range members {
			unitOf[member] = unit
		}
	}
	level := make([]int, len(units))
	for _, unit := range topologicalOrder(unitEdges(edges, unitOf, len(units))) {
		for _, member := range units[unit] {
			for _, next := range edges[member] {
				if unitOf[next] != unit {
					level[unitOf[next]] = max(level[unitOf[next]], level[unit]+1)
				}
			}
		}
	}
	var stages [][]model.ID
	for index, dp := range scope.Matrix.DPs {
		stage := level[unitOf[index]]
		for len(stages) <= stage {
			stages = append(stages, nil)
		}
		stages[stage] = append(stages[stage], dp)
	}
	return stages
}

// unitEdges lifts the precedence edges between DPs to edges between their units.
func unitEdges(edges [][]int, unitOf []int, units int) [][]int {
	lifted := make([][]int, units)
	for from, targets := range edges {
		for _, to := range targets {
			if unitOf[from] != unitOf[to] {
				lifted[unitOf[from]] = append(lifted[unitOf[from]], unitOf[to])
			}
		}
	}
	return lifted
}
