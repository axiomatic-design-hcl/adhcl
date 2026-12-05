package diagram

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/axiomatic-design-hcl/adhcl/internal/validate"
)

const (
	systemsFixture  = "systems.ad.hcl"
	minimalExample  = "../../examples/minimal.ad.hcl"
	streamCandidate = "decision.reporting.candidate.stream"
)

func systemsPage(t *testing.T, candidate string) Page {
	t.Helper()
	return buildFixture(t, validate.Request{Path: filepath.Join("testdata", systemsFixture), Profile: "source", Candidate: candidate})
}

// minimalWithoutReplyTime builds the minimal example without the criterion of report_reading.
func minimalWithoutReplyTime(t *testing.T) Page {
	t.Helper()
	source, err := os.ReadFile(minimalExample)
	if err != nil {
		t.Fatal(err)
	}
	cut := regexp.MustCompile(`(?s)  criterion "reply_time" \{.*?\n  \}\n`)
	if !cut.Match(source) {
		t.Fatal("the example no longer has the reply_time criterion")
	}
	path := filepath.Join(t.TempDir(), "no_criterion.ad.hcl")
	if err := os.WriteFile(path, cut.ReplaceAll(source, nil), 0o600); err != nil {
		t.Fatal(err)
	}
	return buildFixture(t, validate.Request{Path: path, Profile: "source"})
}

