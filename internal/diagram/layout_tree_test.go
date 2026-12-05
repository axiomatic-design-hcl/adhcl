package diagram

import "testing"

func TestPlaceTreeCentresParentOnItsChildren(t *testing.T) {
	// Given one root with two leaf children of the default box height
	shape := treeShape{
		Roots:    []int{0},
		Children: [][]int{{1, 2}, nil, nil},
		Heights:  []int{nodeHeight, nodeHeight, nodeHeight},
	}
	// When the tree is placed
	boxes, _ := placeTree(shape)
	// Then the root sits halfway between its top and bottom child
	if want := (boxes[1].Y + boxes[2].Y) / 2; boxes[0].Y != want {
		t.Errorf("root Y = %d, want %d", boxes[0].Y, want)
	}
}

func TestPlaceTreeStacksSubtreesWithoutOverlap(t *testing.T) {
	// Given a root taller than its one child, followed by a second root
	tallRoot := 300
	shape := treeShape{
		Roots:    []int{0, 2},
		Children: [][]int{{1}, nil, nil},
		Heights:  []int{tallRoot, nodeHeight, nodeHeight},
	}
	// When the tree is placed
	boxes, _ := placeTree(shape)
	// Then the second root starts below the bottom of the tall first root
	if bottom := boxes[0].Y + boxes[0].Height; boxes[2].Y < bottom {
		t.Errorf("second root at %d overlaps first root ending at %d", boxes[2].Y, bottom)
	}
}

func TestPlaceTreeReturnsDepthOfEachNode(t *testing.T) {
	// Given a root with one child, and that child with one grandchild
	shape := treeShape{
		Roots:    []int{0},
		Children: [][]int{{1}, {2}, nil},
		Heights:  []int{nodeHeight, nodeHeight, nodeHeight},
	}
	// When the tree is placed
	boxes, _ := placeTree(shape)
	// Then each node reports its depth from the root
	for i, want := range []int{0, 1, 2} {
		if boxes[i].Depth != want {
			t.Errorf("node %d depth = %d, want %d", i, boxes[i].Depth, want)
		}
	}
}

func TestLayoutForestPlacesEachNodeOfACycleOnce(t *testing.T) {
	// Given a and b that list each other as children, and c that lists itself
	keys := []string{"a", "b", "c"}
	children := map[string][]string{"a": {"b"}, "b": {"a"}, "c": {"c"}}
	// When the forest is laid out
	forest := layoutForest(keys, children, uniformHeights(len(keys)))
	// Then the walk ends, and each node is a root or the child of exactly one node
	seen := make([]int, len(keys))
	for _, root := range forest.Shape.Roots {
		seen[root]++
	}
	for _, kids := range forest.Shape.Children {
		for _, kid := range kids {
			seen[kid]++
		}
	}
	for i, count := range seen {
		if count != 1 {
			t.Errorf("%s placed %d times, want once", keys[i], count)
		}
	}
}
