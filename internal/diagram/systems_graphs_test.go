package diagram

import (
	"fmt"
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

	// Then exactly one dashed Not in source box refines the FR
	nodes := nodeByID(intake.Drawing)
	stubs := 0
	for _, e := range intake.Drawing.Edges {
		if stub := nodes[e.From]; e.Relation == "refine" && e.To == "fr.intake" && stub.Dashed && stub.Label == labelGap {
			stubs++
		}
	}
	if stubs != 1 {
		t.Fatalf("stub boxes = %d, want 1", stubs)
	}
}

func TestRequirementEachArrowHasDeclaredReferenceOrDerivedLabel(t *testing.T) {
	// Given every requirement diagram of the fixture
	b := systemsBuilder(t, graphsFixture)

	// When each row of each link table is read
	for _, d := range b.requirementDiagrams().Diagrams {
		for _, part := range d.Parts {
			for _, r := range part.Relations {
				// Then it points at the line that declares it, or it is Derived, or it is a gap stub
				declared := r.Location != "" && r.Source.ID != ""
				if !declared && r.Label != labelDerived && r.Label != labelGap {
					t.Errorf("%s %s %s (%s) has no declared reference", r.Source.ID, r.Relation, r.Target.ID, r.Label)
				}
			}
		}
	}
}

func TestRequirementLinksDeclaredByAnInferredFRAreInferred(t *testing.T) {
	// Given fr.route and its child fr.plan_route come from inference
	b := systemsBuilder(t, graphsFixture)
	inferred := model.OriginInferred
	b.frs["fr.route"].Origin = &inferred
	b.frs["fr.plan_route"].Origin = &inferred

	// When the route diagram is built
	route := requirementByRoot(t, b.requirementDiagrams(), "fr.route")

	// Then the trace, bounded_by, and deriveReqt links that those FRs declare are Inferred
	want := []struct{ source, relation, target string }{
		{"fr.route", "trace", "need.fast_response"},
		{"constraint.budget", "bounded_by", "fr.route"},
		{"fr.plan_route", "deriveReqt", "fr.route"},
	}
	for _, w := range want {
		if !hasRelation(route.Relations, w.source, w.relation, w.target, labelInferred) {
			t.Errorf("%s %s %s is not Inferred", w.source, w.relation, w.target)
		}
	}
}