// renderView renders one named template of the page with the view, so a test sees only that
// diagram and not the fixed "About" text, which names the same gap labels.
func renderView(t *testing.T, name string, view any) string {
	t.Helper()
	var out bytes.Buffer
	if err := pageTemplate.ExecuteTemplate(&out, name, view); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func idsOf(refs []Ref) []string {
	ids := make([]string, 0, len(refs))
	for _, ref := range refs {
		ids = append(ids, ref.ID)
	}
	return ids
}

func rtmRowByCriterion(t *testing.T, view RTMView, criterion string) RTMRow {
	t.Helper()
	for _, row := range view.Rows {
		if row.Criterion.ID == criterion {
			return row
		}
	}
	t.Fatalf("no RTM row for criterion %s", criterion)
	return RTMRow{}
}

func scenarioIDs(scenarios []RTMScenario) []string {
	ids := make([]string, 0, len(scenarios))
	for _, scenario := range scenarios {
		ids = append(ids, scenario.Scenario.ID)
	}
	return ids
}

func tradeDPIDs(cell TradeCell) []string {
	ids := make([]string, 0, len(cell.DPs))
	for _, dp := range cell.DPs {
		ids = append(ids, dp.DP.ID)
	}
	return ids
}

func TestRTMHasOneRowForEachCriterion(t *testing.T) {
	// Given the systems fixture, whose seven criteria all belong to active FRs
	page := systemsPage(t, "")

	// When the RTM view is read
	view := page.Systems.RTM

	// Then there is one row for each criterion, in the authored order of the FRs
	got := make([]string, 0, len(view.Rows))
	for _, row := range view.Rows {
		got = append(got, row.Criterion.ID)
	}
	want := []string{
		"fr.intake.criterion.usable",
		"fr.route.criterion.eta",
		"fr.report.criterion.daily",
		"fr.capture_call.criterion.capture_time",
		"fr.validate_address.criterion.valid_rate",
		"fr.plan_route.criterion.plan_time",
		"fr.balance_load.criterion.spread",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("criteria rows = %v, want %v", got, want)
	}
}

func TestRTMAddsOneRowForFRWithoutCriterion(t *testing.T) {
	// Given the minimal example with the criterion of report_reading removed
	page := minimalWithoutReplyTime(t)

	// When the RTM view is read
	view := page.Systems.RTM

	// Then the FR without a criterion keeps one row, with no criterion
	if len(view.Rows) != 2 {
		t.Fatalf("rows = %d, want 2", len(view.Rows))
	}
	row := view.Rows[1]
	if row.FR.ID != "fr.report_reading" || row.Criterion.ID != "" {
		t.Fatalf("row = %+v, want fr.report_reading with no criterion", row)
	}
}

func TestRTMRowShowsNeedsStakeholdersAndConstraints(t *testing.T) {
	// Given the systems fixture, where fr.plan_route has no need of its own
	page := systemsPage(t, "")

	// When the row of its criterion is read
	row := rtmRowByCriterion(t, page.Systems.RTM, "fr.plan_route.criterion.plan_time")

	// Then the need is inherited from the parent FR, and the parent DP is shown
	if got := idsOf(row.Needs); !slices.Equal(got, []string{"need.fast_response"}) {
		t.Fatalf("needs = %v", got)
	}
	if got := idsOf(row.Stakeholders); !slices.Equal(got, []string{"stakeholder.dispatcher"}) {
		t.Fatalf("stakeholders = %v", got)
	}
	if row.Parent.ID != "dp.route_engine" {
		t.Fatalf("parent = %q, want dp.route_engine", row.Parent.ID)
	}
	route := rtmRowByCriterion(t, page.Systems.RTM, "fr.route.criterion.eta")
	if got := idsOf(route.Constraints); !slices.Equal(got, []string{"constraint.budget"}) {
		t.Fatalf("constraints = %v", got)
	}
}

func TestRTMCriterionConditionShowsMetricOperatorValueAndUnit(t *testing.T) {
	// Given the systems fixture, where the eta criterion has a metric, an operator, a value, and a unit
	page := systemsPage(t, "")

	// When the rows of the eta and usable criteria are read
	eta := rtmRowByCriterion(t, page.Systems.RTM, "fr.route.criterion.eta")
	usable := rtmRowByCriterion(t, page.Systems.RTM, "fr.intake.criterion.usable")

	// Then the metric condition is written out, and a qualitative criterion shows its statement
	if eta.Condition != "p95 arrival time <= 15 minutes" {
		t.Fatalf("eta condition = %q", eta.Condition)
	}
	if usable.Condition != "A dispatcher can record a call without training." {
		t.Fatalf("usable condition = %q", usable.Condition)
	}
}

func TestRTMRowLinksModulesOfLeafDescendantDPs(t *testing.T) {
	// Given the eta criterion, whose DP route_engine has no module, while its leaf DP route_solver has one
	page := systemsPage(t, "")

	// When the row of the eta criterion is read
	row := rtmRowByCriterion(t, page.Systems.RTM, "fr.route.criterion.eta")

	// Then the module and the PV of the leaf DP route_solver are linked
	if got := idsOf(row.DPs); !slices.Equal(got, []string{"dp.route_engine"}) {
		t.Fatalf("DPs = %v", got)
	}
	if got := idsOf(row.Modules); !slices.Equal(got, []string{"module.routing"}) {
		t.Fatalf("modules = %v", got)
	}
	if got := idsOf(row.PVs); !slices.Equal(got, []string{"pv.solver_lib"}) {
		t.Fatalf("PVs = %v", got)
	}
}

func TestRTMRowHasNoModuleWhenNoModuleRealizesItsDPs(t *testing.T) {
	// Given the spread criterion, whose DP load_balancer is realized by no module or PV
	page := systemsPage(t, "")

	// When the row of the spread criterion is read
	row := rtmRowByCriterion(t, page.Systems.RTM, "fr.balance_load.criterion.spread")

	// Then the row has no module and no PV, so the view can show a gap
	if got := idsOf(row.DPs); !slices.Equal(got, []string{"dp.load_balancer"}) {
		t.Fatalf("DPs = %v", got)
	}
	if len(row.Modules) != 0 || len(row.PVs) != 0 {
		t.Fatalf("modules = %v, PVs = %v, want none", idsOf(row.Modules), idsOf(row.PVs))
	}
}

func TestRTMScenarioWithEvidenceShowsTheEvidence(t *testing.T) {
	// Given the daily criterion, verified by daily_report, which has the batch_trial evidence block
	page := systemsPage(t, "")

	// When the row of the daily criterion is read
	row := rtmRowByCriterion(t, page.Systems.RTM, "fr.report.criterion.daily")

	// Then the scenario shows its evidence and the estimate of the assessment
	if got := scenarioIDs(row.Scenarios); !slices.Equal(got, []string{"scenario.daily_report"}) {
		t.Fatalf("scenarios = %v", got)
	}
	evidence := row.Scenarios[0].Evidence
	if len(evidence) != 1 || evidence[0].Evidence.ID != "evidence.batch_trial" {
		t.Fatalf("evidence = %+v, want evidence.batch_trial", evidence)
	}
	if !strings.HasPrefix(evidence[0].Estimate, "best ") {
		t.Fatalf("estimate = %q, want a best and worst estimate", evidence[0].Estimate)
	}
}

func TestRTMScenarioWithoutEvidenceHasNoRecordedResult(t *testing.T) {
	// Given the plan_time criterion, verified by three scenarios and no evidence block
	page := systemsPage(t, "")

	// When the row of the plan_time criterion is read
	row := rtmRowByCriterion(t, page.Systems.RTM, "fr.plan_route.criterion.plan_time")

	// Then every scenario is listed with no evidence
	want := []string{"scenario.plan_peak", "scenario.solver_timeout", "scenario.change_solver"}
	if got := scenarioIDs(row.Scenarios); !slices.Equal(got, want) {
		t.Fatalf("scenarios = %v, want %v", got, want)
	}
	for _, scenario := range row.Scenarios {
		if len(scenario.Evidence) != 0 {
			t.Fatalf("%s has evidence %+v, want none", scenario.Scenario.ID, scenario.Evidence)
		}
	}
}

func TestRTMRendersNoRecordedResultForScenarioWithoutEvidence(t *testing.T) {
	// Given the systems fixture, where the plan_time scenarios have no evidence
	page := systemsPage(t, "")

	// When the RTM is rendered
	out := renderView(t, "se-d6", page.Systems.RTM)

	// Then the RTM shows the gap for a scenario without a recorded result
	if !strings.Contains(out, "No recorded result") {
		t.Fatal("RTM does not show No recorded result")
	}
}

func TestRTMCriterionWithoutScenarioHasNoScenario(t *testing.T) {
	// Given the usable criterion, which no scenario verifies
	page := systemsPage(t, "")

	// When the row of the usable criterion is read
	row := rtmRowByCriterion(t, page.Systems.RTM, "fr.intake.criterion.usable")

	// Then the row has no scenario, so the view can show a gap
	if len(row.Scenarios) != 0 {
		t.Fatalf("scenarios = %v, want none", scenarioIDs(row.Scenarios))
	}
}

func TestRTMSmokeScenarioWithoutVerifiesIsNotListed(t *testing.T) {
	// Given the smoke scenario, which verifies nothing
	page := systemsPage(t, "")

	// When every row of the RTM is read
	// Then no row lists the smoke scenario
	for _, row := range page.Systems.RTM.Rows {
		if slices.Contains(scenarioIDs(row.Scenarios), "scenario.smoke") {
			t.Fatalf("row %s lists scenario.smoke", row.Criterion.ID)
		}
	}
}

func TestRTMCountsOnlyRowsWithAFullChain(t *testing.T) {
	// Given the systems fixture, where only the daily criterion has a DP, a module, a scenario, and evidence
	page := systemsPage(t, "")

	// When the RTM view is read
	view := page.Systems.RTM

	// Then one row has a full chain, and it is the daily criterion
	if view.Complete != 1 {
		t.Fatalf("complete = %d, want 1", view.Complete)
	}
	if !rtmRowByCriterion(t, view, "fr.report.criterion.daily").Complete {
		t.Fatal("daily row is not complete")
	}
}

func TestRTMCaptionCountsRowsAndFullChains(t *testing.T) {
	// Given the systems fixture, which has seven criterion rows and one full chain
	page := systemsPage(t, "")

	// When the RTM is rendered
	out := renderView(t, "se-d6", page.Systems.RTM)

	// Then the caption of the RTM gives both counts
	if !strings.Contains(out, "<caption>7 criterion rows, 1 with a full chain</caption>") {
		t.Fatal("RTM caption does not give the row and full chain counts")
	}
}

func TestTradeHasOneColumnForEachCandidate(t *testing.T) {
	// Given the systems fixture, which has one decision with two candidates
	page := systemsPage(t, "")

	// When the trade view is read
	studies := page.Systems.Trades.Studies

	// Then there is one study whose columns are the two candidates in authored order
	if len(studies) != 1 || studies[0].Decision.ID != "decision.reporting" {
		t.Fatalf("studies = %+v, want one study for decision.reporting", studies)
	}
	got := make([]string, 0, len(studies[0].Columns))
	for _, column := range studies[0].Columns {
		got = append(got, column.Candidate.ID)
	}
	want := []string{"decision.reporting.candidate.batch", "decision.reporting.candidate.stream"}
	if !slices.Equal(got, want) {
		t.Fatalf("columns = %v, want %v", got, want)
	}
}

func TestTradeMarksOnlyTheSelectedCandidate(t *testing.T) {
	// Given the systems fixture, where decision.reporting selects the batch candidate
	page := systemsPage(t, "")

	// When the columns are read
	columns := page.Systems.Trades.Studies[0].Columns

	// Then the batch column is selected and the stream column is not
	if !columns[0].Selected || columns[1].Selected {
		t.Fatalf("selected = %v, %v, want batch only", columns[0].Selected, columns[1].Selected)
	}
}

func TestTradeRowsAreTheAddressedFRsWithTheirCriteria(t *testing.T) {
	// Given the systems fixture, where decision.reporting addresses fr.report
	page := systemsPage(t, "")

	// When the rows of the study are read
	rows := page.Systems.Trades.Studies[0].Rows

	// Then there is one row for fr.report, with its criterion
	if len(rows) != 1 || rows[0].FR.ID != "fr.report" {
		t.Fatalf("rows = %+v, want one row for fr.report", rows)
	}
	if got := idsOf(rows[0].Criteria); !slices.Equal(got, []string{"fr.report.criterion.daily"}) {
		t.Fatalf("criteria = %v", got)
	}
}

func TestTradeCellsListOnlyTheCandidatesDPsThatControlTheFR(t *testing.T) {
	// Given the systems fixture, where report_manual controls fr.report but no candidate names it
	page := systemsPage(t, "")

	// When the cells of the fr.report row are read
	cells := page.Systems.Trades.Studies[0].Rows[0].Cells

	// Then each cell lists only the DP of its own candidate
	if got := tradeDPIDs(cells[0]); !slices.Equal(got, []string{"dp.report_job"}) {
		t.Fatalf("batch cell = %v", got)
	}
	if got := tradeDPIDs(cells[1]); !slices.Equal(got, []string{"dp.report_stream"}) {
		t.Fatalf("stream cell = %v", got)
	}
}

func TestTradeMarksInactiveDPsOfTheDefaultSnapshot(t *testing.T) {
	// Given the default snapshot, where report_stream is proposed and so inactive
	page := systemsPage(t, "")

	// When the cells of the fr.report row are read
	cells := page.Systems.Trades.Studies[0].Rows[0].Cells

	// Then the batch DP is active and the stream DP is inactive
	if cells[0].DPs[0].Inactive {
		t.Fatal("report_job is marked inactive")
	}
	if !cells[1].DPs[0].Inactive {
		t.Fatal("report_stream is not marked inactive")
	}
}

func TestTradeActivatesTheStreamCandidateWhenItIsRequested(t *testing.T) {
	// Given the snapshot that requests the stream candidate
	page := systemsPage(t, streamCandidate)

	// When the cells of the fr.report row are read
	study := page.Systems.Trades.Studies[0]
	cells := study.Rows[0].Cells

	// Then the stream DP is active, the batch DP is inactive, and the selection stays on batch
	if cells[1].DPs[0].Inactive {
		t.Fatal("report_stream is inactive in the stream snapshot")
	}
	if !cells[0].DPs[0].Inactive {
		t.Fatal("report_job is active in the stream snapshot")
	}
	if !study.Columns[0].Selected {
		t.Fatal("selection moved away from batch")
	}
}

func TestTradeCandidateWithoutEvidenceHasNoEstimate(t *testing.T) {
	// Given the stream candidate, which has no evidence block
	page := systemsPage(t, "")

	// When its column is read
	column := page.Systems.Trades.Studies[0].Columns[1]

	// Then it has no evidence and no estimate
	if len(column.Evidence) != 0 || column.Estimate != "" {
		t.Fatalf("evidence = %v, estimate = %q, want none", idsOf(column.Evidence), column.Estimate)
	}
}

func TestTradeCandidateWithEvidenceShowsItsEvidenceAndEstimate(t *testing.T) {
	// Given the batch candidate, which has the batch_trial evidence block
	page := systemsPage(t, "")

	// When its column is read
	column := page.Systems.Trades.Studies[0].Columns[0]

	// Then the column lists the evidence, a feasibility, and an estimate
	if got := idsOf(column.Evidence); !slices.Equal(got, []string{"evidence.batch_trial"}) {
		t.Fatalf("evidence = %v", got)
	}
	if column.Feasibility == "" {
		t.Fatal("feasibility is empty")
	}
	if column.Estimate == "" {
		t.Fatal("estimate is empty")
	}
}

func TestTradeColumnsShowTheInformationBasisOfEachCandidate(t *testing.T) {
	// Given the systems fixture, where batch has measured information and stream has unknown information
	page := systemsPage(t, "")

	// When the columns are read
	columns := page.Systems.Trades.Studies[0].Columns

	// Then each column carries the basis of its candidate's information block
	if columns[0].Basis != "measured" || columns[1].Basis != "unknown" {
		t.Fatalf("bases = %q, %q, want measured, unknown", columns[0].Basis, columns[1].Basis)
	}
}

func TestTradeRendersInsufficientEvidenceForStreamCandidate(t *testing.T) {
	// Given the systems fixture, whose stream candidate has no estimate
	page := systemsPage(t, "")

	// When the trade study is rendered
	out := renderView(t, "se-d12", page.Systems.Trades)

	// Then the study says that a candidate has insufficient evidence
	if !strings.Contains(out, "Insufficient evidence") {
		t.Fatal("trade study does not show Insufficient evidence")
	}
}

func TestTradeShowsOneGapCardWithoutDecision(t *testing.T) {
	// Given the minimal example, which has requirements but no decision
	page := buildFixture(t, validate.Request{Path: minimalExample, Profile: "source"})

	// When the trade study is rendered
	out := renderView(t, "se-d12", page.Systems.Trades)

	// Then it shows one gap card and no table
	if page.Systems.Trades.HasData() {
		t.Fatal("trade study has data without a decision")
	}
	if strings.Count(out, "gapcard") != 1 || strings.Contains(out, "<table") {
		t.Fatalf("trade study without a decision = %q, want one gap card", out)
	}
}
