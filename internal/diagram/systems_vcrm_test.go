package diagram

import "testing"

// vcrmEvidenceRow finds the recorded-result row of the VCRM.
func vcrmEvidenceRow(t *testing.T, grid GridMatrix) GridRow {
	t.Helper()
	for _, r := range grid.Rows {
		if r.Text == recordedResultRow {
			return r
		}
	}
	t.Fatalf("no recorded result row in grid %q", grid.Title)
	return GridRow{}
}

func TestVCRMMarksEqualVerifiesReferences(t *testing.T) {
	// Given the fixture and the verifies references of its scenarios
	_, b := matricesBuilder(t, "")
	references := 0
	for _, scenario := range b.core.Scenarios {
		references += len(scenario.Verifies.Items)
	}

	// When the VCRM is built
	grid := b.vcrm().Parts[0]

	// Then each reference is one V in the column of its scenario, and there are no other marks
	for _, scenario := range b.core.Scenarios {
		for _, ref := range scenario.Verifies.Items {
			if cell := matricesCell(t, grid, string(ref.Target), string(scenario.ID)); cell.Symbol != symbolVerifies {
				t.Errorf("%s by %s = %q, want V", ref.Target, scenario.ID, cell.Symbol)
			}
		}
	}
	if got := matricesCountSymbol([]GridMatrix{grid}, symbolVerifies); got != references {
		t.Errorf("V marks = %d, want %d verifies references", got, references)
	}
}

func TestVCRMCriterionWithoutScenarioIsMissing(t *testing.T) {
	// Given the fixture, where the usable criterion has no verifying scenario
	_, b := matricesBuilder(t, "")

	// When the VCRM is built
	grid := b.vcrm().Parts[0]
	row := matricesRow(t, grid, "fr.intake.criterion.usable")

	// Then the row is marked Missing and its count is zero
	if row.Gap != gapMissing {
		t.Errorf("row gap = %q, want Missing", row.Gap)
	}
	if count := row.Cells[len(row.Cells)-1]; count.Symbol != symbolNone {
		t.Errorf("count = %q, want %q", count.Symbol, symbolNone)
	}
}

func TestVCRMScenarioWithoutCriterionIsLabelled(t *testing.T) {
	// Given the fixture, where smoke verifies no criterion
	_, b := matricesBuilder(t, "")

	// When the VCRM is built
	grid := b.vcrm().Parts[0]

	// Then the smoke column names that it verifies no criterion and has no marks
	for i, header := range grid.Columns {
		if header.Ref.ID != "scenario.smoke" {
			continue
		}
		if header.Gap != gapNoCriterion {
			t.Errorf("smoke column gap = %q, want No criterion", header.Gap)
		}
		for _, r := range grid.Rows {
			if r.Cells[i].Symbol == symbolVerifies {
				t.Errorf("smoke column has a V mark in row %s", r.Ref.ID)
			}
		}
		return
	}
	t.Fatal("no scenario.smoke column")
}

func TestVCRMEvidenceRowShowsRecordedResults(t *testing.T) {
	// Given the fixture, where daily_report has recorded evidence and take_call has none
	_, b := matricesBuilder(t, "")

	// When the VCRM is built
	grid := b.vcrm().Parts[0]
	evidence := vcrmEvidenceRow(t, grid)

	// Then the evidence row links batch_trial under daily_report and names the gap under take_call
	daily := matricesColumnCell(t, grid, evidence, "scenario.daily_report")
	if len(daily.Refs) != 1 || daily.Refs[0].ID != "evidence.batch_trial" {
		t.Errorf("daily_report result refs = %v, want evidence.batch_trial", daily.Refs)
	}
	take := matricesColumnCell(t, grid, evidence, "scenario.take_call")
	if take.Gap != gapNoResult {
		t.Errorf("take_call result gap = %q, want No recorded result", take.Gap)
	}
}
