package diagram

import "fmt"

// Geometry of the tree drawings, in SVG units.
const (
	treeMargin      = 24
	treeRowGap      = 24
	treeArrowSize   = 8
	treeArrowHalf   = 4
	treeDiamondLen  = 12
	treeDiamondHalf = 5
	treeCompGap     = 8
	treeLineBottom  = 16
)

// treeShape is a forest of boxes. Children[i] lists the boxes directly under box i,
// Roots lists the boxes with no parent, and Heights[i] is the drawn height of box i.
type treeShape struct {
	Roots    []int
	Children [][]int
	Heights  []int
}

// treeBox is the placement of one box: its depth from its root and its top edge.
type treeBox struct {
	Depth  int
	Y      int
	Height int
}

// placedForest is a shape with the placement of each box. Bottom is the lowest edge
// of the drawing, before the margin.
type placedForest struct {
	Shape  treeShape
	Boxes  []treeBox
	Bottom int
}

// placeTree stacks the subtrees of the roots from top to bottom and returns the
// placement of every box plus the bottom edge of the drawing.
func placeTree(shape treeShape) ([]treeBox, int) {
	boxes := make([]treeBox, len(shape.Heights))
	for i := range boxes {
		boxes[i].Height = shape.Heights[i]
	}
	top := treeMargin
	for _, root := range shape.Roots {
		top = placeSubtree(shape, boxes, root, 0, top) + treeRowGap
	}
	return boxes, top - treeRowGap
}

// placeSubtree places box i and its descendants starting at top, and returns the
// bottom edge of the subtree. A parent is centred on its children, but never above
// its first child, so it cannot overlap the box above it.
func placeSubtree(shape treeShape, boxes []treeBox, i, depth, top int) int {
	boxes[i].Depth = depth
	children := shape.Children[i]
	if len(children) == 0 {
		boxes[i].Y = top
		return top + boxes[i].Height
	}
	childTop := top
	bottom := top
	for _, child := range children {
		bottom = placeSubtree(shape, boxes, child, depth+1, childTop)
		childTop = bottom + treeRowGap
	}
	first := boxes[children[0]].Y
	last := boxes[children[len(children)-1]]
	boxes[i].Y = max(top, (first+last.Y+last.Height-boxes[i].Height)/2)
	return max(bottom, boxes[i].Y+boxes[i].Height)
}

// layoutForest places the nodes of a forest given by keys. Each node lists its
// children; a child outside keys is ignored, and a node that no other node lists is a
// root. Every node is placed exactly once, even when the children form a cycle.
func layoutForest[K comparable](keys []K, children map[K][]K, heights []int) placedForest {
	shape := forestShape(keys, children, heights)
	boxes, bottom := placeTree(shape)
	return placedForest{Shape: shape, Boxes: boxes, Bottom: bottom}
}

func forestShape[K comparable](keys []K, children map[K][]K, heights []int) treeShape {
	index := make(map[K]int, len(keys))
	for i, key := range keys {
		index[key] = i
	}
	hasParent := make([]bool, len(keys))
	for _, key := range keys {
		for _, child := range children[key] {
			if j, ok := index[child]; ok {
				hasParent[j] = true
			}
		}
	}
	walk := &forestWalk[K]{
		keys:     keys,
		index:    index,
		children: children,
		visited:  make([]bool, len(keys)),
		shape:    treeShape{Children: make([][]int, len(keys)), Heights: heights},
	}
	for i := range keys {
		if !hasParent[i] {
			walk.root(i)
		}
	}
	for i := range keys {
		if !walk.visited[i] {
			walk.root(i)
		}
	}
	return walk.shape
}

// forestWalk attaches each child to the first parent that reaches it.
type forestWalk[K comparable] struct {
	keys     []K
	index    map[K]int
	children map[K][]K
	visited  []bool
	shape    treeShape
}

func (w *forestWalk[K]) root(i int) {
	w.shape.Roots = append(w.shape.Roots, i)
	w.attach(i)
}

func (w *forestWalk[K]) attach(i int) {
	w.visited[i] = true
	for _, child := range w.children[w.keys[i]] {
		j, ok := w.index[child]
		if !ok || w.visited[j] {
			continue
		}
		w.shape.Children[i] = append(w.shape.Children[i], j)
		w.attach(j)
	}
}

// nestedItems turns a shape into a nested list in drawing order. row makes the entry
// for one box, and the children are added from the shape.
func nestedItems(shape treeShape, row func(i int) TreeItem) []TreeItem {
	items := make([]TreeItem, 0, len(shape.Roots))
	for _, root := range shape.Roots {
		items = append(items, nestedItem(shape, root, row))
	}
	return items
}

func nestedItem(shape treeShape, i int, row func(i int) TreeItem) TreeItem {
	item := row(i)
	for _, child := range shape.Children[i] {
		item.Children = append(item.Children, nestedItem(shape, child, row))
	}
	return item
}

// treeColumns is the number of depth columns that a forest uses.
func treeColumns(forest placedForest) int {
	columns := 0
	for _, box := range forest.Boxes {
		columns = max(columns, box.Depth+1)
	}
	return columns
}

