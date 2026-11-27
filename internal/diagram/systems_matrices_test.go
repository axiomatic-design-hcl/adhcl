package diagram

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/axiomatic-design-hcl/adhcl/internal/assessment"
	"github.com/axiomatic-design-hcl/adhcl/internal/model"
	"github.com/axiomatic-design-hcl/adhcl/internal/validate"
)

const (
	matricesFixturePath = "testdata/systems.ad.hcl"
	matricesCandidate   = "decision.reporting.candidate.stream"
)

// matricesBuilder validates the systems fixture and wraps it in a builder.
func matricesBuilder(t *testing.T, candidate string) (validate.Result, *builder) {
	t.Helper()
	res := validate.Run(validate.Request{
		Path:      filepath.Join(matricesFixturePath),
		Profile:   "source",
		Candidate: candidate,
	})
	return res, newBuilder(res)
}

// matricesCell finds the cell at the given row and column IDs.
func matricesCell(t *testing.T, grid GridMatrix, row, column string) GridCell {
	t.Helper()
	col := -1
	for i, header := range grid.Columns {
		if header.Ref.ID == column {
			col = i
		}
	}
	if col < 0 {
		t.Fatalf("column %s not in grid %q", column, grid.Title)
	}
	for _, r := range grid.Rows {
		if r.Ref.ID == row {
			return r.Cells[col]
		}
	}
	t.Fatalf("row %s not in grid %q", row, grid.Title)
	return GridCell{}
}

// matricesRow finds the row with the given ID.
func matricesRow(t *testing.T, grid GridMatrix, id string) GridRow {
	t.Helper()
	for _, r := range grid.Rows {
		if r.Ref.ID == id {
			return r
		}
	}
	t.Fatalf("row %s not in grid %q", id, grid.Title)
	return GridRow{}
}

// matricesHasColumn reports whether the grid has a column with the given ID.
func matricesHasColumn(grid GridMatrix, id string) bool {
	for _, header := range grid.Columns {
		if header.Ref.ID == id {
			return true
		}
	}
	return false
}

// matricesCountSymbol counts the cells whose symbol equals the given symbol.
func matricesCountSymbol(grid GridMatrix, symbol string) int {
	count := 0
	for _, r := range grid.Rows {
		for _, cell := range r.Cells {
			if cell.Symbol == symbol {
				count++
			}
		}
	}
	return count
}

// matricesEvidenceRow finds the recorded-result row of the VCRM.
func matricesEvidenceRow(t *testing.T, grid GridMatrix) GridRow {
	t.Helper()
	for _, r := range grid.Rows {
		if r.GridHeader.Text == recordedResultRow {
			return r
		}
	}
	t.Fatalf("no recorded result row in grid %q", grid.Title)
	return GridRow{}
}

// matricesColumnCell finds the cell of a row at the column with the given ID.
func matricesColumnCell(t *testing.T, grid GridMatrix, row GridRow, column string) GridCell {
	t.Helper()
	for i, header := range grid.Columns {
		if header.Ref.ID == column {
			return row.Cells[i]
		}
	}
	t.Fatalf("column %s not in grid %q", column, grid.Title)
	return GridCell{}
}

// mdmBlockFor returns the MDM block between two domains.
func mdmBlockFor(t *testing.T, view MDMView, row, column string) MDMBlock {
	t.Helper()
	for _, block := range view.Blocks {
		if block.Row == row && block.Column == column {
			return block
		}
	}
	t.Fatalf("no MDM block %s by %s", row, column)
	return MDMBlock{}
}

// blockGrid returns the first grid of a block that renders one.
func blockGrid(t *testing.T, block MDMBlock) GridMatrix {
	t.Helper()
	if len(block.Parts) == 0 {
		t.Fatalf("block %s by %s renders no grid", block.Row, block.Column)
	}
	return block.Parts[0]
}

func TestDSMFixtureMarksCycleBlock(t *testing.T) {
	// Given the fixture, where route_solver and load_balancer depend on each other
	_, b := matricesBuilder(t, "")

	// When the DSM is built
	view := b.dsm()

	// Then both directions of the cycle are marked inside the cycle block
	grid := view.Parts[0]
	forward := matricesCell(t, grid, "dp.route_solver", "dp.load_balancer")
	backward := matricesCell(t, grid, "dp.load_balancer", "dp.route_solver")
	if forward.Symbol != symbolMaterial || !forward.Cycle {
		t.Errorf("route_solver to load_balancer = %q cycle %v, want a marked cycle cell", forward.Symbol, forward.Cycle)
	}
	if backward.Symbol != symbolMaterial || !backward.Cycle {
		t.Errorf("load_balancer to route_solver = %q cycle %v, want a marked cycle cell", backward.Symbol, backward.Cycle)
	}
}

