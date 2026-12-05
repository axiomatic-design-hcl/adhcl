package diagram

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/axiomatic-design-hcl/adhcl/internal/assessment"
	"github.com/axiomatic-design-hcl/adhcl/internal/model"
	"github.com/axiomatic-design-hcl/adhcl/internal/validate"
)

func TestMatrixShowsDeclaredInfluence(t *testing.T) {
	result := validate.Run(validate.Request{Path: filepath.Join("..", "..", "examples", "architecture.ad.hcl"), Profile: "source"})
	if result.Snapshot == nil {
		t.Fatalf("assessment blocked: %+v", result.Findings)
	}
	for _, matrix := range newBuilder(result).matrices() {
		if matrix.Scope != "master" {
			continue
		}
		if matrix.Classification != "decoupled" {
			t.Fatalf("classification: %s", matrix.Classification)
		}
		if cell := matrixCell(t, matrix, "fr.accept_scan", "dp.batch_counter"); cell.Symbol != "0" || cell.Explanation == "" {
			t.Fatalf("missing justified zero in master matrix: %+v", cell)
		}
		return
	}
	t.Fatal("master matrix missing")
}

func TestMasterMatrixCellsEqualAssessedMasterCells(t *testing.T) {
	// Given the architecture example and its master assessment
	res, b := matricesBuilderFor(t, architectureExample, "")
	master := assessment.MasterScope(res.Scopes)

	// When the matrices are built
	matrix := masterOf(b.matrices())

	// Then every cell of the master matrix shows the effect of the assessed master cell
	if matrix == nil {
		t.Fatal("master matrix missing")
	}
	for _, fr := range master.Matrix.FRs {
		for _, dp := range master.Matrix.DPs {
			got := strings.TrimSuffix(matrixCell(t, *matrix, string(fr), string(dp)).Symbol, " (conflict)")
			if want := effectSymbols[master.Matrix.Cell(fr, dp).Effect]; got != want {
				t.Errorf("%s by %s = %q, want %q", fr, dp, got, want)
			}
		}
	}
}

func TestMasterMatrixShowsUnknownForUnlistedCell(t *testing.T) {
	// Given the systems fixture, where no influence and no cells default covers plan_route and call_form
	_, b := matricesBuilder(t, "")

	// When the matrices are built
	matrix := masterOf(b.matrices())

	// Then the cell shows a question mark, not a zero or an empty cell
	if cell := matrixCell(t, *matrix, "fr.plan_route", "dp.call_form"); cell.Symbol != symbolUnknown || cell.Class != cellUnknown {
		t.Errorf("plan_route by call_form = %q class %q, want unknown", cell.Symbol, cell.Class)
	}
}

func TestMatrixOrdersDecoupledScopeByDesignOrder(t *testing.T) {
	// Given the decoupled dp.intake_form scope with its authored axes reversed, so the authored order differs from the design order
	res, _ := matricesBuilder(t, "")
	i := slices.IndexFunc(res.Scopes, func(s assessment.ScopeResult) bool { return s.Matrix.Scope == "dp.intake_form" })
	scope := &res.Scopes[i]
	scope.Matrix.FRs = reversed(scope.Matrix.FRs)
	scope.Matrix.DPs = reversed(scope.Matrix.DPs)

	// When the matrices are built
	var grid GridMatrix
	for _, matrix := range newBuilder(res).matrices() {
		if matrix.Scope == "dp.intake_form" {
			grid = matrix.Grid[0]
		}
	}

	// Then the columns follow the design order, and each row holds the FR that the DP of the same column controls
	controlled := map[model.ID]model.ID{}
	for fr, dp := range scope.Pairing {
		controlled[dp] = fr
	}
	for position, dp := range scope.Order {
		if got := grid.Columns[position].Ref.ID; got != string(dp) {
			t.Errorf("column %d = %s, want %s", position, got, dp)
		}
		if got := grid.Rows[position].Ref.ID; got != string(controlled[dp]) {
			t.Errorf("row %d = %s, want %s", position, got, controlled[dp])
		}
	}
}

// reversed returns a reversed copy, so that no other slice that shares the array changes.
func reversed(ids []model.ID) []model.ID {
	out := slices.Clone(ids)
	slices.Reverse(out)
	return out
}

// matrixCell returns the cell of one FR and one DP from the grid parts of a matrix.
func matrixCell(t *testing.T, m Matrix, fr, dp string) GridCell {
	t.Helper()
	for _, grid := range m.Grid {
		for _, row := range grid.Rows {
			for i, column := range grid.Columns {
				if row.Ref.ID == fr && column.Ref.ID == dp {
					return row.Cells[i]
				}
			}
		}
	}
	t.Fatalf("%s: no cell for %s and %s", m.Scope, fr, dp)
	return GridCell{}
}
