package diagram

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/axiomatic-design-hcl/adhcl/internal/assessment"
	"github.com/axiomatic-design-hcl/adhcl/internal/model"
	"github.com/axiomatic-design-hcl/adhcl/internal/result"
)

// ambiguousPairingModel has two DPs that each control both FRs, so two pairings exist.
const ambiguousPairingModel = `design "amb" {
  boundary = "Two DPs that both control two FRs."
}
stakeholder "user" {
  role = "Person who uses the product."
}
need "work" {
  statement   = "The work gets done."
  stakeholder = stakeholder.user
}
fr "a" {
  need      = [need.work]
  statement = "Do A."
}
fr "b" {
  need      = [need.work]
  statement = "Do B."
}
dp "x" {
  controls       = [fr.a, fr.b]
  responsibility = "Mechanism X."
  decision       = "selected"
}
dp "y" {
  controls       = [fr.a, fr.b]
  responsibility = "Mechanism Y."
  decision       = "selected"
}
`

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

func TestDSMCycleMembersEqualAssessedCycles(t *testing.T) {
	// Given the coupled fixture and its assessed master cycles
	res, b := matricesBuilder(t, "")
	want := assessment.MasterScope(res.Scopes).Cycles

	// When the DSM is built
	view := b.dsm()

	// Then each listed cycle has the members of one assessed cycle
	if len(view.Cycles) != len(want) || len(want) == 0 {
		t.Fatalf("cycles = %d, want %d assessed cycles", len(view.Cycles), len(want))
	}
	for i, cycle := range view.Cycles {
		if got := refIDs(cycle.Members); !slices.Equal(got, want[i]) {
			t.Errorf("cycle %d members = %v, want %v", i, got, want[i])
		}
	}
}

func TestDSMKeepsCycleMembersTogether(t *testing.T) {
	// Given the fixture with report_job authored between the two members of the solver cycle
	res, _ := matricesBuilder(t, "")
	master := assessment.MasterScope(res.Scopes)
	master.Matrix.DPs = []model.ID{"dp.call_form", "dp.address_check", "dp.route_solver", "dp.report_job", "dp.load_balancer"}

	// When the DSM is built
	columns := matricesColumnIDs(newBuilder(res).dsm().Parts[0])

	// Then the cycle members sit next to each other, so the cycle is one block
	solver := slices.Index(columns, "dp.route_solver")
	if solver < 0 || solver+1 >= len(columns) || columns[solver+1] != "dp.load_balancer" {
		t.Errorf("columns = %v, want dp.load_balancer right after dp.route_solver", columns)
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
			if j > i && cell.Symbol == symbolMaterial && !cell.Cycle {
				t.Errorf("mark at row %d column %d is above the diagonal but outside a cycle", i, j)
			}
		}
	}
}

func TestDSMDecoupledDesignHasNoMarkAboveDiagonal(t *testing.T) {
	// Given the decoupled architecture example
	_, b := matricesBuilderFor(t, architectureExample, "")

	// When the DSM is built
	grid := b.dsm().Parts[0]

	// Then no cell above the diagonal is marked
	for i, row := range grid.Rows {
		for j, cell := range row.Cells {
			if j > i && isMarked(cell) {
				t.Errorf("mark %q at row %s column %s is above the diagonal", cell.Symbol, row.Ref.ID, grid.Columns[j].Ref.ID)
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

func TestDSMAmbiguousPairingGivesGapLinkedToFinding(t *testing.T) {
	// Given a model whose FRs pair with its DPs in two ways
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "amb.ad.hcl"), []byte(ambiguousPairingModel), 0o600); err != nil {
		t.Fatal(err)
	}
	_, b := matricesBuilderFor(t, dir, "")

	// When the DSM is built
	view := b.dsm()

	// Then it draws no table and names the finding that explains the gap
	if view.HasData() || len(view.Parts) != 0 {
		t.Errorf("HasData() = %v with %d grids, want no table", view.HasData(), len(view.Parts))
	}
	if !slices.Contains(view.PairingFindings, result.CodeAmbiguousPairing) {
		t.Errorf("pairing findings = %v, want %s", view.PairingFindings, result.CodeAmbiguousPairing)
	}
}

func refIDs(refs []Ref) []model.ID {
	ids := make([]model.ID, 0, len(refs))
	for _, ref := range refs {
		ids = append(ids, model.ID(ref.ID))
	}
	return ids
}
