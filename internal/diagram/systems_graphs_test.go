package diagram

import (
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"github.com/axiomatic-design-hcl/adhcl/internal/assessment"
	"github.com/axiomatic-design-hcl/adhcl/internal/model"
	"github.com/axiomatic-design-hcl/adhcl/internal/validate"
)

const graphsFixture = "systems.ad.hcl"

var knownLabels = []string{labelSource, labelInferred, labelTool, labelDerived, labelGap}

func systemsBuilder(t *testing.T, file string) *builder {
	t.Helper()
	return newBuilder(validate.Run(validate.Request{Path: filepath.Join("testdata", file), Profile: "source"}))
}

func requirementByRoot(t *testing.T, view RequirementView, root string) RequirementPart {
	t.Helper()
	for _, d := range view.Diagrams {
		if d.Root.ID == root {
			if len(d.Parts) != 1 {
				t.Fatalf("%s has %d parts, want 1", root, len(d.Parts))
			}
			return d.Parts[0]
		}
	}
	t.Fatalf("no requirement diagram for %s", root)
	return RequirementPart{}
}

func findNode(t *testing.T, drawing GraphDrawing, id string) GraphNode {
	t.Helper()
	for _, n := range drawing.Nodes {
		if n.ID == id {
			return n
		}
	}
	t.Fatalf("no node %s in drawing", id)
	return GraphNode{}
}

func findScope(t *testing.T, view JunctionDiagramView, id string) JunctionScope {
	t.Helper()
	for _, s := range view.Scopes {
		if s.Scope.ID == id {
			return s
		}
	}
	t.Fatalf("no junction row for %s", id)
	return JunctionScope{}
}

func hasRelation(rows []Relation, source, relation, target, label string) bool {
	for _, r := range rows {
		if r.Source.ID == source && r.Relation == relation && r.Target.ID == target && r.Label == label {
			return true
		}
	}
	return false
}

func edgesNamed(edges []GraphEdge, from, relation, to string) []GraphEdge {
	var out []GraphEdge
	for _, e := range edges {
		if e.From == from && e.Relation == relation && e.To == to {
			out = append(out, e)
		}
	}
	return out
}

func overlaps(a, b GraphNode) bool {
	return a.X < b.X+b.Width && b.X < a.X+a.Width && a.Y < b.Y+b.Height && b.Y < a.Y+a.Height
}

func onBoundary(n GraphNode, p Point) bool {
	inside := p.X >= n.X && p.X <= n.X+n.Width && p.Y >= n.Y && p.Y <= n.Y+n.Height
	return inside && (p.X == n.X || p.X == n.X+n.Width || p.Y == n.Y || p.Y == n.Y+n.Height)
}

func nodeByID(drawing GraphDrawing) map[string]GraphNode {
	out := make(map[string]GraphNode, len(drawing.Nodes))
	for _, n := range drawing.Nodes {
		out[n.ID] = n
	}
	return out
}

// checkDrawingLabelsAndGeometry requires one known label on each node and edge,
// no overlapping boxes, and each arrow starting and ending on the boxes it joins.
func checkDrawingLabelsAndGeometry(t *testing.T, drawing GraphDrawing) {
	t.Helper()
	nodes := nodeByID(drawing)
	for i, a := range drawing.Nodes {
		if !slices.Contains(knownLabels, a.Label) {
			t.Fatalf("node %s has label %q", a.ID, a.Label)
		}
		for _, b := range drawing.Nodes[i+1:] {
			if overlaps(a, b) {
				t.Fatalf("boxes %s and %s overlap", a.ID, b.ID)
			}
		}
	}
	for _, e := range drawing.Edges {
		if !slices.Contains(knownLabels, e.Label) {
			t.Fatalf("edge %s %s %s has label %q", e.From, e.Relation, e.To, e.Label)
		}
		if !onBoundary(nodes[e.From], e.Start) || !onBoundary(nodes[e.To], e.End) {
			t.Fatalf("edge %s %s %s does not start and end on its boxes: %+v %+v", e.From, e.Relation, e.To, e.Start, e.End)
		}
	}
}

func TestRequirementDiagramsHaveOneDiagramForEachRootFR(t *testing.T) {
	// Given the systems fixture, which has three root FRs
	b := systemsBuilder(t, graphsFixture)

	// When the requirement diagrams are built
	view := b.requirementDiagrams()

	// Then each root FR gets one diagram, in authored order
	var roots []string
	for _, d := range view.Diagrams {
		roots = append(roots, d.Root.ID)
	}
	if want := []string{"fr.intake", "fr.route", "fr.report"}; !slices.Equal(roots, want) {
		t.Fatalf("roots = %v, want %v", roots, want)
	}
}

