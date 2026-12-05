package diagram

import (
	"fmt"
	"slices"
	"strings"
)

// Size guard limits. A larger diagram is split by top-level branch. No part drops a
// row, a column, or a node.
const (
	maxGridRows     = 40
	maxGridColumns  = 40
	maxDiagramNodes = 120
)

// Cell classes of a GridMatrix. They reuse the matrix styles of the architecture tab.
const (
	cellMark     = "x"
	cellCross    = "x off"
	cellZero     = "zero"
	cellUnknown  = "unk"
	cellDiagonal = "diag"
)

// GridMatrix is a general matrix: row headers, column headers, and cells. Every value
// is final text; the grid template only formats it.
type GridMatrix struct {
	Title   string // names the part when the size guard splits the matrix
	Caption string
	Corner  string // text of the top-left header cell, for example "FR \ DP"
	Columns []GridHeader
	Rows    []GridRow
}

// GridHeader is a row or column header. It names a record, or holds plain text.
type GridHeader struct {
	Ref    Ref
	Text   string // header text when the header is not a record
	Note   string // second line, for example the kind of a scenario
	Gap    string // text of a gap tag, for example "Not declared"
	Branch string // top-level branch, for the size guard
}

// GridRow is one row header and its cells, one for each column.
type GridRow struct {
	GridHeader
	Cells []GridCell
}

// GridCell is one cell. It shows Refs when it has them, else Symbol, else a gap tag.
type GridCell struct {
	Symbol, Class                string
	Label, Explanation, Location string
	Gap                          string
	Refs                         []Ref
	Cycle                        bool // the cell is inside a cycle block
}

// Title is the hover text of the cell: its explanation, label kind, and location.
func (c GridCell) Title() string {
	var source []string
	if c.Label != "" {
		source = append(source, c.Label)
	}
	if c.Location != "" {
		source = append(source, c.Location)
	}
	switch {
	case c.Explanation != "" && len(source) > 0:
		return fmt.Sprintf("%s (%s)", c.Explanation, strings.Join(source, ", "))
	case c.Explanation != "":
		return c.Explanation
	}
	return strings.Join(source, ", ")
}

// guardGrid returns the matrix as one part, or splits it by branch when it is larger
// than the size guard. Only an axis that exceeds the guard is split.
func guardGrid(grid GridMatrix) []GridMatrix {
	if len(grid.Rows) <= maxGridRows && len(grid.Columns) <= maxGridColumns {
		return []GridMatrix{grid}
	}
	rowHeaders := make([]GridHeader, len(grid.Rows))
	for i, row := range grid.Rows {
		rowHeaders[i] = row.GridHeader
	}
	rows := splitAxis(rowHeaders, maxGridRows, "rows")
	columns := splitAxis(grid.Columns, maxGridColumns, "columns")
	var parts []GridMatrix
	for _, rowPart := range rows {
		for _, columnPart := range columns {
			part := gridPart(grid, rowPart.positions, columnPart.positions)
			part.Title = joinTitles(rowPart.title, columnPart.title)
			parts = append(parts, part)
		}
	}
	return parts
}

// axisPart is one group of header positions on one axis of a split matrix.
type axisPart struct {
	positions []int
	title     string // empty when the axis is not split
}

// splitAxis groups the headers by branch when there are more than limit of them, and
// keeps them as one group otherwise.
func splitAxis(headers []GridHeader, limit int, noun string) []axisPart {
	if len(headers) <= limit {
		return []axisPart{{positions: indexes(len(headers))}}
	}
	groups := groupByBranch(headers)
	parts := make([]axisPart, len(groups))
	for i, positions := range groups {
		parts[i] = axisPart{positions: positions, title: noun + " under " + branchName(headers[positions[0]].Branch)}
	}
	return parts
}

// gridPart copies the given rows and columns of the matrix.
func gridPart(grid GridMatrix, rows, columns []int) GridMatrix {
	part := GridMatrix{Caption: grid.Caption, Corner: grid.Corner}
	for _, c := range columns {
		part.Columns = append(part.Columns, grid.Columns[c])
	}
	for _, r := range rows {
		row := GridRow{GridHeader: grid.Rows[r].GridHeader}
		for _, c := range columns {
			row.Cells = append(row.Cells, grid.Rows[r].Cells[c])
		}
		part.Rows = append(part.Rows, row)
	}
	return part
}

// joinTitles joins the non-empty axis titles into one sentence-case part title.
func joinTitles(titles ...string) string {
	title := strings.Join(slices.DeleteFunc(titles, func(s string) bool { return s == "" }), ", ")
	return strings.ToUpper(title[:1]) + title[1:]
}

// groupByBranch returns the header positions of each branch, in order of first use.
func groupByBranch(headers []GridHeader) [][]int {
	var branches []string
	groups := map[string][]int{}
	for i, header := range headers {
		if !slices.Contains(branches, header.Branch) {
			branches = append(branches, header.Branch)
		}
		groups[header.Branch] = append(groups[header.Branch], i)
	}
	out := make([][]int, 0, len(branches))
	for _, branch := range branches {
		out = append(out, groups[branch])
	}
	return out
}

func indexes(n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = i
	}
	return out
}

func branchName(branch string) string {
	if branch == "" {
		return "no top-level branch"
	}
	return branch
}
