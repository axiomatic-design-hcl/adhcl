package diagram

import (
	"fmt"
	"testing"
)

func TestSizeGuardSplitsOnlyTheAxisThatExceedsIt(t *testing.T) {
	// Given a matrix with 3 rows and 45 columns in two branches
	grid := GridMatrix{Caption: "Wide"}
	for c := range maxGridColumns + 5 {
		grid.Columns = append(grid.Columns, GridHeader{Text: fmt.Sprint(c), Branch: fmt.Sprint("fr.b", c%2)})
	}
	for r := range 3 {
		row := GridRow{GridHeader: GridHeader{Text: fmt.Sprint(r), Branch: fmt.Sprint("fr.r", r)}}
		for c := range grid.Columns {
			row.Cells = append(row.Cells, GridCell{Symbol: fmt.Sprint(r, ",", c)})
		}
		grid.Rows = append(grid.Rows, row)
	}
	// When the size guard runs
	parts := guardGrid(grid)
	// Then the columns split by branch, each part keeps every row, and no cell is lost
	if len(parts) != 2 {
		t.Fatalf("got %d parts, want 2", len(parts))
	}
	if parts[0].Title != "Columns under fr.b0" || parts[1].Title != "Columns under fr.b1" {
		t.Errorf("titles: %q, %q", parts[0].Title, parts[1].Title)
	}
	cells := 0
	for _, part := range parts {
		if len(part.Rows) != len(grid.Rows) {
			t.Errorf("%s has %d rows, want %d", part.Title, len(part.Rows), len(grid.Rows))
		}
		for _, row := range part.Rows {
			cells += len(row.Cells)
		}
	}
	if want := len(grid.Rows) * len(grid.Columns); cells != want {
		t.Errorf("parts hold %d cells, want %d", cells, want)
	}
}