func TestRequirementRelationsMatchDeclaredLinks(t *testing.T) {
	// Given the route diagram of the fixture
	b := systemsBuilder(t, graphsFixture)
	route := requirementByRoot(t, b.requirementDiagrams(), "fr.route")

	// When the relation rows are read
	// Then each declared link appears with its source label
	want := []struct{ source, relation, target, label string }{
		{"fr.plan_route", "deriveReqt", "fr.route", labelSource},
		{"fr.balance_load", "deriveReqt", "fr.route", labelSource},
		{"fr.route.criterion.eta", "refine", "fr.route", labelSource},
		{"fr.plan_route.criterion.plan_time", "deriveReqt", "fr.route.criterion.eta", labelSource},
		{"dp.route_engine", "satisfy", "fr.route", labelSource},
		{"dp.route_solver", "satisfy", "fr.plan_route", labelSource},
		{"constraint.budget", "bounded_by", "fr.route", labelSource},
		{"scenario.plan_peak", "verify", "fr.plan_route.criterion.plan_time", labelSource},
	}
	for _, w := range want {
		if !hasRelation(route.Relations, w.source, w.relation, w.target, w.label) {
			t.Fatalf("missing relation %s %s %s (%s)", w.source, w.relation, w.target, w.label)
		}
	}
}

func TestRequirementInheritedNeedIsDerived(t *testing.T) {
	// Given the route diagram, where plan_route has no need of its own
	b := systemsBuilder(t, graphsFixture)
	route := requirementByRoot(t, b.requirementDiagrams(), "fr.route")

	// When the need of plan_route is read
	// Then the arrow to the inherited need is labelled Derived, and the own need is Source
	if !hasRelation(route.Relations, "fr.plan_route", "trace", "need.fast_response", labelDerived) {
		t.Fatal("inherited need of fr.plan_route is not Derived")
	}
	if !hasRelation(route.Relations, "fr.route", "trace", "need.fast_response", labelSource) {
		t.Fatal("own need of fr.route is not Source")
	}
}

func TestRequirementFRWithoutCriterionHasOneStub(t *testing.T) {
	// Given the intake FR has no criteria
	b := systemsBuilder(t, graphsFixture)
	b.frs["fr.intake"].Criteria = nil

	// When the intake diagram is built
	intake := requirementByRoot(t, b.requirementDiagrams(), "fr.intake")

	// Then exactly one dashed stub refines the FR, labelled Not in source
	stubs := 0
	for _, r := range intake.Relations {
		if r.Source.ID == "" && r.Relation == "refine" && r.Target.ID == "fr.intake" && r.Label == labelGap {
			stubs++
		}
	}
	if stubs != 1 {
		t.Fatalf("stubs = %d, want 1", stubs)
	}
}

func TestRequirementCriterionWithoutScenarioHasStub(t *testing.T) {
	// Given the intake criterion is not verified by any scenario
	b := systemsBuilder(t, graphsFixture)
	intake := requirementByRoot(t, b.requirementDiagrams(), "fr.intake")

	// When the relation rows are read
	// Then a Not in source stub stands where the verifying scenario should be
	if !hasRelation(intake.Relations, "", "verify", "fr.intake.criterion.usable", labelGap) {
		t.Fatal("no verify stub for fr.intake.criterion.usable")
	}
}

func TestRequirementInactiveDPsAreDashedAndLabelled(t *testing.T) {
	// Given the report diagram, which controls two inactive DPs and one active DP
	b := systemsBuilder(t, graphsFixture)
	report := requirementByRoot(t, b.requirementDiagrams(), "fr.report")
	nodes := nodeByID(report.Drawing)

	// When the DP boxes are read
	// Then the inactive DPs are dashed and say Inactive, and the active DP is solid
	for _, id := range []string{"dp.report_stream", "dp.report_manual"} {
		node := findNode(t, report.Drawing, id)
		if !node.Dashed || !hasLineText(node, "Inactive") {
			t.Fatalf("%s is not dashed and labelled Inactive: %+v", id, node)
		}
	}
	if active := nodes["dp.report_job"]; active.Dashed {
		t.Fatal("active DP dp.report_job is dashed")
	}
}

