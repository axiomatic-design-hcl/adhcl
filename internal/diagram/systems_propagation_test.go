package diagram

import (
	"bytes"
	"slices"
	"strings"
	"testing"

	"github.com/axiomatic-design-hcl/adhcl/internal/model"
	"github.com/axiomatic-design-hcl/adhcl/internal/validate"
)

// compareResultFor returns the comparison result of one scenario and one FR.
func compareResultFor(t *testing.T, rows []CompareRow, scenario, fr string) string {
	t.Helper()
	for _, row := range rows {
		if row.Scenario.ID == scenario && row.FR.ID == fr {
			return row.Result
		}
	}
	t.Fatalf("no comparison row for %s and %s", scenario, fr)
	return ""
}

func TestPropagationRowsEqualAssessedImpacts(t *testing.T) {
	// Given the fixture, where the assessment gives the affected and possible FRs of each DP
	_, b := matricesBuilder(t, "")

	// When the propagation grid is built
	grid := b.propagation().Parts[0]

	// Then each DP row marks the affected FRs with A, the possible FRs with ?, and every other FR with 0
	for _, row := range grid.Rows {
		impact, found := impactOf(b.impacts, model.ID(row.Ref.ID))
		if !found {
			t.Fatalf("%s has no assessed impact", row.Ref.ID)
		}
		for i, column := range grid.Columns {
			if column.Ref.ID == "" {
				continue
			}
			want := symbolNone
			switch {
			case slices.Contains(impact.Affected, column.Ref.ID):
				want = symbolAffected
			case slices.Contains(impact.Possible, column.Ref.ID):
				want = symbolUnknown
			}
			if got := row.Cells[i].Symbol; got != want {
				t.Errorf("%s by %s = %q, want %q", row.Ref.ID, column.Ref.ID, got, want)
			}
		}
	}
}

func TestPropagationOmitsInactiveDPs(t *testing.T) {
	// Given the fixture with the default candidate
	_, b := matricesBuilder(t, "")

	// When the propagation grid is built
	grid := b.propagation().Parts[0]

	// Then no inactive DP appears as a row
	for _, r := range grid.Rows {
		if r.Ref.ID == "dp.report_stream" || r.Ref.ID == "dp.report_manual" {
			t.Errorf("inactive %s appears in propagation", r.Ref.ID)
		}
	}
}

func TestPropagationDetectsChangeSolverDifference(t *testing.T) {
	// Given the fixture, where change_solver expects balance_load unaffected though route_solver affects it
	_, b := matricesBuilder(t, "")

	// When the comparison is built
	rows := b.propagation().Compare

	// Then balance_load differs and plan_route agrees
	if got := compareResultFor(t, rows, "scenario.change_solver", "fr.balance_load"); got != resultDiffers {
		t.Errorf("balance_load result = %q, want differs", got)
	}
	if got := compareResultFor(t, rows, "scenario.change_solver", "fr.plan_route"); got != resultAgrees {
		t.Errorf("plan_route result = %q, want agrees", got)
	}
}

func TestPropagationUnknownMatrixCellIsNotAgreement(t *testing.T) {
	// Given the fixture plus a probe scenario that varies report_job and expects capture_call affected, which the matrix leaves unknown
	_, b := matricesBuilder(t, "")
	b.core.Scenarios = append(b.core.Scenarios, model.Scenario{
		Header:         model.Header{ID: "scenario.probe"},
		Kind:           model.ScenarioChange,
		Vary:           []model.Ref{{Target: "dp.report_job"}},
		ExpectAffected: []model.Ref{{Target: "fr.capture_call"}},
	})

	// When the comparison is built
	rows := b.propagation().Compare

	// Then the probe result is unknown
	if got := compareResultFor(t, rows, "scenario.probe", "fr.capture_call"); got != resultUnknown {
		t.Errorf("probe result = %q, want unknown", got)
	}
}

func TestPropagationMaterialEffectOutweighsUnassessedVariedDP(t *testing.T) {
	// Given a probe scenario that varies route_engine, which has no master impact, and route_solver, which affects balance_load
	_, b := matricesBuilder(t, "")
	b.core.Scenarios = append(b.core.Scenarios, model.Scenario{
		Header:           model.Header{ID: "scenario.probe"},
		Kind:             model.ScenarioChange,
		Vary:             []model.Ref{{Target: "dp.route_engine"}, {Target: "dp.route_solver"}},
		ExpectUnaffected: []model.Ref{{Target: "fr.balance_load"}},
	})

	// When the comparison is built
	rows := b.propagation().Compare

	// Then the material effect makes balance_load affected, so the expectation differs
	if got := compareResultFor(t, rows, "scenario.probe", "fr.balance_load"); got != resultDiffers {
		t.Errorf("probe result = %q, want differs", got)
	}
}

func TestPropagationRendersCompareTableFromFixture(t *testing.T) {
	// Given the fixture page built through the validation path
	page := buildFixture(t, validate.Request{Path: matricesFixturePath, Profile: "source"})

	// When the page is rendered
	var out bytes.Buffer
	err := Render(&out, page)

	// Then rendering succeeds and the change-impact comparison table shows its results
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	html := out.String()
	if !strings.Contains(html, `aria-label="Scenario expectations compared with the master matrix"`) {
		t.Errorf("rendered page lacks the scenario comparison table")
	}
	if !strings.Contains(html, resultDiffers) {
		t.Errorf("rendered comparison table lacks the %q result", resultDiffers)
	}
}
