package assessment

import (
	"slices"
	"testing"

	"github.com/axiomatic-design-hcl/adhcl/internal/model"
)

func TestWithoutInfluenceBreaksACycle(t *testing.T) {
	// Given two DPs that affect each other's requirement
	frs, dps := []model.ID{"fr.a", "fr.b"}, []model.ID{"dp.a", "dp.b"}
	scope := orderTestScope(t, frs, dps, []string{"XX", "XX"}, stagesTestControls(frs, dps))
	classifyTestRequireClassification(t, scope, "coupled")

	// When the scope is assessed without the influence of dp.b on fr.a
	trial := WithoutInfluence(scope, "fr.a", "dp.b")

	// Then it is decoupled with dp.a first
	classifyTestRequireClassification(t, trial, "decoupled")
	if want := []model.ID{"dp.a", "dp.b"}; !slices.Equal(trial.Order, want) {
		t.Fatalf("order = %v, want %v", trial.Order, want)
	}
	// And the assessed scope keeps its influence and its classification
	if scope.Matrix.Cell("fr.a", "dp.b").Effect != EffectMaterial || scope.Classification != Coupled {
		t.Fatal("the trial changed the assessed scope")
	}
}

func TestWithoutInfluenceKeepsOtherUnknownsOpen(t *testing.T) {
	// Given a scope with one known cross influence and one unknown influence
	frs, dps := []model.ID{"fr.a", "fr.b"}, []model.ID{"dp.a", "dp.b"}
	scope := orderTestScope(t, frs, dps, []string{"X?", "XX"}, stagesTestControls(frs, dps))

	// When the scope is assessed without the known cross influence
	trial := WithoutInfluence(scope, "fr.b", "dp.a")

	// Then the scope stays unresolved, because the unknown influence is still open
	classifyTestRequireClassification(t, trial, "unresolved")
	if trial.Matrix.Cell("fr.b", "dp.a").Effect != EffectNone {
		t.Fatal("the trial kept the influence")
	}
}
