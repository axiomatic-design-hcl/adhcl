package diagram

import (
	"strconv"
	"testing"
)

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

// mdmSummaryCell returns the summary cell of two domains.
func mdmSummaryCell(t *testing.T, view MDMView, row, column string) GridCell {
	t.Helper()
	summary := view.Summary[0]
	for _, r := range summary.Rows {
		for i, header := range summary.Columns {
			if r.Text == row && header.Text == column {
				return r.Cells[i]
			}
		}
	}
	t.Fatalf("no summary cell %s by %s", row, column)
	return GridCell{}
}

// blockGrid returns the first grid of a block that renders one.
func blockGrid(t *testing.T, block MDMBlock) GridMatrix {
	t.Helper()
	if len(block.Parts) == 0 {
		t.Fatalf("block %s by %s renders no grid", block.Row, block.Column)
	}
	return block.Parts[0]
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
					if cell.Class == cellMark || cell.Class == cellCross {
						marks++
					}
				}
			}
		}
		summary := mdmSummaryCell(t, view, block.Row, block.Column)
		if block.Empty {
			if marks != 0 || summary.Gap == "" {
				t.Errorf("empty block %s by %s has %d marks and summary gap %q", block.Row, block.Column, marks, summary.Gap)
			}
			continue
		}
		if summary.Symbol != strconv.Itoa(marks) {
			t.Errorf("block %s by %s summary = %q, detail has %d marks", block.Row, block.Column, summary.Symbol, marks)
		}
	}
}

func TestMDMFRByDPBlockMatchesMasterMatrix(t *testing.T) {
	// Given the fixture and its master matrix, D1
	_, b := matricesBuilder(t, "")
	master := masterOf(b.matrices())

	// When the MDM is built
	grid := blockGrid(t, mdmBlockFor(t, b.mdm(), "FR", "DP"))

	// Then each FR by DP cell equals the master matrix cell
	for _, row := range grid.Rows {
		for i, column := range grid.Columns {
			want := matrixCell(t, *master, row.Ref.ID, column.Ref.ID).Symbol
			if got := row.Cells[i].Symbol; got != want {
				t.Errorf("%s by %s = %q, want %q", row.Ref.ID, column.Ref.ID, got, want)
			}
		}
	}
}

func TestMDMEmptyBlockShowsGapWhenFieldIsAbsent(t *testing.T) {
	// Given the fixture with no process variables declared
	_, b := matricesBuilder(t, "")
	b.core.PVs = nil

	// When the MDM is built
	block := mdmBlockFor(t, b.mdm(), "DP", "PV")

	// Then the DP by PV block is empty and names its field
	if !block.Empty || len(block.Parts) != 0 {
		t.Errorf("DP by PV block Empty = %v with %d grids, want an empty block", block.Empty, len(block.Parts))
	}
	if block.Field != "pv.realizes" {
		t.Errorf("DP by PV block field = %q, want pv.realizes", block.Field)
	}
}

func TestMDMModuleWithoutDependenciesShowsUnknown(t *testing.T) {
	// Given the fixture, where intake omits its dependencies field and reports declares an empty list
	_, b := matricesBuilder(t, "")

	// When the MDM is built
	grid := blockGrid(t, mdmBlockFor(t, b.mdm(), "Module", "Module"))

	// Then intake shows an unknown link to reports, and reports shows no link to intake
	if cell := matricesCell(t, grid, "module.intake", "module.reports"); cell.Symbol != symbolUnknown || cell.Class != cellUnknown {
		t.Errorf("intake to reports = %q class %q, want unknown", cell.Symbol, cell.Class)
	}
	if cell := matricesCell(t, grid, "module.reports", "module.intake"); cell.Symbol != "" {
		t.Errorf("reports to intake = %q, want no link", cell.Symbol)
	}
}
