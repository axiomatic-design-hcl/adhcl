package diagram

import (
	"path/filepath"
	"testing"

	"github.com/axiomatic-design-hcl/adhcl/internal/assessment"
	"github.com/axiomatic-design-hcl/adhcl/internal/validate"
)

const (
	matricesFixturePath = "testdata/systems.ad.hcl"
	matricesCandidate   = "decision.reporting.candidate.stream"
)

// architectureExample is decoupled, so its master scope has a design order.
var architectureExample = filepath.Join("..", "..", "examples", "architecture.ad.hcl")

// effectSymbols are the symbols that the matrices show for each assessed effect.
var effectSymbols = map[assessment.Effect]string{
	assessment.EffectMaterial: symbolMaterial,
	assessment.EffectNone:     symbolNone,
	assessment.EffectUnknown:  symbolUnknown,
}

// matricesBuilder validates the systems fixture and wraps it in a builder.
func matricesBuilder(t *testing.T, candidate string) (validate.Result, *builder) {
	t.Helper()
	return matricesBuilderFor(t, matricesFixturePath, candidate)
}

// matricesBuilderFor validates a model and wraps it in a builder.
func matricesBuilderFor(t *testing.T, path, candidate string) (validate.Result, *builder) {
	t.Helper()
	res := validate.Run(validate.Request{Path: path, Profile: "source", Candidate: candidate})
	if res.Snapshot == nil {
		t.Fatalf("assessment of %s blocked: %+v", path, res.Findings)
	}
	return res, newBuilder(res)
}

// matricesCell finds the cell at the given row and column IDs.
func matricesCell(t *testing.T, grid GridMatrix, row, column string) GridCell {
	t.Helper()
	return matricesColumnCell(t, grid, matricesRow(t, grid, row), column)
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

// matricesHasColumn reports whether the grid has a column with the given ID.
func matricesHasColumn(grid GridMatrix, id string) bool {
	for _, header := range grid.Columns {
		if header.Ref.ID == id {
			return true
		}
	}
	return false
}

// matricesColumnIDs lists the record IDs of the columns of a grid.
func matricesColumnIDs(grid GridMatrix) []string {
	ids := make([]string, 0, len(grid.Columns))
	for _, header := range grid.Columns {
		ids = append(ids, header.Ref.ID)
	}
	return ids
}

// matricesCountSymbol counts the cells whose symbol equals the given symbol.
func matricesCountSymbol(grids []GridMatrix, symbol string) int {
	count := 0
	for _, grid := range grids {
		for _, r := range grid.Rows {
			for _, cell := range r.Cells {
				if cell.Symbol == symbol {
					count++
				}
			}
		}
	}
	return count
}
