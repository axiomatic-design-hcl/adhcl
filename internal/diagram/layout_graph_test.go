package diagram

import (
	"fmt"
	"testing"
)

const (
	splitRootID        = "root"
	splitBranches      = 20
	splitBranchSize    = 6
	splitSmallBranches = 2
)

// branchedGraph builds a root with branches. Each branch has a head linked to the root and
// leaves linked to the head.
func branchedGraph(branches, size int) ([]graphNode, []graphLink) {
	nodes := []graphNode{{ID: splitRootID}}
	var links []graphLink
	for i := range branches {
		head := fmt.Sprintf("b%d.0", i)
		nodes = append(nodes, graphNode{ID: head})
		links = append(links, graphLink{From: head, To: splitRootID})
		for j := 1; j < size; j++ {
			leaf := fmt.Sprintf("b%d.%d", i, j)
			nodes = append(nodes, graphNode{ID: leaf})
			links = append(links, graphLink{From: leaf, To: head})
		}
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