func TestDSMListsCycleMembersInDesignOrder(t *testing.T) {
	// Given the fixture with one cycle between route_solver and load_balancer
	_, b := matricesBuilder(t, "")

	// When the DSM is built
	view := b.dsm()

	// Then one cycle lists its members in design order
	if len(view.Cycles) != 1 {
		t.Fatalf("cycles = %d, want 1", len(view.Cycles))
	}
	got := []string{view.Cycles[0].Members[0].ID, view.Cycles[0].Members[1].ID}
	if got[0] != "dp.route_solver" || got[1] != "dp.load_balancer" {
		t.Errorf("cycle members = %v, want [dp.route_solver dp.load_balancer]", got)
	}
}

func TestDSMMarkAboveDiagonalIsInsideACycle(t *testing.T) {
	// Given the fixture DSM, where a mark above the diagonal is feedback
	_, b := matricesBuilder(t, "")
	grid := b.dsm().Parts[0]

	// When every cell above the diagonal is inspected
	// Then each marked cell above the diagonal belongs to a cycle block
	for i, row := range grid.Rows {
		for j, cell := range row.Cells {
			if j <= i || cell.Symbol != symbolMaterial {
				continue
			}
			if !cell.Cycle {
				t.Errorf("mark at row %d column %d is above the diagonal but outside a cycle", i, j)
			}
		}
	}
}

func TestDSMUnknownCellShowsQuestionMark(t *testing.T) {
	// Given the fixture, where report_job's influence on capture_call is unknown
	_, b := matricesBuilder(t, "")

	// When the DSM is built
	grid := b.dsm().Parts[0]

	// Then call_form to report_job shows an unknown symbol, never zero
	cell := matricesCell(t, grid, "dp.call_form", "dp.report_job")
	if cell.Symbol != symbolUnknown || cell.Class != cellUnknown {
		t.Errorf("call_form to report_job = %q class %q, want unknown", cell.Symbol, cell.Class)
	}
}

func TestDSMOmitsInactiveDPs(t *testing.T) {
	// Given the fixture with the default candidate, where report_stream is proposed and report_manual is rejected
	_, b := matricesBuilder(t, "")

	// When the DSM is built
	grid := b.dsm().Parts[0]

	// Then neither inactive DP appears on either axis
	for _, id := range []string{"dp.report_stream", "dp.report_manual"} {
		if matricesHasColumn(grid, id) {
			t.Errorf("inactive %s appears in the DSM", id)
		}
	}
}

func TestDSMFollowsCandidateSnapshot(t *testing.T) {
	// Given the fixture with the stream candidate selected
	_, b := matricesBuilder(t, matricesCandidate)

	// When the DSM is built
	grid := b.dsm().Parts[0]

	// Then report_stream is active and report_job is not
	if !matricesHasColumn(grid, "dp.report_stream") {
		t.Errorf("active dp.report_stream missing from the DSM")
	}
	if matricesHasColumn(grid, "dp.report_job") {
		t.Errorf("inactive dp.report_job appears in the DSM")
	}
}

func TestDSMGapWhenPairingIsMissing(t *testing.T) {
	// Given the fixture with the master scope pairing removed
	res, _ := matricesBuilder(t, "")
	assessment.MasterScope(res.Scopes).Pairing = nil
	b := newBuilder(res)

	// When the DSM is built
	view := b.dsm()

	// Then the DSM has no data and renders no grid
	if view.HasData() {
		t.Errorf("HasData() = true, want false when no FR to DP pairing exists")
	}
	if len(view.Parts) != 0 {
		t.Errorf("grids = %d, want 0", len(view.Parts))
	}
}

func TestMDMSummaryCountsMatchDetailBlocks(t *testing.T) {
	// Given the fixture
	_, b := matricesBuilder(t, "")

	// When the MDM is built
	view := b.mdm()

	// Then each summary count equals the number of marked cells in its detail block
	for _, block := range view.Blocks {
		marks := 0
		for _, grid := range block.Parts {
			for _, r := range grid.Rows {
				for _, cell := range r.Cells {
					if cell.Class != cellDiagonal && cell.Symbol != "" && cell.Symbol != symbolNone && cell.Symbol != symbolUnknown {
						marks++
					}
				}
			}
		}
		if block.Marks != marks {
			t.Errorf("block %s x %s marks = %d, detail has %d", block.Row, block.Column, block.Marks, marks)
		}
	}
}

