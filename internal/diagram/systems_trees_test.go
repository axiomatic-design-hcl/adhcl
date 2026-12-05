package diagram

import (
	"bytes"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/axiomatic-design-hcl/adhcl/internal/model"
	"github.com/axiomatic-design-hcl/adhcl/internal/validate"
)

// decompositionModel has a DP that controls two FRs, a DP that shares one of them, and a
// proposed alternative DP whose child FR is outside the snapshot.
const decompositionModel = `design "d" {
  boundary = "A test boundary."
}

need "n" {
  statement = "A need."
}

fr "x" {
  need      = [need.n]
  statement = "Do x."
}

fr "y" {
  need      = [need.n]
  statement = "Do y."
}

dp "a" {
  controls       = [fr.x, fr.y]
  responsibility = "A."
  decision       = "selected"
}

dp "b" {
  controls       = [fr.y]
  responsibility = "B."
  decision       = "selected"
}

dp "b_alt" {
  controls       = [fr.y]
  responsibility = "B alternative."
  decision       = "proposed"
}

fr "c" {
  parent    = dp.b
  statement = "Do c."
}

dp "c" {
  controls       = [fr.c]
  responsibility = "C."
  decision       = "selected"
}

fr "alt_child" {
  parent    = dp.b_alt
  statement = "Do the alternative child."
}

dp "alt_child" {
  controls       = [fr.alt_child]
  responsibility = "Alternative child."
  decision       = "proposed"
}
`

func treeFixture(t *testing.T) Page {
	t.Helper()
	return buildFixture(t, validate.Request{Path: filepath.Join("testdata", "systems.ad.hcl"), Profile: "source"})
}

func decompositionPage(t *testing.T) Page {
	t.Helper()
	path := filepath.Join(t.TempDir(), "decomposition.ad.hcl")
	if err := os.WriteFile(path, []byte(decompositionModel), 0o600); err != nil {
		t.Fatal(err)
	}
	return buildFixture(t, validate.Request{Path: path, Profile: "source"})
}

