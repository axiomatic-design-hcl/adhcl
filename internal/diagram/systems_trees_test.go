package diagram

import (
	"bytes"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/axiomatic-design-hcl/adhcl/internal/validate"
)

func treeFixture(t *testing.T) Page {
	t.Helper()
	return buildFixture(t, validate.Request{Path: filepath.Join("testdata", "systems.ad.hcl"), Profile: "source"})
}

func onlyTreePart(t *testing.T, parts []TreePart) TreePart {
	t.Helper()
	if len(parts) != 1 {
		t.Fatalf("got %d parts, want 1", len(parts))
	}
	return parts[0]
}

func boxIDs(boxes []TreeBox) []string {
	ids := make([]string, 0, len(boxes))
	for _, box := range boxes {
		ids = append(ids, box.ID)
	}
	return ids
}

func boxByID(t *testing.T, boxes []TreeBox, id string) TreeBox {
	t.Helper()
	for _, box := range boxes {
		if box.ID == id {
			return box
		}
	}
	t.Fatalf("no box for %s", id)
	return TreeBox{}
}

func boxHasText(box TreeBox, text string) bool {
	for _, line := range box.Lines {
		if line.Text == text {
			return true
		}
	}
	return false
}

func findItem(items []TreeItem, id string) (TreeItem, bool) {
	for _, item := range items {
		if item.ID == id {
			return item, true
		}
		if found, ok := findItem(item.Children, id); ok {
			return found, true
		}
	}
	return TreeItem{}, false
}

func listIDs(items []TreeItem) []string {
	var ids []string
	for _, item := range items {
		ids = append(ids, item.ID)
		ids = append(ids, listIDs(item.Children)...)
	}
	return ids
}

func withPrefix(ids []string, prefix string) []string {
	var kept []string
	for _, id := range ids {
		if strings.HasPrefix(id, prefix) {
			kept = append(kept, id)
		}
	}
	return kept
}

func edgePairs(edges []TreeEdge) []string {
	pairs := make([]string, 0, len(edges))
	for _, edge := range edges {
		pairs = append(pairs, edge.From+" -> "+edge.To)
	}
	slices.Sort(pairs)
	return pairs
}

func arrowTargets(edges []TreeEdge, from string) []string {
	var targets []string
	for _, edge := range edges {
		if edge.From == from && edge.Arrow != "" {
			targets = append(targets, edge.To)
		}
	}
	slices.Sort(targets)
	return targets
}

func detailNamed(details []TreeDetail, name string) *TreeDetail {
	for i := range details {
		if details[i].Name == name {
			return &details[i]
		}
	}
	return nil
}

func assertNoOverlap(t *testing.T, name string, boxes []TreeBox) {
	t.Helper()
	for i, a := range boxes {
		for _, b := range boxes[i+1:] {
			overlapX := a.X < b.X+b.Width && b.X < a.X+a.Width
			overlapY := a.Y < b.Y+b.Height && b.Y < a.Y+a.Height
			if overlapX && overlapY {
				t.Errorf("%s: %s overlaps %s", name, a.ID, b.ID)
			}
		}
	}
}

func TestDecompositionDrawsOneBoxPerFRAndDP(t *testing.T) {
	// Given the systems fixture with seven FRs and nine DPs, two of them inactive
	page := treeFixture(t)
	// When the D5 drawing is read
	part := onlyTreePart(t, page.Systems.Decomposition.Parts)
	// Then every FR and every DP has exactly one box, and inactive DPs are not left out
	want := []string{
		"fr.intake", "fr.capture_call", "fr.validate_address", "fr.route", "fr.plan_route", "fr.balance_load", "fr.report",
		"dp.intake_form", "dp.call_form", "dp.address_check", "dp.route_engine", "dp.route_solver", "dp.load_balancer",
		"dp.report_job", "dp.report_stream", "dp.report_manual",
	}
	got := boxIDs(part.Drawing.Boxes)
	slices.Sort(want)
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("boxes = %v, want %v", got, want)
	}
}

func TestDecompositionNumbersMatchProductTab(t *testing.T) {
	// Given the FR and DP rows of the product tab
	page := treeFixture(t)
	part := onlyTreePart(t, page.Systems.Decomposition.Parts)
	// When each drawn box is compared with its row
	for _, row := range page.Lists.FRs {
		// Then the FR box shows the same number as the row
		if box := boxByID(t, part.Drawing.Boxes, row.ID); box.Number != row.Number {
			t.Errorf("%s box number %q, row number %q", row.ID, box.Number, row.Number)
		}
	}
	for _, row := range page.Lists.DPs {
		// Then the DP box shows the same number as the row
		if box := boxByID(t, part.Drawing.Boxes, row.ID); box.Number != row.Number {
			t.Errorf("%s box number %q, row number %q", row.ID, box.Number, row.Number)
		}
	}
}