func TestRequirementBoxShowsCitesAsHoverText(t *testing.T) {
	// Given fr.route cites a source
	b := systemsBuilder(t, graphsFixture)
	b.frs["fr.route"].Cites = []model.Ref{{Target: "source.dispatch_study"}}

	// When the route diagram is built
	route := requirementByRoot(t, b.requirementDiagrams(), "fr.route")

	// Then the FR box names the citation, and no arrow stands for it
	if note := findNode(t, route.Drawing, "fr.route").Note; note != "Cites source.dispatch_study" {
		t.Fatalf("note = %q, want the citation", note)
	}
	for _, e := range route.Drawing.Edges {
		if e.To == "source.dispatch_study" {
			t.Fatal("the citation is drawn as an arrow")
		}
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

// onlyDrawing returns the junction drawing of a view that the size guard keeps whole.
func onlyDrawing(t *testing.T, view JunctionDiagramView) GraphDrawing {
	t.Helper()
	if len(view.Drawings) != 1 {
		t.Fatalf("junction view has %d drawings, want 1", len(view.Drawings))
	}
	return view.Drawings[0]
}

func TestJunctionKindsMatchEngineeringRows(t *testing.T) {
	// Given the fixture scopes and the engineering rows for them
	b := systemsBuilder(t, graphsFixture)
	rows := b.junctions()
	view := b.junctionDiagram()

	// When each engineering row is compared with the diagram
	for _, row := range rows {
		// Then the diagram holds the same row, and its junction circle reads the same kind
		scope := findScope(t, view, row.ScopeID)
		if !reflect.DeepEqual(scope.JunctionRow, row) {
			t.Fatalf("%s diagram row = %+v, engineering row = %+v", row.ScopeID, scope.JunctionRow, row)
		}
		if circle := findNode(t, onlyDrawing(t, view), "junction:"+row.ScopeID); !hasLineText(circle, row.Junction) {
			t.Fatalf("%s circle does not read %q: %+v", row.ScopeID, row.Junction, circle.Lines)
		}
	}
}

func TestJunctionUnresolvedScopeShowsQuestionMarkOnBothViews(t *testing.T) {
	// Given the route_engine scope has an unresolved classification
	b := systemsBuilder(t, graphsFixture)
	b.scopes["dp.route_engine"].Classification = assessment.Unresolved

	// When the engineering rows and the junction diagram are built
	rows := b.junctions()
	view := b.junctionDiagram()

	// Then the engineering tab keeps the scope with "?" and its meaning, instead of dropping it
	var row *JunctionRow
	for i := range rows {
		if rows[i].ScopeID == "dp.route_engine" {
			row = &rows[i]
		}
	}
	if row == nil || row.Junction != "?" || row.Meaning == "" {
		t.Fatalf("engineering row = %+v, want junction ? with a meaning", row)
	}
	// And the diagram shows "?", does not guess S, C, or F, and links to the matrix as the cause
	scope := findScope(t, view, "dp.route_engine")
	if scope.Junction != "?" || scope.Cause != matrixAnchor("dp.route_engine") {
		t.Fatalf("junction = %q cause = %q, want ? and the matrix anchor", scope.Junction, scope.Cause)
	}
	if circle := findNode(t, onlyDrawing(t, view), "junction:dp.route_engine"); !hasLineText(circle, "?") {
		t.Fatalf("circle does not read ?: %+v", circle.Lines)
	}
}

func TestJunctionDPWithoutModuleIsDashedBox(t *testing.T) {
	// Given dp.load_balancer is realized by no module
	b := systemsBuilder(t, graphsFixture)

	// When the junction diagram is built
	view := b.junctionDiagram()

	// Then its box is dashed, shows its ID, and is labelled Not in source
	box := findNode(t, onlyDrawing(t, view), "dp.load_balancer")
	if !box.Dashed || box.Label != labelGap || !hasLineText(box, "dp.load_balancer") {
		t.Fatalf("dp.load_balancer box = %+v", box)
	}
}

func TestJunctionDPWithTwoModulesListsBoth(t *testing.T) {
	// Given a second module also realizes dp.call_form
	b := systemsBuilder(t, graphsFixture)
	b.core.Modules = append(b.core.Modules, model.Module{Header: model.Header{ID: "module.form_backup"}, Realizes: model.Optional[model.Ref]{Present: true, Items: []model.Ref{{Target: "dp.call_form"}}}})

	// When the junction diagram is built
	view := b.junctionDiagram()

	// Then the part names both modules, so the list does not hide a declared realization
	for _, part := range findScope(t, view, "dp.intake_form").Parts {
		if part.DP.ID != "dp.call_form" {
			continue
		}
		if len(part.Modules) != 2 || part.Modules[0].ID != "module.intake" || part.Modules[1].ID != "module.form_backup" {
			t.Fatalf("dp.call_form modules = %+v, want module.intake and module.form_backup", part.Modules)
		}
		return
	}
	t.Fatal("dp.call_form is not a part of dp.intake_form")
}

func TestJunctionNestedScopeReplacesParentDPBox(t *testing.T) {
	// Given dp.intake_form owns a nested scope of call_form and address_check
	b := systemsBuilder(t, graphsFixture)

	// When the junction diagram is built
	view := b.junctionDiagram()

	// Then no box stands for dp.intake_form, and its nested junction is in the parent order
	for _, n := range onlyDrawing(t, view).Nodes {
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
		for _, n := range onlyDrawing(t, view).Nodes {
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
	edges := onlyDrawing(t, b.junctionDiagram()).Edges

	// Then an order arrow joins each part to the next one, in that order
	if len(edgesNamed(edges, "junction:dp.intake_form", "order", "junction:dp.route_engine")) != 1 {
		t.Fatal("no order arrow from intake_form to route_engine")
	}
	if len(edgesNamed(edges, "junction:dp.route_engine", "order", "dp.report_job")) != 1 {
		t.Fatal("no order arrow from route_engine to report_job")
	}
}

func TestJunctionFeedbackScopeDrawsReturnArrow(t *testing.T) {
	// Given dp.route_engine is coupled, so its parts feed back to each other
	b := systemsBuilder(t, graphsFixture)

	// When the junction diagram is built
	edges := onlyDrawing(t, b.junctionDiagram()).Edges

	// Then one feedback arrow returns from the last part to the first
	feedback := edgesNamed(edges, "dp.load_balancer", "feedback", "dp.route_solver")
	if len(feedback) != 1 {
		t.Fatalf("feedback arrows = %+v, want one from dp.load_balancer to dp.route_solver", feedback)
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
	b.res.Scopes = nil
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
	checkDrawingLabelsAndGeometry(t, onlyDrawing(t, b.junctionDiagram()))
}

// wideScope is a scope of n DPs that no module realizes, with IDs that start with prefix.
func wideScope(id, prefix string, n int) JunctionScope {
	scope := JunctionScope{JunctionRow: JunctionRow{Scope: Ref{ID: id}, ScopeID: id, Junction: "S"}}
	for i := range n {
		scope.Parts = append(scope.Parts, JunctionPart{DP: Ref{ID: fmt.Sprintf("%s%d", prefix, i)}, Label: labelGap})
	}
	return scope
}

func TestLargeJunctionTreeSplitsByNestedScope(t *testing.T) {
	// Given a chained root scope with three nested scopes of fifty DPs each
	nested := []JunctionScope{wideScope("dp.a", "dp.a.", 50), wideScope("dp.b", "dp.b.", 50), wideScope("dp.c", "dp.c.", 50)}
	root := JunctionScope{JunctionRow: JunctionRow{Scope: Ref{ID: "design"}, ScopeID: "design", Junction: "C"}}
	for _, s := range nested {
		root.Parts = append(root.Parts, JunctionPart{DP: s.Scope, Nested: s.Scope})
	}

	// When the drawings are built
	drawings := junctionDrawings(append([]JunctionScope{root}, nested...))

	// Then the root and each nested scope get a drawing within the size guard
	if len(drawings) != 4 {
		t.Fatalf("got %d drawings, want 4", len(drawings))
	}
	boxes := map[string]int{}
	for _, d := range drawings {
		if len(d.Nodes) > maxDiagramNodes {
			t.Errorf("%s has %d nodes, want at most %d", d.Title, len(d.Nodes), maxDiagramNodes)
		}
		for _, n := range d.Nodes {
			boxes[n.ID]++
		}
	}
	// And each DP box is drawn once, and the root keeps its order arrows between nested junctions
	for _, s := range nested {
		for _, p := range s.Parts {
			if boxes[p.DP.ID] != 1 {
				t.Errorf("%s is drawn %d times, want 1", p.DP.ID, boxes[p.DP.ID])
			}
		}
	}
	if len(edgesNamed(drawings[0].Edges, "junction:dp.a", "order", "junction:dp.b")) != 1 {
		t.Error("the root drawing lost the order arrow from dp.a to dp.b")
	}
}
