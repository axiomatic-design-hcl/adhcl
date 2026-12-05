package diagram

import (
	"fmt"
	"strings"
	"testing"
)

const (
	splitRootID        = "root"
	splitSharedID      = "shared"
	splitBranches      = 20
	splitBranchSize    = 6
	splitSmallBranches = 2
)

// branchedGraph builds a root with branches. Each branch has a head linked to the root and
// leaves linked to the head. Branch i+1 holds the nodes and links of the i-th branch.
func branchedGraph(branches, size int) ([]graphNode, []graphLink) {
	nodes := []graphNode{{ID: splitRootID}}
	var links []graphLink
	for i := range branches {
		branch := i + 1
		head := fmt.Sprintf("b%d.0", i)
		nodes = append(nodes, graphNode{ID: head, Branch: branch})
		links = append(links, graphLink{From: head, To: splitRootID, Branch: branch})
		for j := 1; j < size; j++ {
			leaf := fmt.Sprintf("b%d.%d", i, j)
			nodes = append(nodes, graphNode{ID: leaf, Branch: branch})
			links = append(links, graphLink{From: leaf, To: head, Branch: branch})
		}
	}
	return nodes, links
}

// withSharedNode adds a node of the root's own branch that every branch head links to,
// as a need does that every FR traces to.
func withSharedNode(nodes []graphNode, links []graphLink, branches int) ([]graphNode, []graphLink) {
	nodes = append(nodes, graphNode{ID: splitSharedID})
	links = append(links, graphLink{From: splitRootID, To: splitSharedID})
	for i := range branches {
		links = append(links, graphLink{From: fmt.Sprintf("b%d.0", i), To: splitSharedID, Branch: i + 1})
	}
	return nodes, links
}

// splitNodeCounts counts how many parts hold each node ID.
func splitNodeCounts(parts []graphPart) map[string]int {
	counts := map[string]int{}
	for _, part := range parts {
		for _, n := range part.Nodes {
			counts[n.ID]++
		}
	}
	return counts
}

// splitLinkCounts counts how many parts hold each link.
func splitLinkCounts(parts []graphPart) map[string]int {
	counts := map[string]int{}
	for _, part := range parts {
		for _, l := range part.Links {
			counts[l.From+"->"+l.To]++
		}
	}
	return counts
}

func partHasNode(part graphPart, id string) bool {
	for _, n := range part.Nodes {
		if n.ID == id {
			return true
		}
	}
	return false
}

func TestLargeGraphSplitsIntoPartsOfAtMostLimitNodes(t *testing.T) {
	// Given a root with more branches than one drawing can hold
	nodes, links := branchedGraph(splitBranches, splitBranchSize)

	// When the graph is split at the drawing limit
	parts := splitGraph(nodes, links, splitRootID, maxDiagramNodes)

	// Then it gives more than one part, each within the limit and each holding the root
	if len(parts) < 2 {
		t.Fatalf("got %d part, want more than one for %d nodes", len(parts), len(nodes))
	}
	for i, part := range parts {
		if len(part.Nodes) > maxDiagramNodes {
			t.Errorf("part %d has %d nodes, want at most %d", i, len(part.Nodes), maxDiagramNodes)
		}
		if !partHasNode(part, splitRootID) {
			t.Errorf("part %d does not hold the root", i)
		}
	}
}

func TestSplitKeepsEveryNodeAndLinkExactlyOnce(t *testing.T) {
	// Given a root with more branches than one drawing can hold
	nodes, links := branchedGraph(splitBranches, splitBranchSize)

	// When the graph is split at the drawing limit
	parts := splitGraph(nodes, links, splitRootID, maxDiagramNodes)

	// Then each branch node is in one part, and the root is only in every part
	for _, n := range nodes {
		want := 1
		if n.ID == splitRootID {
			want = len(parts)
		}
		if got := splitNodeCounts(parts)[n.ID]; got != want {
			t.Errorf("node %s is in %d parts, want %d", n.ID, got, want)
		}
	}
	// And each link is in one part
	for _, l := range links {
		key := l.From + "->" + l.To
		if got := splitLinkCounts(parts)[key]; got != 1 {
			t.Errorf("link %s is in %d parts, want 1", key, got)
		}
	}
}

func TestSplitDoesNotMergeBranchesThroughSharedNode(t *testing.T) {
	// Given a large graph where every branch links to one shared node
	nodes, links := branchedGraph(splitBranches, splitBranchSize)
	nodes, links = withSharedNode(nodes, links, splitBranches)

	// When the graph is split at the drawing limit
	parts := splitGraph(nodes, links, splitRootID, maxDiagramNodes)

	// Then it still splits into parts within the limit
	if len(parts) < 2 {
		t.Fatalf("got %d part, want more than one for %d nodes", len(parts), len(nodes))
	}
	for i, part := range parts {
		if len(part.Nodes) > maxDiagramNodes {
			t.Errorf("part %d has %d nodes, want at most %d", i, len(part.Nodes), maxDiagramNodes)
		}
		// And each part holds both ends of each of its links
		for _, l := range part.Links {
			if !partHasNode(part, l.From) || !partHasNode(part, l.To) {
				t.Errorf("part %d holds link %s->%s without both ends", i, l.From, l.To)
			}
		}
	}
}

func TestSmallGraphStaysInOnePart(t *testing.T) {
	// Given a root with two small branches
	nodes, links := branchedGraph(splitSmallBranches, splitBranchSize)

	// When the graph is split at the drawing limit
	parts := splitGraph(nodes, links, splitRootID, maxDiagramNodes)

	// Then it stays whole in one part with every node and link
	if len(parts) != 1 {
		t.Fatalf("got %d parts, want 1", len(parts))
	}
	if len(parts[0].Nodes) != len(nodes) || len(parts[0].Links) != len(links) {
		t.Errorf("got %d nodes and %d links, want %d and %d", len(parts[0].Nodes), len(parts[0].Links), len(nodes), len(links))
	}
}

func TestGraphEdgeRunsAsCubicFromRightSideOfSourceToLeftSideOfTarget(t *testing.T) {
	// Given a box in the first column linked to a box one column and one row away
	nodes := []graphNode{{ID: "a", Shape: shapeBox}, {ID: "b", Shape: shapeBox, Col: 1, Row: 1}}
	links := []graphLink{{From: "a", To: "b"}}

	// When the graph is laid out
	drawing := layoutGraph("k", "t", nodes, links)

	// Then the edge is one cubic curve from the middle of a's right side to the middle of b's left side
	a, b, edge := drawing.Nodes[0], drawing.Nodes[1], drawing.Edges[0]
	if edge.Start != (Point{a.X + a.Width, a.CY}) || edge.End != (Point{b.X, b.CY}) {
		t.Fatalf("edge runs %+v to %+v, want right side of a to left side of b", edge.Start, edge.End)
	}
	if !strings.HasPrefix(edge.Path, fmt.Sprintf("M %d %d C ", edge.Start.X, edge.Start.Y)) {
		t.Fatalf("path %q is not one cubic curve from the start", edge.Path)
	}
}
