package assessment

import (
	"reflect"
	"slices"
	"testing"

	"github.com/axiomatic-design-hcl/adhcl/internal/model"
	"github.com/axiomatic-design-hcl/adhcl/internal/selection"
)

// impactAllTestInfluences gives every DP of the store and report branches one diagonal
// influence, the parent DP included, plus the cross-branch effect of the cache on the report.
// The root scope defaults its unlisted cells to none.
const impactAllTestInfluences = `influence {
  from      = [dp.engine]
  to        = fr.store
  effect    = "material"
  mechanism = "The storage engine decides how each record is stored."
}

influence {
  from      = [dp.cache]
  to        = fr.cache_hit
  effect    = "material"
  mechanism = "The cache decides whether a read is served from memory."
}

influence {
  from      = [dp.reporter]
  to        = fr.report
  effect    = "material"
  mechanism = "The reporter computes the total."
}
`

// impactAllTestAssess selects the default snapshot of the two-branch model and assesses it.
// The scopes include the master scope, as the pipeline passes them to Impacts.
func impactAllTestAssess(t *testing.T) (*selection.Snapshot, []ScopeResult) {
	t.Helper()
	snapshot := hierarchyTestSnapshot(t, hierarchyTestDesign, hierarchyTestStoreTree, hierarchyTestReportBranch,
		hierarchyTestCrossInfluence, hierarchyTestRootDefault, impactAllTestInfluences, hierarchyTestAlternateReporter)
	assessed := Assess(snapshot)
	return snapshot, append(assessed.Scopes, assessed.Master)
}

func impactAllTestFind(t *testing.T, impacts []Impact, dp string) Impact {
	t.Helper()
	for _, impact := range impacts {
		if impact.DP == dp {
			return impact
		}
	}
	t.Fatalf("no impact for %s in %v", dp, impacts)
	return Impact{}
}

func impactAllTestRequire(t *testing.T, label string, got []string, want ...string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Fatalf("%s = %v, want %v", label, got, want)
	}
}

func TestImpactsAllGivesEveryActiveDPAnEntryInAuthoredOrder(t *testing.T) {
	// Given a parent DP, two leaf DPs, and an inactive alternate DP.
	snapshot, scopes := impactAllTestAssess(t)

	// When the impacts of all DPs are built.
	impacts := ImpactsAll(snapshot, scopes)

	// Then each active DP has one entry and the inactive DP has none.
	var got []string
	for _, impact := range impacts {
		got = append(got, impact.DP)
	}
	impactAllTestRequire(t, "impact DPs", got, "dp.engine", "dp.cache", "dp.reporter")
}

func TestImpactsAllUsesTheSiblingColumnOfAParentDP(t *testing.T) {
	// Given a parent DP that is a column of the root scope and not of the master matrix.
	snapshot, scopes := impactAllTestAssess(t)

	// When the impacts of all DPs are built.
	impact := impactAllTestFind(t, ImpactsAll(snapshot, scopes), "dp.engine")

	// Then the root column gives the effects: the stored record is affected, and the report is
	// known to be unaffected because the root scope defaults to none.
	impactAllTestRequire(t, "affected", impact.Affected, "fr.store")
	impactAllTestRequire(t, "possible", impact.Possible)
	impactAllTestRequire(t, "needs", impact.Needs, "need.record_payments")
}

func TestImpactsAllUsesTheMasterColumnOfALeafDP(t *testing.T) {
	// Given a leaf DP whose cache also affects the report of another branch.
	snapshot, scopes := impactAllTestAssess(t)

	// When the impacts of all DPs are built.
	impacts := ImpactsAll(snapshot, scopes)

	// Then the master column shows the cross-branch effect that its own sibling column hides.
	cache := impactAllTestFind(t, impacts, "dp.cache")
	impactAllTestRequire(t, "cache affected", cache.Affected, "fr.cache_hit", "fr.report")
	impactAllTestRequire(t, "cache possible", cache.Possible)
	reporter := impactAllTestFind(t, impacts, "dp.reporter")
	impactAllTestRequire(t, "reporter affected", reporter.Affected, "fr.report")
	impactAllTestRequire(t, "reporter possible", reporter.Possible, "fr.cache_hit")
}

func TestImpactsStaysLimitedToMasterColumnsAndAgreesWithImpactsAll(t *testing.T) {
	// Given the same assessed scopes.
	snapshot, scopes := impactAllTestAssess(t)

	// When both builders run.
	leafOnly := Impacts(snapshot, scopes)
	all := ImpactsAll(snapshot, scopes)

	// Then Impacts lists only the leaf DPs, and each of its entries equals the same entry of ImpactsAll.
	var got []string
	for _, impact := range leafOnly {
		got = append(got, impact.DP)
		if want := impactAllTestFind(t, all, impact.DP); !reflect.DeepEqual(impact, want) {
			t.Fatalf("Impacts entry %+v differs from ImpactsAll entry %+v", impact, want)
		}
	}
	impactAllTestRequire(t, "Impacts DPs", got, "dp.cache", "dp.reporter")
}

func TestImpactOfReadsOnlyTheGivenMatrix(t *testing.T) {
	// Given the root scope matrix and the child scope matrix of the model.
	snapshot, scopes := impactAllTestAssess(t)
	var root, child *Matrix
	for i := range scopes {
		switch {
		case slices.Contains(scopes[i].Matrix.DPs, model.ID("dp.engine")):
			root = &scopes[i].Matrix
		case scopes[i].Matrix.Scope == "dp.engine":
			child = &scopes[i].Matrix
		}
	}
	if root == nil || child == nil {
		t.Fatalf("root = %v and child = %v, want both scopes", root, child)
	}

	// When the impact of the cache is read from the child matrix.
	impact := ImpactOf(snapshot, *child, "dp.cache")

	// Then only the child FR counts, not the report of the other branch.
	impactAllTestRequire(t, "affected", impact.Affected, "fr.cache_hit")
	if again := ImpactOf(snapshot, *root, "dp.engine"); !slices.Equal(again.Affected, []string{"fr.store"}) {
		t.Fatalf("engine affected = %v, want [fr.store]", again.Affected)
	}
}
