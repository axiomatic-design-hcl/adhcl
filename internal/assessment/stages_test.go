package assessment

import (
	"reflect"
	"testing"

	"github.com/axiomatic-design-hcl/adhcl/internal/model"
)

// stagesTestControls pairs the DP at each position with the FR at the same position.
func stagesTestControls(frs, dps []model.ID) map[model.ID][]model.ID {
	controls := make(map[model.ID][]model.ID, len(dps))
	for i, dp := range dps {
		controls[dp] = []model.ID{frs[i]}
	}
	return controls
}

func TestBuildStagesPutADPAfterEveryDPThatAffectsItsRequirement(t *testing.T) {
	// Given dp.a and dp.c without a predecessor, dp.b after dp.a, and dp.d after dp.b and dp.c
	frs := []model.ID{"fr.a", "fr.b", "fr.c", "fr.d"}
	dps := []model.ID{"dp.a", "dp.b", "dp.c", "dp.d"}
	scope := orderTestScope(t, frs, dps, []string{"X000", "XX00", "00X0", "0XXX"}, stagesTestControls(frs, dps))
	classifyTestRequireClassification(t, scope, "decoupled")

	// When the build stages are derived
	stages := BuildStages(scope)

	// Then each DP sits one stage after its last predecessor
	want := [][]model.ID{{"dp.a", "dp.c"}, {"dp.b"}, {"dp.d"}}
	if !reflect.DeepEqual(stages, want) {
		t.Fatalf("stages = %v, want %v", stages, want)
	}
}

func TestBuildStagesKeepACycleInOneStage(t *testing.T) {
	// Given dp.a before a cycle of dp.b and dp.c, and dp.d after the cycle
	frs := []model.ID{"fr.a", "fr.b", "fr.c", "fr.d"}
	dps := []model.ID{"dp.a", "dp.b", "dp.c", "dp.d"}
	scope := orderTestScope(t, frs, dps, []string{"X000", "XXX0", "0XX0", "00XX"}, stagesTestControls(frs, dps))
	classifyTestRequireClassification(t, scope, "coupled")

	// When the build stages are derived
	stages := BuildStages(scope)

	// Then the members of the cycle share one stage between their neighbors
	want := [][]model.ID{{"dp.a"}, {"dp.b", "dp.c"}, {"dp.d"}}
	if !reflect.DeepEqual(stages, want) {
		t.Fatalf("stages = %v, want %v", stages, want)
	}
}

func TestBuildStagesAreAbsentWithoutAPairing(t *testing.T) {
	// Given a scope in which no DP controls fr.b
	scope := orderTestScope(t, []model.ID{"fr.a", "fr.b"}, []model.ID{"dp.a"}, []string{"X", "0"},
		map[model.ID][]model.ID{"dp.a": {"fr.a"}})

	// When the build stages are derived
	stages := BuildStages(scope)

	// Then there are none, because the scope has no order to derive
	if stages != nil {
		t.Fatalf("stages = %v, want none", stages)
	}
}