func TestMDMFRByDPBlockMatchesMasterMatrix(t *testing.T) {
	// Given the fixture, where capture_call is material for call_form, none for address_check, and unknown for report_job
	res, b := matricesBuilder(t, "")
	master := assessment.MasterScope(res.Scopes)

	// When the MDM is built
	grid := blockGrid(t, mdmBlockFor(t, b.mdm(), "FR", "DP"))

	// Then each FR by DP cell matches the effect stored in the master matrix
	for _, dp := range []model.ID{"dp.call_form", "dp.address_check", "dp.report_job"} {
		want := map[assessment.Effect]string{
			assessment.EffectMaterial: symbolMaterial,
			assessment.EffectNone:     symbolNone,
			assessment.EffectUnknown:  symbolUnknown,
		}[master.Matrix.Cell("fr.capture_call", dp).Effect]
		got := matricesCell(t, grid, "fr.capture_call", string(dp)).Symbol
		if got != want {
			t.Errorf("capture_call by %s = %q, want %q", dp, got, want)
		}
	}
}

func TestMDMEmptyBlockShowsGapWhenFieldIsAbsent(t *testing.T) {
	// Given the fixture with no process variables declared
	_, b := matricesBuilder(t, "")
	b.core.PVs = nil

	// When the MDM is built
	block := mdmBlockFor(t, b.mdm(), "DP", "PV")

	// Then the DP by PV block is empty and marked as a gap
	if !block.Empty {
		t.Errorf("DP by PV block Empty = false, want true when no PV is declared")
	}
	if block.Field == "" {
		t.Errorf("DP by PV block names no field for the gap")
	}
}

func TestVCRMMarksEqualVerifiesReferences(t *testing.T) {
	// Given the fixture, where the scenarios verify six criterion references in total
	_, b := matricesBuilder(t, "")

	// When the VCRM is built
	grid := b.vcrm().Parts[0]

	// Then the V marks equal those references and each lies in its scenario's column
	if got := matricesCountSymbol(grid, symbolVerifies); got != 6 {
		t.Errorf("V marks = %d, want 6", got)
	}
	if cell := matricesCell(t, grid, "fr.plan_route.criterion.plan_time", "scenario.plan_peak"); cell.Symbol != symbolVerifies {
		t.Errorf("plan_time by plan_peak = %q, want V", cell.Symbol)
	}
}

func TestVCRMCriterionWithoutScenarioIsMissing(t *testing.T) {
	// Given the fixture, where the usable criterion has no verifying scenario
	_, b := matricesBuilder(t, "")

	// When the VCRM is built
	grid := b.vcrm().Parts[0]
	row := matricesRow(t, grid, "fr.intake.criterion.usable")

	// Then the row is marked Missing and its count is zero
	if row.GridHeader.Gap != gapMissing {
		t.Errorf("row gap = %q, want Missing", row.GridHeader.Gap)
	}
	count := row.Cells[len(row.Cells)-1]
	if count.Symbol != symbolNone {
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
	}
}

