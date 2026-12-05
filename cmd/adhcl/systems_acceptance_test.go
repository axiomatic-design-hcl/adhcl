package main

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
)

var (
	indexCard   = regexp.MustCompile(`<a class="view" href="#(se-d\d+)">`)
	elementID   = regexp.MustCompile(` id="([^"]+)"`)
	gridCaption = regexp.MustCompile(`<caption>Matrix for master</caption>`)
	diagramID   = regexp.MustCompile(` id="se-d\d+"`)
)

const systemsFixture = "internal/diagram/testdata/systems.ad.hcl"

func acceptanceSystemsDiagrams(t *testing.T, binary string) {
	architecture := diagramPage(t, binary, repoPath(t, "examples", "architecture.ad.hcl"))
	t.Run("S1 index cards link in order", func(t *testing.T) { requireSystemsIndex(t, architecture) })
	t.Run("S2 every diagram explains itself", func(t *testing.T) { requireAboutBlocks(t, architecture) })
	t.Run("S3 no matrix is drawn twice", func(t *testing.T) {
		page := diagramPage(t, binary, repoPath(t, strings.Split(systemsFixture, "/")...))
		if n := len(gridCaption.FindAllString(page, -1)); n != 1 {
			t.Fatalf("master matrix drawn %d times", n)
		}
	})
	t.Run("S4 diagrams follow the selected candidate", func(t *testing.T) { requireSelectedCandidate(t, binary) })
	t.Run("S5 empty diagrams keep a gap card", func(t *testing.T) {
		requireGapCards(t, diagramPage(t, binary, repoPath(t, "examples", "minimal.ad.hcl")))
	})
	t.Run("S6 model text is escaped in drawings", func(t *testing.T) { requireEscapedDrawings(t, binary) })
	t.Run("S7 output is deterministic", func(t *testing.T) {
		if diagramPage(t, binary, repoPath(t, "examples", "architecture.ad.hcl")) != architecture {
			t.Fatal("two runs gave different bytes")
		}
	})
	t.Run("S8 size guard keeps every row", func(t *testing.T) { requireSizeGuard(t, binary) })
}

func diagramPage(t *testing.T, binary string, args ...string) string {
	t.Helper()
	got := runCLI(t, binary, "", append([]string{"diagram"}, args...)...)
	requireExit(t, got, 0)
	return got.stdout
}

// section returns the page text from the element with the ID up to the next element
// with an ID of the same kind, for example from se-d2 to se-d3.
func section(t *testing.T, page, id string) string {
	t.Helper()
	start := strings.Index(page, ` id="`+id+`"`)
	if start < 0 {
		t.Fatalf("no element %s", id)
	}
	rest := page[start+1:]
	if end := diagramID.FindStringIndex(rest); end != nil {
		return rest[:end[0]]
	}
	return rest
}

// masterMatrix returns the master matrix block of the architecture tab, which is D1.
func masterMatrix(t *testing.T, page string) string {
	t.Helper()
	start, end := strings.Index(page, `id="matrix.master"`), strings.Index(page, `id="a-decisions"`)
	if start < 0 || end < start {
		t.Fatal("no master matrix")
	}
	return page[start:end]
}

func requireSystemsIndex(t *testing.T, page string) {
	// Given the page of the architecture example
	if !strings.Contains(page, `<section class="panel" id="systems">`) {
		t.Fatal("no systems tab")
	}
	// When the index cards are read in order
	cards := indexCard.FindAllStringSubmatch(page, -1)
	ids := map[string]bool{}
	for _, match := range elementID.FindAllStringSubmatch(page, -1) {
		ids[match[1]] = true
	}
	// Then there are fourteen, D1 to D14, and each target exists
	if len(cards) != 14 {
		t.Fatalf("index has %d cards", len(cards))
	}
	for i, card := range cards {
		if want := fmt.Sprintf("se-d%d", i+1); card[1] != want || !ids[want] {
			t.Errorf("card %d links to %s (target exists: %v)", i+1, card[1], ids[card[1]])
		}
	}
}

func requireAboutBlocks(t *testing.T, page string) {
	for i := 1; i <= 14; i++ {
		// Given the element of one diagram, on any tab
		text := section(t, page, fmt.Sprintf("se-d%d", i))
		// When its About block is read
		_, about, found := strings.Cut(text, `<details class="about"`)
		about, _, _ = strings.Cut(about, "</details>")
		// Then it has the three headings
		for _, heading := range []string{"<h4>What it is</h4>", "<h4>How to use it</h4>", "<h4>Who reads it</h4>"} {
			if !found || !strings.Contains(about, heading) {
				t.Errorf("D%d: missing %s", i, heading)
			}
		}
	}
}

