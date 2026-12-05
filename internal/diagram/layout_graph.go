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

// GraphNode is a box or circle on a drawing. Its line positions are absolute. Note is the
// hover text of the node, for example the sources that its record cites.
type GraphNode struct {
	ID     string
	Shape  string
	Label  string
	Note   string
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
// Line DY values are relative to the top of the node. Branch is the top-level branch
// that drew the node, for the size guard; branch 0 holds the root's own nodes.
type graphNode struct {
	ID     string
	Shape  string
	Col    int
	Row    int
	Label  string
	Note   string
	Dashed bool
	Lines  []NodeLine
	Branch int
}

// graphLink is one arrow between two node IDs, the table row it stands for, and the
// top-level branch that drew it.
type graphLink struct {
	From   string
	To     string
	Row    Relation
	Branch int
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
		ID: n.ID, Shape: n.Shape, Label: n.Label, Note: n.Note, Dashed: n.Dashed,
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
// branches, in order, into parts of at most limit nodes; a branch larger than that gets
// a part of its own. Each part holds root, the nodes and links of its branches, and a
// copy of each node that its links reach in another branch, so no arrow loses an end
// and a node that several branches share does not merge them.
func splitGraph(nodes []graphNode, links []graphLink, root string, limit int) []graphPart {
	if len(nodes) <= limit {
		return []graphPart{{Nodes: nodes, Links: links}}
	}
	reach := branchReach(nodes, links, root)
	var parts []graphPart
	for _, group := range packBranches(reach, limit-1) {
		parts = append(parts, partOf(nodes, links, root, reach, group))
	}
	return parts
}

// branchReach gives, for each branch, the set of nodes other than root that it draws:
// its own nodes and the ends of its links.
func branchReach(nodes []graphNode, links []graphLink, root string) []map[string]bool {
	var reach []map[string]bool
	add := func(branch int, id string) {
		for len(reach) <= branch {
			reach = append(reach, map[string]bool{})
		}
		if id != root {
			reach[branch][id] = true
		}
	}
	for _, n := range nodes {
		add(n.Branch, n.ID)
	}
	for _, l := range links {
		add(l.Branch, l.From)
		add(l.Branch, l.To)
	}
	return reach
}

// packBranches groups branch indexes in order so each group reaches at most capacity
// nodes. A branch larger than capacity gets a group of its own.
func packBranches(reach []map[string]bool, capacity int) [][]int {
	var groups [][]int
	var current []int
	size := 0
	for i, branch := range reach {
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

// partOf collects root, the nodes that the chosen branches reach, and the links of the
// chosen branches, each in the given order.
func partOf(nodes []graphNode, links []graphLink, root string, reach []map[string]bool, group []int) graphPart {
	chosen := map[int]bool{}
	drawn := map[string]bool{root: true}
	for _, branch := range group {
		chosen[branch] = true
		for id := range reach[branch] { // set union: the order does not matter
			drawn[id] = true
		}
	}
	var part graphPart
	for _, n := range nodes {
		if drawn[n.ID] {
			part.Nodes = append(part.Nodes, n)
		}
	}
	for _, l := range links {
		if chosen[l.Branch] {
			part.Links = append(part.Links, l)
		}
	}
	return part
}