func TestInactiveDPIsDashedAndHasNoChildren(t *testing.T) {
	// Given the rejected dp.report_manual and the proposed dp.report_stream
	page := treeFixture(t)
	part := onlyTreePart(t, page.Systems.Decomposition.Parts)
	for _, id := range []string{"dp.report_manual", "dp.report_stream"} {
		// When the box, the list entry, and the outgoing arrows are read
		box := boxByID(t, part.Drawing.Boxes, id)
		item, ok := findItem(part.List, id)
		// Then the box is dashed and says Inactive, the entry has no children, and no arrow leaves it
		if !box.Dashed || !boxHasText(box, "Inactive") {
			t.Errorf("%s box dashed=%v, want dashed with the word Inactive", id, box.Dashed)
		}
		if !ok || item.Note != "Inactive" || len(item.Children) != 0 {
			t.Errorf("%s list entry = %+v, want note Inactive and no children", id, item)
		}
		if targets := arrowTargets(part.Drawing.Edges, id); len(targets) != 0 {
			t.Errorf("%s arrows to %v, want none", id, targets)
		}
	}
}

func TestDecompositionArrowGoesFromDPToEachChildFR(t *testing.T) {
	// Given dp.intake_form controls fr.intake, whose child FRs are capture_call and validate_address
	page := treeFixture(t)
	part := onlyTreePart(t, page.Systems.Decomposition.Parts)
	// When the arrows that start at dp.intake_form are read
	got := arrowTargets(part.Drawing.Edges, "dp.intake_form")
	// Then they end at exactly those two child FRs
	want := []string{"fr.capture_call", "fr.validate_address"}
	if !slices.Equal(got, want) {
		t.Errorf("arrow targets = %v, want %v", got, want)
	}
}

func TestDecompositionListMatchesDrawingOrder(t *testing.T) {
	// Given the nested list and the drawn boxes of D5
	page := treeFixture(t)
	part := onlyTreePart(t, page.Systems.Decomposition.Parts)
	for _, prefix := range []string{"fr.", "dp."} {
		// When the FR or DP IDs are read in order from each
		fromList := withPrefix(listIDs(part.List), prefix)
		fromBoxes := withPrefix(boxIDs(part.Drawing.Boxes), prefix)
		// Then both sequences are the same
		if !slices.Equal(fromList, fromBoxes) {
			t.Errorf("%s order in list %v, in drawing %v", prefix, fromList, fromBoxes)
		}
	}
}

func TestEachContainsRefHasOneCompositionLine(t *testing.T) {
	// Given dispatch_core contains intake, address, and routing
	page := treeFixture(t)
	part := onlyTreePart(t, page.Systems.ModuleStructure.Parts)
	// When the D9 lines are read
	got := edgePairs(part.Drawing.Edges)
	// Then there is exactly one line from dispatch_core to each contained module
	want := []string{
		"module.dispatch_core -> module.address",
		"module.dispatch_core -> module.intake",
		"module.dispatch_core -> module.routing",
	}
	if !slices.Equal(got, want) {
		t.Errorf("lines = %v, want %v", got, want)
	}
}

func TestModuleStructureDrawsNoLineBetweenMatchingInputsAndOutputs(t *testing.T) {
	// Given intake outputs "A call record." and address takes the same text as input
	page := treeFixture(t)
	part := onlyTreePart(t, page.Systems.ModuleStructure.Parts)
	// When every line of D9 is read
	for _, edge := range part.Drawing.Edges {
		// Then no line joins two modules that are not a composition
		if edge.From != "module.dispatch_core" {
			t.Errorf("line from %s to %s, want only composition lines from dispatch_core", edge.From, edge.To)
		}
	}
}

func TestModuleWithoutInvariantsShowsGap(t *testing.T) {
	// Given module.address and module.reports declare no invariants
	page := treeFixture(t)
	part := onlyTreePart(t, page.Systems.ModuleStructure.Parts)
	for _, id := range []string{"module.address", "module.reports"} {
		// When the Invariants compartment is read from the nested list
		item, ok := findItem(part.List, id)
		detail := detailNamed(item.Details, "Invariants")
		// Then it has no values, so the page shows Not in source
		if !ok || detail == nil || len(detail.Values) != 0 {
			t.Errorf("%s invariants = %+v, want an empty compartment", id, detail)
		}
	}
}

func TestMeasureEdgesMatchAllocatedFromLinks(t *testing.T) {
	// Given three criteria that declare allocated_from
	page := treeFixture(t)
	part := onlyTreePart(t, page.Systems.Measures.Parts)
	// When the D13 lines are read
	got := edgePairs(part.Drawing.Edges)
	// Then each line runs from the criterion allocated from to the criterion allocated
	want := []string{
		"fr.intake.criterion.usable -> fr.capture_call.criterion.capture_time",
		"fr.route.criterion.eta -> fr.balance_load.criterion.spread",
		"fr.route.criterion.eta -> fr.plan_route.criterion.plan_time",
	}
	if !slices.Equal(got, want) {
		t.Errorf("lines = %v, want %v", got, want)
	}
}

