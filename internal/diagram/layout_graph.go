package diagram

import "fmt"

// Geometry of a drawn graph, in SVG units.
const (
	graphMargin    = 24
	graphColumnGap = 120
	graphRowGap    = 40
	circleDiameter = 72
	circleRadius   = circleDiameter / 2
	circleLineDY   = circleDiameter + 12
	edgeBend       = 40
	nodeLineStep   = 14
	shapeBox       = "box"
	shapeCircle    = "circle"
)

// GraphDrawing is one static SVG drawing; every coordinate is an integer in SVG units.
type GraphDrawing struct {
	Key    string
	Title  string
	Width  int
	Height int
	Nodes  []GraphNode
	Edges  []GraphEdge
}

// GraphNode is a box or circle on a drawing. Its line positions are absolute.
type GraphNode struct {
	ID     string
	Shape  string
	Text   string
	Label  string
	Dashed bool
	X, Y   int
	Width  int
	Height int
	CX, CY int
	R      int
	Lines  []NodeLine
}

// GraphEdge is one arrow between two nodes, drawn as a cubic curve.
type GraphEdge struct {
	From, To       string
	Relation       string
	Label          string
	Path           string
	Start, End     Point
	LabelX, LabelY int
}

// Point is a position in SVG units.
type Point struct {
	X, Y int
}

// graphNode is a node before placement: its grid cell and what it says.
// Line DY values are relative to the top of the node.
type graphNode struct {
	ID     string
	Shape  string
	Col    int
	Row    int
	Text   string
	Label  string
	Dashed bool
	Lines  []NodeLine
}

// graphLink is one arrow between two node IDs and the table row it stands for.
type graphLink struct {
	From string
	To   string
	Row  Relation
}

// graphPart is one drawing's worth of a larger graph.
type graphPart struct {
	Nodes []graphNode
	Links []graphLink
}

// layoutGraph places nodes on their grid cells and routes each link between them.
func layoutGraph(key, title string, nodes []graphNode, links []graphLink) GraphDrawing {
	cols, rows := gridSize(nodes)
	drawing := GraphDrawing{
		Key:    key,
		Title:  title,
		Width:  2*graphMargin + cols*nodeWidth + (cols-1)*graphColumnGap,
		Height: 2*graphMargin + rows*nodeHeight + (rows-1)*graphRowGap,
	}
	placed := make(map[string]GraphNode, len(nodes))
	for _, n := range nodes {
		node := placeNode(n)
		drawing.Nodes = append(drawing.Nodes, node)
		placed[n.ID] = node
	}
	for _, l := range links {
		drawing.Edges = append(drawing.Edges, routeEdge(l, placed[l.From], placed[l.To]))
	}
	return drawing
}

// gridSize returns the number of columns and rows the nodes occupy, at least one each.
func gridSize(nodes []graphNode) (cols, rows int) {
	cols, rows = 1, 1
	for _, n := range nodes {
		cols = max(cols, n.Col+1)
		rows = max(rows, n.Row+1)
	}
	return cols, rows
}

// placeNode turns a grid cell into a box or a centred circle in SVG units.
func placeNode(n graphNode) GraphNode {
	x := graphMargin + n.Col*(nodeWidth+graphColumnGap)
	y := graphMargin + n.Row*(nodeHeight+graphRowGap)
	node := GraphNode{
		ID: n.ID, Shape: n.Shape, Text: n.Text, Label: n.Label, Dashed: n.Dashed,
		X: x, Y: y, Width: nodeWidth, Height: nodeHeight,
		CX: x + nodeWidth/2, CY: y + nodeHeight/2,
	}
	if n.Shape == shapeCircle {
		node.X, node.Y = node.CX-circleRadius, node.CY-circleRadius
		node.Width, node.Height, node.R = circleDiameter, circleDiameter, circleRadius
	}
	node.Lines = absoluteLines(n.Lines, node.Y)
	return node
}

// absoluteLines converts line offsets from the node top into SVG y positions.
func absoluteLines(lines []NodeLine, top int) []NodeLine {
	out := make([]NodeLine, len(lines))
	for i, line := range lines {
		line.DY += top
		out[i] = line
	}
	return out
}

// routeEdge draws a link between the two sides that face each other.
func routeEdge(l graphLink, from, to GraphNode) GraphEdge {
	start, end, horizontal := facingSides(from, to)
	c1, c2 := controlPoints(start, end, horizontal)
	return GraphEdge{
		From: l.From, To: l.To, Relation: l.Row.Relation, Label: l.Row.Label,
		Path:  fmt.Sprintf("M %d %d C %d %d, %d %d, %d %d", start.X, start.Y, c1.X, c1.Y, c2.X, c2.Y, end.X, end.Y),
		Start: start, End: end,
		LabelX: (start.X + 3*c1.X + 3*c2.X + end.X) / 8,
		LabelY: (start.Y + 3*c1.Y + 3*c2.Y + end.Y) / 8,
	}
}

// facingSides picks left and right sides when the boxes sit in different columns,
// otherwise top and bottom sides.
func facingSides(from, to GraphNode) (start, end Point, horizontal bool) {
	if from.CX != to.CX {
		if to.CX > from.CX {
			return sideRight(from), sideLeft(to), true
		}
		return sideLeft(from), sideRight(to), true
	}
	if to.CY > from.CY {
		return sideBottom(from), sideTop(to), false
	}
	return sideTop(from), sideBottom(to), false
}

