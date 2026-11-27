package diagram

import (
	"path/filepath"
	"testing"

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