func hasLineText(node GraphNode, text string) bool {
	for _, line := range node.Lines {
		if line.Text == text {
			return true
		}
	}
	return false
}

func TestRequirementRelationTableMatchesArrows(t *testing.T) {
	// Given every root diagram of the fixture
	b := systemsBuilder(t, graphsFixture)

	// When each table is compared with its drawing
	for _, d := range b.requirementDiagrams().Diagrams {
		for _, part := range d.Parts {
			// Then the table has one row for each arrow
			if len(part.Relations) != len(part.Drawing.Edges) {
				t.Fatalf("%s: %d rows for %d arrows", d.Root.ID, len(part.Relations), len(part.Drawing.Edges))
			}
		}
	}
}

func TestRequirementArrowsStartAndEndOnTheirBoxes(t *testing.T) {
	// Given every requirement diagram of the fixture
	b := systemsBuilder(t, graphsFixture)

	// When each drawing is checked for labels, overlaps, and arrow ends
	// Then each node and arrow has one known label, no boxes overlap, and each arrow meets its boxes
	for _, d := range b.requirementDiagrams().Diagrams {
		for _, part := range d.Parts {
			checkDrawingLabelsAndGeometry(t, part.Drawing)
		}
	}
}

func TestRequirementDiagramsAreDeterministic(t *testing.T) {
	// Given two builders over the same fixture, each with its own map instances
	first := systemsBuilder(t, graphsFixture).requirementDiagrams()
	second := systemsBuilder(t, graphsFixture).requirementDiagrams()

	// When the diagrams are compared
	// Then they are identical
	if !reflect.DeepEqual(first, second) {
		t.Fatal("requirement diagrams differ between two builds")
	}
}

func TestRequirementWithoutRootFRHasNoData(t *testing.T) {
	// Given the model has no sibling set for the design
	b := systemsBuilder(t, graphsFixture)
	b.graph.SiblingSets = nil

	// When the requirement view is built
	view := b.requirementDiagrams()

	// Then the view has no data, so the page shows the gap card
	if view.HasData() {
		t.Fatal("view has data without a root FR")
	}
}

func TestJunctionKindsMatchEngineeringRows(t *testing.T) {
	// Given the fixture scopes and the engineering rows for them
	b := systemsBuilder(t, graphsFixture)
	rows := b.junctions()
	view := b.junctionDiagram()

	// When each engineering row is compared with the diagram
	for _, row := range rows {
		// Then the diagram shows the same kind, in a junction circle with the same text
		scope := findScope(t, view, row.ScopeID)
		if scope.Kind != row.Junction {
			t.Fatalf("%s kind = %s, engineering row says %s", row.ScopeID, scope.Kind, row.Junction)
		}
		if text := findNode(t, view.Drawing, "junction:"+row.ScopeID).Text; text != row.Junction {
			t.Fatalf("%s circle reads %q, want %q", row.ScopeID, text, row.Junction)
		}
	}
}

func TestJunctionUnresolvedScopeShowsQuestionMark(t *testing.T) {
	// Given the route_engine scope has an unresolved classification
	b := systemsBuilder(t, graphsFixture)
	b.scopes["dp.route_engine"].Classification = assessment.Unresolved

	// When the junction diagram is built
	view := b.junctionDiagram()

	// Then the scope shows a question mark and does not guess S, C, or F
	if kind := findScope(t, view, "dp.route_engine").Kind; kind != "?" {
		t.Fatalf("kind = %q, want ?", kind)
	}
	if text := findNode(t, view.Drawing, "junction:dp.route_engine").Text; text != "?" {
		t.Fatalf("circle reads %q, want ?", text)
	}
}

func TestJunctionDPWithoutModuleIsDashedBox(t *testing.T) {
	// Given dp.load_balancer is realized by no module
	b := systemsBuilder(t, graphsFixture)

	// When the junction diagram is built
	view := b.junctionDiagram()

	// Then its box is dashed, shows its ID, and is labelled Not in source
	box := findNode(t, view.Drawing, "dp.load_balancer")
	if !box.Dashed || box.Label != labelGap || !hasLineText(box, "dp.load_balancer") {
		t.Fatalf("dp.load_balancer box = %+v", box)
	}
}