func renderedPage(t *testing.T, page Page) string {
	t.Helper()
	var out bytes.Buffer
	if err := Render(&out, page); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

// sectionHTML is the part of a rendered page from one section anchor to the next.
func sectionHTML(t *testing.T, html, anchor, next string) string {
	t.Helper()
	start, end := strings.Index(html, `id="`+anchor+`"`), strings.Index(html, `id="`+next+`"`)
	if start < 0 || end < start {
		t.Fatalf("no section from %s to %s", anchor, next)
	}
	return html[start:end]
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

// compartmentLine is the first line under a compartment name in a module box.
func compartmentLine(box TreeBox, name string) string {
	for i, line := range box.Lines[:len(box.Lines)-1] {
		if line.Text == name {
			return box.Lines[i+1].Text
		}
	}
	return ""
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
		if !row.Active {
			continue
		}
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

func TestDecompositionArrowFollowsParentField(t *testing.T) {
	// Given dp.a controls fr.x and fr.y, dp.b also controls fr.y, and only fr.c names dp.b as its parent
	part := onlyTreePart(t, decompositionPage(t).Systems.Decomposition.Parts)
	// When the arrows that start at dp.a and dp.b are read
	fromA := arrowTargets(part.Drawing.Edges, "dp.a")
	fromB := arrowTargets(part.Drawing.Edges, "dp.b")
	// Then only dp.b has an arrow, to fr.c, since no FR names dp.a as its parent
	if len(fromA) != 0 || !slices.Equal(fromB, []string{"fr.c"}) {
		t.Errorf("arrows from dp.a = %v, from dp.b = %v, want none and [fr.c]", fromA, fromB)
	}
}

func TestDecompositionLeavesOutChildFRsOfInactiveDP(t *testing.T) {
	// Given fr.alt_child names the proposed dp.b_alt as its parent, so it is outside the snapshot
	part := onlyTreePart(t, decompositionPage(t).Systems.Decomposition.Parts)
	// When the boxes and the list entries are read
	boxes, listed := boxIDs(part.Drawing.Boxes), listIDs(part.List)
	// Then fr.alt_child and dp.alt_child, which controls only it, are neither drawn nor listed
	for _, id := range []string{"fr.alt_child", "dp.alt_child"} {
		if slices.Contains(boxes, id) || slices.Contains(listed, id) {
			t.Errorf("%s is shown, want it left out", id)
		}
	}
	// Then the inactive dp.b_alt itself is still shown
	if !slices.Contains(boxes, "dp.b_alt") || !slices.Contains(listed, "dp.b_alt") {
		t.Error("dp.b_alt is left out, want it shown as inactive")
	}
}

func TestDecompositionDrawsNoClayInfluenceLine(t *testing.T) {
	// Given the proposed and rejected alternatives of fr.report in the systems fixture
	html := renderedPage(t, treeFixture(t))
	// When the D5 section is read
	d5 := sectionHTML(t, html, "se-d5", "se-d7")
	// Then no line uses the clay influence style, which marks only cross effects
	if strings.Contains(d5, "edge influence") {
		t.Error("D5 draws a line in the influence style")
	}
}

func TestTreeDrawingsTitleEachBoxAndLineWithItsLabel(t *testing.T) {
	// Given the systems fixture
	html := renderedPage(t, treeFixture(t))
	// When the D5 section is read
	d5 := sectionHTML(t, html, "se-d5", "se-d7")
	// Then the box of a DP and the line from its FR name their label kind
	for _, want := range []string{
		"<title>dp.intake_form: " + labelSource + "</title>",
		"<title>fr.intake to dp.intake_form: " + labelSource + "</title>",
	} {
		if !strings.Contains(d5, want) {
			t.Errorf("D5 has no %s", want)
		}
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
	// Given intake outputs "A call record." that address takes as input, and address outputs
	// "A checked address." that routing takes as input
	page := treeFixture(t)
	part := onlyTreePart(t, page.Systems.ModuleStructure.Parts)
	// When every line of D9 is read
	for _, edge := range part.Drawing.Edges {
		// Then no line joins two modules whose input and output strings match
		pair := []string{edge.From, edge.To}
		slices.Sort(pair)
		if slices.Equal(pair, []string{"module.address", "module.intake"}) || slices.Equal(pair, []string{"module.address", "module.routing"}) {
			t.Errorf("line from %s to %s, want no line from matching strings", edge.From, edge.To)
		}
	}
}

func TestModuleWithoutInvariantsShowsGap(t *testing.T) {
	// Given module.address and module.reports declare no invariants
	page := treeFixture(t)
	part := onlyTreePart(t, page.Systems.ModuleStructure.Parts)
	for _, id := range []string{"module.address", "module.reports"} {
		// When the Invariants compartment is read from the box and from the nested list
		got := compartmentLine(boxByID(t, part.Drawing.Boxes, id), "Invariants")
		item, ok := findItem(part.List, id)
		detail := detailNamed(item.Details, "Invariants")
		// Then the box shows the gap label, and the list entry has no values, so it shows the gap tag
		if got != labelGap {
			t.Errorf("%s invariants compartment shows %q, want %q", id, got, labelGap)
		}
		if !ok || detail == nil || !detail.Empty() {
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
	// Then the box is dashed and carries the tag, and the entry says Not measurable
	if !box.Dashed || !ok || item.Note != "Not measurable" {
		t.Errorf("box dashed=%v, entry = %+v, want dashed box with note Not measurable", box.Dashed, item)
	}
	if !slices.ContainsFunc(box.Lines, func(line NodeLine) bool { return strings.HasPrefix(line.Text, "Not measurable") }) {
		t.Errorf("box lines = %+v, want the Not measurable tag", box.Lines)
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

func TestMeasurePredicateStatesEachValueKind(t *testing.T) {
	metric, unit := "p95 latency", "ms"
	cases := []struct {
		kind  string
		op    model.CriterionOp
		value model.CriterionValue
		want  string
	}{
		{"number", "<=", model.CriterionValue{Kind: model.ValueNumber, Scalar: model.Scalar{Kind: model.ValueNumber, Number: big.NewFloat(200)}}, "p95 latency <= 200 ms"},
		{"string", "=", model.CriterionValue{Kind: model.ValueString, Scalar: model.Scalar{Kind: model.ValueString, Text: "gold"}}, "p95 latency = gold ms"},
		{"bool", "=", model.CriterionValue{Kind: model.ValueBool, Scalar: model.Scalar{Kind: model.ValueBool, Flag: true}}, "p95 latency = true ms"},
		{"list", "in", model.CriterionValue{Kind: model.ValueList, List: []model.Scalar{{Kind: model.ValueString, Text: "a"}, {Kind: model.ValueString, Text: "b"}}}, "p95 latency in a, b ms"},
		{"interval", "in", model.CriterionValue{Kind: model.ValueInterval, Interval: model.Interval{Min: big.NewFloat(100), Max: big.NewFloat(200)}}, "p95 latency in 100 – 200 ms"},
	}
	for _, tc := range cases {
		// Given a criterion with a metric, an operator, a unit, and a value of one kind
		criterion := model.Criterion{Metric: &metric, Op: &tc.op, Value: &tc.value, Unit: &unit}
		// When its predicate is stated
		got := criterionPredicate(&criterion)
		// Then it reads metric, operator, the value as criterionValue writes it, and unit
		if got != tc.want || !strings.Contains(got, criterionValue(tc.value)) {
			t.Errorf("%s predicate = %q, want %q", tc.kind, got, tc.want)
		}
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

// branchedIDs makes n IDs that alternate between the branches fr.a and fr.b.
func branchedIDs(n int) ([]model.ID, func(model.ID) string) {
	ids := make([]model.ID, n)
	branches := make(map[model.ID]string, n)
	for i := range ids {
		ids[i] = model.ID(fmt.Sprintf("node.%d", i))
		branches[ids[i]] = []string{"fr.a", "fr.b"}[i%2]
	}
	return ids, func(id model.ID) string { return branches[id] }
}

// listedIDs builds a part whose list holds the given IDs, so that a test can see each group.
func listedIDs(ids []model.ID) TreePart {
	var part TreePart
	for _, id := range ids {
		part.List = append(part.List, TreeItem{ID: string(id)})
	}
	return part
}

func TestTreePartsSplitOverLimitByBranchKeepingEveryID(t *testing.T) {
	// Given one ID more than the size guard allows, in two interleaved branches
	ids, branch := branchedIDs(maxDiagramNodes + 1)
	// When the tree parts are built
	parts := treeParts("se-dx", "Tree", ids, branch, listedIDs)
	// Then there is one part for each branch, titled with its branch, and every ID is in exactly one part
	if len(parts) != 2 || parts[0].Title != "Tree, under fr.a" || parts[1].Title != "Tree, under fr.b" {
		t.Fatalf("parts = %d, titles %q, want 2 titled by branch", len(parts), []string{parts[0].Title, parts[len(parts)-1].Title})
	}
	got := append(listIDs(parts[0].List), listIDs(parts[1].List)...)
	want := make([]string, len(ids))
	for i, id := range ids {
		want[i] = string(id)
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("parts hold %d IDs, want each of the %d IDs once", len(got), len(want))
	}
}

func TestTreePartsKeepDiagramAtLimitWhole(t *testing.T) {
	// Given exactly as many IDs as the size guard allows, in two branches
	ids, branch := branchedIDs(maxDiagramNodes)
	// When the tree parts are built
	parts := treeParts("se-dx", "Tree", ids, branch, listedIDs)
	// Then they stay in one part with the diagram title
	if len(parts) != 1 || parts[0].Title != "Tree" || len(parts[0].List) != len(ids) {
		t.Errorf("parts = %+v, want one part titled Tree with every ID", parts)
	}
}

func TestSplitTreeDiagramPutsEachPartInItsOwnDetails(t *testing.T) {
	// Given a D5 view split into two parts
	view := DecompositionView{Parts: []TreePart{
		{Anchor: "se-d5-part-1", Title: "Tree, under fr.a"},
		{Anchor: "se-d5-part-2", Title: "Tree, under fr.b"},
	}}
	var out bytes.Buffer
	// When the D5 template renders
	if err := pageTemplate.ExecuteTemplate(&out, "se-d5", view); err != nil {
		t.Fatal(err)
	}
	// Then each part sits in its own details block, summarized by its title
	html := out.String()
	for _, title := range []string{"Tree, under fr.a", "Tree, under fr.b"} {
		if !strings.Contains(html, `<details class="group part"><summary>`+title+`</summary>`) {
			t.Errorf("no details block for %q", title)
		}
	}
}

func TestTreeSectionsRenderWithLegendLines(t *testing.T) {
	// Given the systems fixture
	page := treeFixture(t)
	// When the page renders
	html := renderedPage(t, page)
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
	// When the page renders
	html := renderedPage(t, page)
	// Then D9 shows exactly one gap card that names the missing module block
	d9 := sectionHTML(t, html, "se-d9", "se-d10")
	if n := strings.Count(d9, "The model declares no module."); n != 1 {
		t.Errorf("gap cards = %d, want 1", n)
	}
}