func TestVCRMEvidenceRowShowsRecordedResults(t *testing.T) {
	// Given the fixture, where daily_report has recorded evidence and take_call has none
	_, b := matricesBuilder(t, "")

	// When the VCRM is built
	grid := b.vcrm().Parts[0]
	evidence := matricesEvidenceRow(t, grid)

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

func TestAllocationMarksRealizesReferences(t *testing.T) {
	// Given the fixture, where four modules and two process variables realize design parameters
	_, b := matricesBuilder(t, "")

	// When the allocation is built
	grids := b.allocation().Realization

	// Then six R marks appear, including the solver library under route_solver
	total := 0
	for _, grid := range grids {
		total += matricesCountSymbol(grid, symbolRealizes)
	}
	if total != 6 {
		t.Errorf("R marks = %d, want 6", total)
	}
	cell := matricesCell(t, grids[0], "dp.route_solver", "pv.solver_lib")
	if cell.Symbol != symbolRealizes {
		t.Errorf("route_solver by solver_lib = %q, want R", cell.Symbol)
	}
}

func TestAllocationUnrealizedDPShowsNotRealized(t *testing.T) {
	// Given the fixture, where load_balancer is realized by no module and no process variable
	_, b := matricesBuilder(t, "")

	// When the allocation is built
	grids := b.allocation().Realization

	// Then the load_balancer row is marked Not realized
	found := false
	for _, grid := range grids {
		for _, r := range grid.Rows {
			if r.Ref.ID == "dp.load_balancer" {
				found = true
				if r.GridHeader.Gap != gapNotRealized {
					t.Errorf("load_balancer row gap = %q, want Not realized", r.GridHeader.Gap)
				}
			}
		}
	}
	if !found {
		t.Fatalf("dp.load_balancer row not in the allocation")
	}
}

func TestAllocationStateTableMarksEachReader(t *testing.T) {
	// Given the fixture, where call_record is read by address_check and route_solver
	_, b := matricesBuilder(t, "")

	// When the allocation is built
	states := b.allocation().States

	// Then both readers are marked R in the call_record row
	for _, dp := range []string{"dp.address_check", "dp.route_solver"} {
		cell := matricesCell(t, states[0], "state.call_record", dp)
		if cell.Symbol != symbolRealizes {
			t.Errorf("call_record by %s = %q, want R", dp, cell.Symbol)
		}
	}
}

func TestN2UndeclaredDependenciesDifferFromEmptyList(t *testing.T) {
	// Given the fixture, where reports declares no dependencies and intake omits the field
	_, b := matricesBuilder(t, "")

	// When the N2 is built
	grid := b.n2().Parts[0]

	// Then reports shows known zeros, and intake shows Not declared with unknown cells
	reports := matricesRow(t, grid, "module.reports")
	if reports.GridHeader.Gap != "" {
		t.Errorf("reports row gap = %q, want none for a declared empty list", reports.GridHeader.Gap)
	}
	if got := matricesCell(t, grid, "module.reports", "module.intake").Symbol; got != symbolNone {
		t.Errorf("reports to intake = %q, want %q", got, symbolNone)
	}
	intake := matricesRow(t, grid, "module.intake")
	if intake.GridHeader.Gap != gapNotDeclared {
		t.Errorf("intake row gap = %q, want Not declared", intake.GridHeader.Gap)
	}
	if cell := matricesCell(t, grid, "module.intake", "module.address"); cell.Symbol != symbolUnknown {
		t.Errorf("intake to address = %q, want %q", cell.Symbol, symbolUnknown)
	}
}

func TestN2DependencyMarksAndCycle(t *testing.T) {
	// Given the fixture, where address and routing depend on each other
	_, b := matricesBuilder(t, "")
	view := b.n2()
	grid := view.Parts[0]

	// When the N2 is inspected
	forward := matricesCell(t, grid, "module.address", "module.routing")
	backward := matricesCell(t, grid, "module.routing", "module.address")

	// Then both dependency marks sit inside one cycle block
	if forward.Symbol != symbolDepends || !forward.Cycle {
		t.Errorf("address to routing = %q cycle %v, want D in a cycle", forward.Symbol, forward.Cycle)
	}
	if backward.Symbol != symbolDepends || !backward.Cycle {
		t.Errorf("routing to address = %q cycle %v, want D in a cycle", backward.Symbol, backward.Cycle)
	}
	if len(view.Cycles) != 1 {
		t.Fatalf("cycles = %d, want 1", len(view.Cycles))
	}
	if view.Cycles[0].Members[0].ID != "module.address" || view.Cycles[0].Members[1].ID != "module.routing" {
		t.Errorf("cycle members = %v, want address and routing", view.Cycles[0].Members)
	}
}

func TestPropagationRowsEqualAssessedImpacts(t *testing.T) {
	// Given the fixture, where the assessment gives the affected and possible FRs for each DP
	res, b := matricesBuilder(t, "")
	impacts := assessment.Impacts(res.Snapshot, res.Scopes)

	// When the propagation grid is built
	grid := b.propagation().Parts[0]

	// Then each DP row marks exactly the assessed affected FRs with A and possible FRs with a question mark
	for _, impact := range impacts {
		if impact.DP == "dp.report_stream" || impact.DP == "dp.report_manual" {
			continue
		}
		for _, fr := range impact.Affected {
			if got := matricesCell(t, grid, impact.DP, fr).Symbol; got != symbolAffected {
				t.Errorf("%s by %s = %q, want A", impact.DP, fr, got)
			}
		}
		for _, fr := range impact.Possible {
			if got := matricesCell(t, grid, impact.DP, fr).Symbol; got != symbolUnknown {
				t.Errorf("%s by %s = %q, want %q", impact.DP, fr, got, symbolUnknown)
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
	results := map[string]string{}
	for _, row := range rows {
		if row.Scenario.ID == "scenario.change_solver" {
			results[row.FR.ID] = row.Result
		}
	}
	if results["fr.balance_load"] != resultDiffers {
		t.Errorf("balance_load result = %q, want differs", results["fr.balance_load"])
	}
	if results["fr.plan_route"] != resultAgrees {
		t.Errorf("plan_route result = %q, want agrees", results["fr.plan_route"])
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
	for _, row := range rows {
		if row.Scenario.ID == "scenario.probe" && row.FR.ID == "fr.capture_call" {
			if row.Result != resultUnknown {
				t.Errorf("probe result = %q, want unknown", row.Result)
			}
			return
		}
	}
	t.Fatalf("no comparison row for scenario.probe and fr.capture_call")
}

func TestPropagationRendersCompareTableFromFixture(t *testing.T) {
	// Given the fixture page built through the validation path
	page := buildFixture(t, validate.Request{Path: filepath.Join(matricesFixturePath), Profile: "source"})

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