func TestJunctionNestedScopeReplacesParentDPBox(t *testing.T) {
	// Given dp.intake_form owns a nested scope of call_form and address_check
	b := systemsBuilder(t, graphsFixture)

	// When the junction diagram is built
	view := b.junctionDiagram()

	// Then no box stands for dp.intake_form, and its nested junction is in the parent order
	for _, n := range view.Drawing.Nodes {
		if n.ID == "dp.intake_form" {
			t.Fatal("dp.intake_form still has a box")
		}
	}
	nested := false
	for _, part := range findScope(t, view, "design.dispatch").Parts {
		nested = nested || (part.DP.ID == "dp.intake_form" && part.Nested.ID == "dp.intake_form")
	}
	if !nested {
		t.Fatal("design.dispatch does not show dp.intake_form as a nested scope")
	}
}

func TestJunctionInactiveDPsAreAbsent(t *testing.T) {
	// Given two inactive DPs in the fixture
	b := systemsBuilder(t, graphsFixture)

	// When the junction diagram is built
	view := b.junctionDiagram()

	// Then neither appears as a box or as a list part
	for _, id := range []string{"dp.report_stream", "dp.report_manual"} {
		for _, n := range view.Drawing.Nodes {
			if n.ID == id {
				t.Fatalf("inactive %s has a box", id)
			}
		}
		for _, s := range view.Scopes {
			for _, part := range s.Parts {
				if part.DP.ID == id {
					t.Fatalf("inactive %s is listed in %s", id, s.Scope.ID)
				}
			}
		}
	}
}

func TestJunctionOrderArrowsFollowDesignOrder(t *testing.T) {
	// Given design.dispatch is decoupled with the order intake_form, route_engine, report_job
	b := systemsBuilder(t, graphsFixture)

	// When the junction diagram is built
	view := b.junctionDiagram()

	// Then an order arrow joins each part to the next one, in that order
	if len(edgesNamed(view.Drawing.Edges, "junction:dp.intake_form", "order", "junction:dp.route_engine")) != 1 {
		t.Fatal("no order arrow from intake_form to route_engine")
	}
	if len(edgesNamed(view.Drawing.Edges, "junction:dp.route_engine", "order", "dp.report_job")) != 1 {
		t.Fatal("no order arrow from route_engine to report_job")
	}
}

func TestJunctionFeedbackScopeDrawsReturnArrow(t *testing.T) {
	// Given dp.route_engine is coupled, so its parts feed back to each other
	b := systemsBuilder(t, graphsFixture)

	// When the junction diagram is built
	view := b.junctionDiagram()

	// Then one feedback arrow returns inside that scope
	var feedback []GraphEdge
	for _, e := range view.Drawing.Edges {
		if e.Relation == "feedback" {
			feedback = append(feedback, e)
		}
	}
	if len(feedback) != 1 || feedback[0].From == feedback[0].To {
		t.Fatalf("feedback arrows = %+v, want one arrow between two parts", feedback)
	}
}

func TestJunctionListShowsCouplingRecordAndBound(t *testing.T) {
	// Given dp.route_engine is coupled through coupling.route_balance with bound 2
	b := systemsBuilder(t, graphsFixture)

	// When the junction list is built
	scope := findScope(t, b.junctionDiagram(), "dp.route_engine")

	// Then the list names the coupling record and its iteration bound
	if len(scope.Couplings) != 1 || scope.Couplings[0].ID != "coupling.route_balance" || scope.Bound != "2" {
		t.Fatalf("coupling = %+v bound = %q", scope.Couplings, scope.Bound)
	}
}

func TestJunctionDiagramHasNoDataWithoutScopes(t *testing.T) {
	// Given the builder has no assessed scopes
	b := systemsBuilder(t, graphsFixture)
	b.scopes = map[model.ID]*assessment.ScopeResult{}

	// When the junction view is built
	view := b.junctionDiagram()

	// Then the view has no data, so the page shows the gap card
	if view.HasData() {
		t.Fatal("junction view has data without scopes")
	}
}

func TestJunctionDiagramsAreDeterministic(t *testing.T) {
	// Given two builders over the same fixture, each with its own map instances
	first := systemsBuilder(t, graphsFixture).junctionDiagram()
	second := systemsBuilder(t, graphsFixture).junctionDiagram()

	// When the views are compared
	// Then they are identical
	if !reflect.DeepEqual(first, second) {
		t.Fatal("junction views differ between two builds")
	}
}

func TestJunctionDiagramLabelsAndGeometry(t *testing.T) {
	// Given the junction diagram of the fixture
	b := systemsBuilder(t, graphsFixture)

	// When the drawing is checked
	// Then each node and arrow has one known label and each arrow meets its boxes
	checkDrawingLabelsAndGeometry(t, b.junctionDiagram().Drawing)
}