func TestCriterionWithoutMetricIsNotMeasurable(t *testing.T) {
	// Given fr.intake.criterion.usable has a statement and no metric
	page := treeFixture(t)
	part := onlyTreePart(t, page.Systems.Measures.Parts)
	// When its box and list entry are read
	box := boxByID(t, part.Drawing.Boxes, "fr.intake.criterion.usable")
	item, ok := findItem(part.List, "fr.intake.criterion.usable")
	// Then the box is dashed and the entry says Not measurable
	if !box.Dashed || !ok || item.Note != "Not measurable" {
		t.Errorf("box dashed=%v, entry = %+v, want dashed box with note Not measurable", box.Dashed, item)
	}
}

func TestMeasurePredicateMatchesProductTab(t *testing.T) {
	// Given the criteria rows of the product tab
	page := treeFixture(t)
	part := onlyTreePart(t, page.Systems.Measures.Parts)
	for _, row := range page.Lists.Criteria {
		if row.Measure == "" {
			continue
		}
		// When the predicate of the same criterion is read from the nested list
		item, ok := findItem(part.List, row.ID)
		// Then it reads the same as the product tab
		if !ok || item.Text != row.Measure {
			t.Errorf("%s predicate = %q, want %q", row.ID, item.Text, row.Measure)
		}
	}
}

func TestMeasurePredicateShowsNumberAndUnit(t *testing.T) {
	// Given the fixture criterion fr.route.criterion.eta, metric "p95 arrival time", op "<=", value 15, unit "minutes"
	page := treeFixture(t)
	part := onlyTreePart(t, page.Systems.Measures.Parts)
	// When its predicate is read
	item, ok := findItem(part.List, "fr.route.criterion.eta")
	// Then it reads metric, operator, value, and unit in that order
	if want := "p95 arrival time <= 15 minutes"; !ok || item.Text != want {
		t.Errorf("predicate = %q, want %q", item.Text, want)
	}
}

func TestTreeBoxesDoNotOverlap(t *testing.T) {
	// Given the three tree diagrams of the fixture
	page := treeFixture(t)
	drawings := []struct {
		name  string
		parts []TreePart
	}{
		{"D5", page.Systems.Decomposition.Parts},
		{"D9", page.Systems.ModuleStructure.Parts},
		{"D13", page.Systems.Measures.Parts},
	}
	for _, drawing := range drawings {
		// When the boxes of each part are compared pairwise
		for _, part := range drawing.parts {
			// Then no two boxes share space
			assertNoOverlap(t, drawing.name, part.Drawing.Boxes)
		}
	}
}

func TestSplitByBranchKeepsEveryItemOnce(t *testing.T) {
	// Given three roots of 50 nodes each, two in branch "a" and one in branch "b", which is over the size guard
	// When the roots are split
	got := splitByBranch([]int{50, 50, 50}, []string{"a", "a", "b"})
	// Then the parts are the first two roots and then the third, in order of first use
	if want := [][]int{{0, 1}, {2}}; !reflect.DeepEqual(got, want) {
		t.Errorf("parts = %v, want %v", got, want)
	}
	// Given two small roots in different branches
	// When the roots are split
	small := splitByBranch([]int{10, 10}, []string{"a", "b"})
	// Then they stay in one part
	if want := [][]int{{0, 1}}; !reflect.DeepEqual(small, want) {
		t.Errorf("small parts = %v, want %v", small, want)
	}
}

func TestTreeSectionsRenderWithLegendLines(t *testing.T) {
	// Given the systems fixture
	page := treeFixture(t)
	var out bytes.Buffer
	// When the page renders
	if err := Render(&out, page); err != nil {
		t.Fatal(err)
	}
	html := out.String()
	// Then each tree section has its anchor and the page has a legend line for each
	for _, anchor := range []string{"se-d5", "se-d9", "se-d13"} {
		if !strings.Contains(html, `id="`+anchor+`"`) {
			t.Errorf("missing section %s", anchor)
		}
	}
	if n := strings.Count(html, `class="legend-line"`); n < 3 {
		t.Errorf("legend lines = %d, want at least 3", n)
	}
}

func TestEmptyModuleStructureRendersOneGapCard(t *testing.T) {
	// Given the minimal example, which declares no module
	page := buildFixture(t, validate.Request{Path: filepath.Join("..", "..", "examples", "minimal.ad.hcl"), Profile: "source"})
	if page.Systems.ModuleStructure.HasData() {
		t.Fatal("minimal example reports module data")
	}
	var out bytes.Buffer
	// When the page renders
	if err := Render(&out, page); err != nil {
		t.Fatal(err)
	}
	// Then D9 shows exactly one gap card that names the missing module block
	html := out.String()
	d9 := html[strings.Index(html, `id="se-d9"`):strings.Index(html, `id="se-d10"`)]
	if n := strings.Count(d9, "The model declares no module."); n != 1 {
		t.Errorf("gap cards = %d, want 1", n)
	}
}
