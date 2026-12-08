package assessment

import (
	"slices"
	"testing"

	"github.com/axiomatic-design-hcl/adhcl/internal/model"
)

// orderTestScope classifies a scope from a compact table. Each DP controls the FR at the same
// position unless controls says otherwise.
func orderTestScope(t *testing.T, frs, dps []model.ID, table []string, controls map[model.ID][]model.ID) ScopeResult {
	t.Helper()
	matrix := classifyTestMatrix(t, frs, dps, table)
	scope, _ := Classify(matrix, controls)
	return scope
}

func orderTestRequirePaired(t *testing.T, scope ScopeResult, frs, dps []model.ID) {
	t.Helper()
	if len(frs) > len(dps) {
		t.Fatalf("FRs = %v, want at most one for each DP in %v", frs, dps)
	}
	for i, fr := range frs {
		if scope.Pairing[fr] != dps[i] {
			t.Fatalf("FR %s at position %d is paired with %q, want the DP %q at that position", fr, i, scope.Pairing[fr], dps[i])
		}
	}
}

func TestDisplayOrderEqualsTheOrderOfADecoupledScope(t *testing.T) {
	// Given a decoupled scope in which the second DP must come first.
	frs, dps := []model.ID{"fr.a", "fr.b"}, []model.ID{"dp.a", "dp.b"}
	scope := orderTestScope(t, frs, dps, []string{"XX", "0X"},
		map[model.ID][]model.ID{"dp.a": {"fr.a"}, "dp.b": {"fr.b"}})
	classifyTestRequireClassification(t, scope, "decoupled")

	// When the display axes are derived.
	gotFRs, gotDPs := DisplayAxes(scope)

	// Then the DPs follow the scope order and each FR sits beside its paired DP.
	if want := []model.ID{"dp.b", "dp.a"}; !slices.Equal(DisplayOrder(scope), want) || !slices.Equal(gotDPs, want) {
		t.Fatalf("DPs = %v, want %v", gotDPs, want)
	}
	if want := []model.ID{"fr.b", "fr.a"}; !slices.Equal(gotFRs, want) {
		t.Fatalf("FRs = %v, want %v", gotFRs, want)
	}
	orderTestRequirePaired(t, scope, gotFRs, gotDPs)
}

func TestDisplayOrderKeepsCycleMembersAdjacentInAnUnresolvedScope(t *testing.T) {
	// Given an unresolved scope with an unknown cell, a cycle between dp.b and dp.d, dp.c
	// before the cycle, and dp.a after it.
	frs := []model.ID{"fr.a", "fr.b", "fr.c", "fr.d"}
	dps := []model.ID{"dp.a", "dp.b", "dp.c", "dp.d"}
	scope := orderTestScope(t, frs, dps, []string{"X00X", "0XXX", "?0X0", "0X0X"},
		map[model.ID][]model.ID{"dp.a": {"fr.a"}, "dp.b": {"fr.b"}, "dp.c": {"fr.c"}, "dp.d": {"fr.d"}})
	classifyTestRequireClassification(t, scope, "unresolved")
	if len(scope.Order) != 0 || len(scope.Cycles) != 1 {
		t.Fatalf("order = %v and cycles = %v, want no order and one cycle", scope.Order, scope.Cycles)
	}

	// When the display axes are derived.
	gotFRs, gotDPs := DisplayAxes(scope)

	// Then the cycle is one unit, every known precedence edge between units runs forward, and
	// each FR sits beside its paired DP.
	if want := []model.ID{"dp.c", "dp.b", "dp.d", "dp.a"}; !slices.Equal(gotDPs, want) {
		t.Fatalf("DPs = %v, want %v", gotDPs, want)
	}
	if want := []model.ID{"fr.c", "fr.b", "fr.d", "fr.a"}; !slices.Equal(gotFRs, want) {
		t.Fatalf("FRs = %v, want %v", gotFRs, want)
	}
	orderTestRequirePaired(t, scope, gotFRs, gotDPs)
}

func TestDisplayOrderPlacesTheDPsOfACoupledScopeAsOneUnit(t *testing.T) {
	// Given a coupled scope whose DPs all affect each other's FR.
	frs, dps := []model.ID{"fr.a", "fr.b"}, []model.ID{"dp.a", "dp.b"}
	scope := orderTestScope(t, frs, dps, []string{"XX", "XX"},
		map[model.ID][]model.ID{"dp.a": {"fr.a"}, "dp.b": {"fr.b"}})
	classifyTestRequireClassification(t, scope, "coupled")

	// When the display axes are derived.
	gotFRs, gotDPs := DisplayAxes(scope)

	// Then the unit keeps its authored order.
	if !slices.Equal(gotDPs, dps) || !slices.Equal(gotFRs, frs) {
		t.Fatalf("axes = %v and %v, want %v and %v", gotFRs, gotDPs, frs, dps)
	}
}

func TestDisplayOrderPlacesAnUnpairedDPAfterTheDPsThatItFollows(t *testing.T) {
	// Given more DPs than FRs, where dp.c controls nothing and dp.b affects fr.a.
	frs, dps := []model.ID{"fr.a", "fr.b"}, []model.ID{"dp.a", "dp.b", "dp.c"}
	scope := orderTestScope(t, frs, dps, []string{"XX0", "0X0"},
		map[model.ID][]model.ID{"dp.a": {"fr.a"}, "dp.b": {"fr.b"}})
	classifyTestRequireClassification(t, scope, "unresolved")
	if len(scope.Pairing) != 2 {
		t.Fatalf("pairing = %v, want both FRs paired", scope.Pairing)
	}

	// When the display axes are derived.
	gotFRs, gotDPs := DisplayAxes(scope)

	// Then the paired DPs follow the precedence edge, the unpaired DP comes last in authored
	// position, and the FRs sit beside their DPs.
	if want := []model.ID{"dp.b", "dp.a", "dp.c"}; !slices.Equal(gotDPs, want) {
		t.Fatalf("DPs = %v, want %v", gotDPs, want)
	}
	if want := []model.ID{"fr.b", "fr.a"}; !slices.Equal(gotFRs, want) {
		t.Fatalf("FRs = %v, want %v", gotFRs, want)
	}
	orderTestRequirePaired(t, scope, gotFRs, gotDPs)
}

func TestDisplayOrderKeepsTheAuthoredOrderWithoutAPairing(t *testing.T) {
	// Given a scope in which fr.b has no controlling DP, so no pairing exists.
	frs, dps := []model.ID{"fr.a", "fr.b"}, []model.ID{"dp.a", "dp.b"}
	scope := orderTestScope(t, frs, dps, []string{"X0", "0X"},
		map[model.ID][]model.ID{"dp.a": {"fr.a"}})
	if len(scope.Pairing) != 0 {
		t.Fatalf("pairing = %v, want none", scope.Pairing)
	}

	// When the display axes are derived.
	gotFRs, gotDPs := DisplayAxes(scope)

	// Then both axes keep their authored order.
	if !slices.Equal(gotDPs, dps) || !slices.Equal(gotFRs, frs) {
		t.Fatalf("axes = %v and %v, want %v and %v", gotFRs, gotDPs, frs, dps)
	}
}