func requireSelectedCandidate(t *testing.T, binary string) {
	// Given the fixture with its second candidate selected
	page := diagramPage(t, binary, "--candidate", "decision.reporting.candidate.stream", repoPath(t, strings.Split(systemsFixture, "/")...))
	// When D1, D2, D11, and D12 are read
	// Then the stream DP replaces the batch DP in each of them
	diagrams := map[string]string{"D1": masterMatrix(t, page), "D2": section(t, page, "se-d2"), "D11": section(t, page, "se-d11")}
	for _, name := range []string{"D1", "D2", "D11"} {
		if text := diagrams[name]; !strings.Contains(text, "dp.report_stream") || strings.Contains(text, `href="#dp.report_job"`) {
			t.Errorf("%s does not follow the selected candidate", name)
		}
	}
	trade := section(t, page, "se-d12")
	if !strings.Contains(trade, "dp.report_stream") {
		t.Error("D12 misses the selected DP")
	}
}

func requireGapCards(t *testing.T, page string) {
	// Given the minimal example, which has little data
	empty := strings.Count(page, "No data in this model.")
	// When the diagrams render
	// Then every diagram section exists, and each empty one shows a gap card
	for i := 1; i <= 14; i++ {
		section(t, page, fmt.Sprintf("se-d%d", i))
	}
	if cards := strings.Count(page, `class="card gapcard"`); cards < empty {
		t.Fatalf("%d empty diagrams but %d gap cards", empty, cards)
	}
}

func requireEscapedDrawings(t *testing.T, binary string) {
	// Given the fixture with markup in a statement, a criterion, and a module input
	const hostile = `<script>alert("x")</script>`
	model := readFile(t, repoPath(t, strings.Split(systemsFixture, "/")...))
	model = strings.Replace(model, `statement = "Capture the call details."`, `statement = "`+strings.ReplaceAll(hostile, `"`, `\"`)+`"`, 1)
	model = strings.Replace(model, `statement = "A dispatcher can record a call without training."`, `statement = "`+strings.ReplaceAll(hostile, `"`, `\"`)+`"`, 1)
	model = strings.Replace(model, `inputs           = ["Caller details."]`, `inputs           = ["`+strings.ReplaceAll(hostile, `"`, `\"`)+`"]`, 1)
	path := writeFile(t, t.TempDir(), "hostile.ad.hcl", model)
	// When the page renders
	page := diagramPage(t, binary, path)
	// Then no diagram holds raw markup from the model
	for _, id := range []string{"se-d4", "se-d5", "se-d9", "se-d13"} {
		text := section(t, page, id)
		if strings.Contains(text, "<script>alert") {
			t.Errorf("%s holds unescaped model text", id)
		}
		if !strings.Contains(text, "&lt;script&gt;alert") {
			t.Errorf("%s does not show the escaped text", id)
		}
	}
}

func requireSizeGuard(t *testing.T, binary string) {
	// Given a model with three branches of twenty leaf FRs
	path := writeFile(t, t.TempDir(), "large.ad.hcl", largeModel(3, 20))
	// When the page renders
	page := diagramPage(t, binary, path)
	// Then the master matrix and the multi-domain matrix split into parts, and every leaf FR stays
	master := masterMatrix(t, page)
	if strings.Count(master, `<details class="group part">`) < 2 {
		t.Error("D1 is not split")
	}
	if strings.Count(section(t, page, "se-d3"), `<details class="group part">`) < 2 {
		t.Error("D3 is not split")
	}
	for branch := range 3 {
		for leaf := range 20 {
			link := fmt.Sprintf(`href="#fr.leaf_%d_%d"`, branch, leaf)
			if !strings.Contains(master, link) || !strings.Contains(section(t, page, "se-d4"), link) {
				t.Errorf("a diagram lost %s", link)
			}
		}
	}
}

// largeModel writes a design with the given number of root FRs, each split into leaves.
func largeModel(branches, leaves int) string {
	var b strings.Builder
	b.WriteString("design \"large\" {\n  boundary = \"A large design.\"\n}\n\nneed \"use\" {\n  statement = \"Use the system.\"\n}\n")
	for i := range branches {
		fmt.Fprintf(&b, "\nfr \"root_%d\" {\n  need = [need.use]\n  statement = \"Root %d.\"\n}\n", i, i)
		fmt.Fprintf(&b, "\ndp \"root_%d\" {\n  controls = [fr.root_%d]\n  responsibility = \"Root mechanism %d.\"\n  decision = \"selected\"\n}\n", i, i, i)
		for j := range leaves {
			fmt.Fprintf(&b, "\nfr \"leaf_%d_%d\" {\n  parent = dp.root_%d\n  statement = \"Leaf %d of %d.\"\n}\n", i, j, i, j, i)
			fmt.Fprintf(&b, "\ndp \"leaf_%d_%d\" {\n  controls = [fr.leaf_%d_%d]\n  responsibility = \"Leaf mechanism.\"\n  decision = \"selected\"\n}\n", i, j, i, j)
		}
	}
	return b.String()
}