// blockWidth is the width of a block that holds the given number of depth columns.
func blockWidth(columns int) int {
	return treeX(columns-1) + nodeWidth + treeMargin
}

// treeX is the left edge of a box at a depth in a tree that grows to the right.
func treeX(depth int) int {
	return treeMargin + depth*columnStep
}

func uniformHeights(n int) []int {
	heights := make([]int, n)
	for i := range heights {
		heights[i] = nodeHeight
	}
	return heights
}

// partsByBranch splits items into parts for the size guard. Items keep their order,
// and each branch stays whole in one part.
func partsByBranch[T any, B comparable](items []T, branch func(T) B) [][]T {
	if len(items) == 0 {
		return nil
	}
	sizes := make([]int, len(items))
	branches := make([]B, len(items))
	for i, item := range items {
		sizes[i] = 1
		branches[i] = branch(item)
	}
	var parts [][]T
	for _, group := range splitByBranch(sizes, branches) {
		part := make([]T, 0, len(group))
		for _, i := range group {
			part = append(part, items[i])
		}
		parts = append(parts, part)
	}
	return parts
}

// splitByBranch groups item indexes by branch when the total size is over the
// diagram limit. Groups follow the order of first use, and every item is in one group.
func splitByBranch[B comparable](sizes []int, branches []B) [][]int {
	total := 0
	for _, size := range sizes {
		total += size
	}
	if total <= maxDiagramNodes {
		return [][]int{indexes(len(sizes))}
	}
	var order []B
	groups := make(map[B][]int)
	for i, branch := range branches {
		if _, seen := groups[branch]; !seen {
			order = append(order, branch)
		}
		groups[branch] = append(groups[branch], i)
	}
	parts := make([][]int, 0, len(order))
	for _, branch := range order {
		parts = append(parts, groups[branch])
	}
	return parts
}

// elbowPath draws a line from a right edge to a left edge, bending halfway between.
func elbowPath(x1, y1, x2, y2 int) string {
	mid := (x1 + x2) / 2
	return fmt.Sprintf("M%d %d H%d V%d H%d", x1, y1, mid, y2, x2)
}

// curvePath draws a curved line from one point to another, leaving and arriving level.
func curvePath(x1, y1, x2, y2 int) string {
	mid := (x1 + x2) / 2
	return fmt.Sprintf("M%d %d C%d %d %d %d %d %d", x1, y1, mid, y1, mid, y2, x2, y2)
}

// arrowPoints is an arrowhead whose tip is at (x, y). A direction of 1 points right,
// and -1 points left.
func arrowPoints(x, y, direction int) string {
	back := x - direction*treeArrowSize
	return fmt.Sprintf("%d,%d %d,%d %d,%d", x, y, back, y-treeArrowHalf, back, y+treeArrowHalf)
}

// diamondPoints is the filled diamond at the composite end of a composition line. Its
// tip is at (x, y) and it extends to the right.
func diamondPoints(x, y int) string {
	half := treeDiamondLen / 2
	return fmt.Sprintf("%d,%d %d,%d %d,%d %d,%d", x, y, x+half, y-treeDiamondHalf, x+treeDiamondLen, y, x+half, y+treeDiamondHalf)
}

// treeSet is the membership test for a list of IDs.
func treeSet[K comparable](keys []K) map[K]bool {
	set := make(map[K]bool, len(keys))
	for _, key := range keys {
		set[key] = true
	}
	return set
}

// TreeDrawing is a static SVG drawing of boxes and the lines between them.
type TreeDrawing struct {
	Width, Height int
	Boxes         []TreeBox
	Edges         []TreeEdge
	Badges        []TreeBadge
}

// TreeBox is one box of a tree drawing. Label is the origin label shown in the title.
type TreeBox struct {
	ID     string
	Number string
	Label  string
	X, Y   int
	Width  int
	Height int
	Lines  []NodeLine
	Dashed bool
}

// TreeEdge is one line of a tree drawing. Arrow is the points of the head or diamond,
// and it is empty for a plain line. Class is "influence" for a dashed line.
type TreeEdge struct {
	From, To string
	Path     string
	Arrow    string
	Class    string
	Label    string
}

// TreeBadge is a small label placed on a line, such as the coupling of a child set.
type TreeBadge struct {
	X, Y int
	Text string
}

// TreePart is one drawing with its nested list. Both show the same boxes in the same order.
type TreePart struct {
	Anchor  string // unique ID prefixed with the diagram anchor, for the drawing title
	Title   string
	Drawing TreeDrawing
	List    []TreeItem
}

// TreeItem is one entry of a nested list. Note holds a status word such as Inactive, and Box is the text drawn in the box.
type TreeItem struct {
	ID       string
	Ref      Ref
	Number   string
	Text     string
	Box      string
	Note     string
	Label    string
	Details  []TreeDetail
	Children []TreeItem
}

// TreeDetail is one named value of an entry. An entry with no values shows Not in source.
type TreeDetail struct {
	Name   string
	Refs   []Ref
	Values []string
}

// Empty reports whether the detail has no value.
func (d TreeDetail) Empty() bool { return len(d.Refs) == 0 && len(d.Values) == 0 }