func sideLeft(n GraphNode) Point   { return Point{n.X, n.CY} }
func sideRight(n GraphNode) Point  { return Point{n.X + n.Width, n.CY} }
func sideTop(n GraphNode) Point    { return Point{n.CX, n.Y} }
func sideBottom(n GraphNode) Point { return Point{n.CX, n.Y + n.Height} }

// controlPoints bends the curve away from its ends so it leaves and enters square to the sides.
func controlPoints(start, end Point, horizontal bool) (Point, Point) {
	if horizontal {
		bend := direction(end.X-start.X) * edgeBend
		return Point{start.X + bend, start.Y}, Point{end.X - bend, end.Y}
	}
	bend := direction(end.Y-start.Y) * edgeBend
	return Point{start.X, start.Y + bend}, Point{end.X, end.Y - bend}
}

func direction(delta int) int {
	if delta < 0 {
		return -1
	}
	return 1
}

// nodeLines lays out a box: its kind, the full ID, two lines of text, and its label.
func nodeLines(kind, id, text, label string) []NodeLine {
	lines := []NodeLine{{Text: kind}}
	if id != "" {
		for _, part := range wrapID(id) {
			lines = append(lines, NodeLine{Text: part, ID: true})
		}
	}
	first, second := wrap(text)
	for _, part := range []string{first, second} {
		if part != "" {
			lines = append(lines, NodeLine{Text: part})
		}
	}
	lines = append(lines, NodeLine{Text: label})
	for i := range lines {
		lines[i].DY = nodeLineStep * (i + 1)
	}
	return lines
}

// stackRows gives each column's nodes consecutive rows in their given order.
func stackRows(nodes []graphNode) {
	next := map[int]int{}
	for i := range nodes {
		col := nodes[i].Col
		nodes[i].Row = next[col]
		next[col]++
	}
}

// splitGraph returns the graph whole when it fits in limit nodes. Otherwise it packs the
// branches that hang off root into parts of at most limit nodes, with root in each part.
func splitGraph(nodes []graphNode, links []graphLink, root string, limit int) []graphPart {
	if len(nodes) <= limit {
		stackRows(nodes)
		return []graphPart{{Nodes: nodes, Links: links}}
	}
	branches := branchesOf(nodes, links, root)
	var parts []graphPart
	for i, group := range packBranches(branches, limit-1) {
		part := partOf(nodes, links, root, branches, group, i == 0)
		stackRows(part.Nodes)
		parts = append(parts, part)
	}
	return parts
}

// branchesOf groups every node except root into connected branches, in order of appearance.
func branchesOf(nodes []graphNode, links []graphLink, root string) [][]string {
	adjacent := map[string][]string{}
	for _, l := range links {
		if l.From != root && l.To != root {
			adjacent[l.From] = append(adjacent[l.From], l.To)
			adjacent[l.To] = append(adjacent[l.To], l.From)
		}
	}
	seen := map[string]bool{root: true}
	var branches [][]string
	for _, n := range nodes {
		if !seen[n.ID] {
			branches = append(branches, collectBranch(n.ID, adjacent, seen))
		}
	}
	return branches
}

// collectBranch walks outward from start breadth first and marks every node it reaches.
func collectBranch(start string, adjacent map[string][]string, seen map[string]bool) []string {
	seen[start] = true
	branch := []string{start}
	for i := 0; i < len(branch); i++ {
		for _, next := range adjacent[branch[i]] {
			if !seen[next] {
				seen[next] = true
				branch = append(branch, next)
			}
		}
	}
	return branch
}

// packBranches groups branch indexes in order so each group holds at most capacity nodes.
// A branch larger than capacity gets a group of its own.
func packBranches(branches [][]string, capacity int) [][]int {
	var groups [][]int
	var current []int
	size := 0
	for i, branch := range branches {
		if len(current) > 0 && size+len(branch) > capacity {
			groups = append(groups, current)
			current, size = nil, 0
		}
		current = append(current, i)
		size += len(branch)
	}
	if len(current) > 0 {
		groups = append(groups, current)
	}
	return groups
}

// partOf collects the root, the nodes of the chosen branches, and the links they own.
// Links that touch only root belong to the first group.
func partOf(nodes []graphNode, links []graphLink, root string, branches [][]string, group []int, first bool) graphPart {
	owner := map[string]int{}
	for i, branch := range branches {
		for _, id := range branch {
			owner[id] = i
		}
	}
	chosen := map[int]bool{}
	for _, i := range group {
		chosen[i] = true
	}
	var part graphPart
	for _, n := range nodes {
		if n.ID == root || chosen[owner[n.ID]] {
			part.Nodes = append(part.Nodes, n)
		}
	}
	for _, l := range links {
		owned := linkOwner(l, root, owner)
		if (owned == -1 && first) || chosen[owned] {
			part.Links = append(part.Links, l)
		}
	}
	return part
}

// linkOwner returns the branch a link belongs to, or -1 when it joins root to root.
func linkOwner(l graphLink, root string, owner map[string]int) int {
	if l.From != root {
		return owner[l.From]
	}
	if l.To != root {
		return owner[l.To]
	}
	return -1
}
