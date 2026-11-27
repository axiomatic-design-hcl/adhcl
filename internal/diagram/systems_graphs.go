package diagram

import (
	"fmt"
	"strings"

	"github.com/axiomatic-design-hcl/adhcl/internal/assessment"
	"github.com/axiomatic-design-hcl/adhcl/internal/model"
)

// RequirementView is the requirement diagram: one drawing per root FR.
type RequirementView struct {
	Diagrams []RequirementDiagram
}

// HasData reports whether there is any root FR to draw.
func (v RequirementView) HasData() bool {
	return len(v.Diagrams) > 0
}

// RequirementDiagram is the requirement tree under one root FR, split into parts when large.
type RequirementDiagram struct {
	Root  Ref
	Parts []RequirementPart
}

// RequirementPart is one drawing of a requirement tree with its link table.
type RequirementPart struct {
	Drawing   GraphDrawing
	Relations []Relation
}

// Relation is one authored link shown as a table row and as an arrow.
type Relation struct {
	Source   Ref
	Target   Ref
	Relation string
	Label    string
	Location string
}

// JunctionDiagramView is the module junction drawing with one row per scope.
type JunctionDiagramView struct {
	Drawing GraphDrawing
	Scopes  []JunctionScope
}

// HasData reports whether there is any scope to draw.
func (v JunctionDiagramView) HasData() bool {
	return len(v.Scopes) > 0
}

// JunctionScope is one scope with its junction kind, parts, and couplings.
type JunctionScope struct {
	Scope     Ref
	Kind      string
	Meaning   string
	Bound     string
	Parts     []JunctionPart
	Couplings []Ref
}

// JunctionPart is one active DP in a scope: a nested scope, a module box, or a gap.
type JunctionPart struct {
	DP     Ref
	Module Ref
	Nested Ref
	Gap    bool
	Text   string
	Label  string
}

// Kinds and relation names of the requirement diagram.
const (
	reqKindNeed       = "«need»"
	reqKindConstraint = "«constraint»"
	reqKindFR         = "«requirement»"
	reqKindCriterion  = "«criterion»"
	reqKindDP         = "«block»"
	reqKindInactive   = "Inactive"
	reqKindScenario   = "«testCase»"

	reqRelTrace   = "trace"
	reqRelDerive  = "deriveReqt"
	reqRelRefine  = "refine"
	reqRelSatisfy = "satisfy"
	reqRelVerify  = "verify"
	reqRelBounded = "bounded_by"

	reqStubCriterion = "No criterion"
	reqStubScenario  = "No verifying scenario"
	reqStubDP        = "No active design parameter"
	reqOutsideText   = "Outside this diagram"
)

// Columns of the requirement diagram: needs and constraints sit left of the root FR,
// and each deeper FR sits one column further right.
const (
	reqLaneNeeds   = 0
	reqFirstFRLane = 1
)

// Junction kinds that draw arrows between their parts, and the arrows they draw.
const (
	junctionUnresolved  = "?"
	junctionChain       = "C"
	junctionLoop        = "F"
	junctionModuleKind  = "Module"
	junctionNodePrefix  = "junction:"
	junctionRelContains = "contains"
	junctionRelOrder    = "order"
	junctionRelFeedback = "feedback"
)

// treeFR is one FR in a requirement tree, with the FR whose DP allocates it.
type treeFR struct {
	ID     model.ID
	Parent model.ID
	Depth  int
}

// reqLanes are the columns of the criteria, DP, and scenario lanes, which sit after the FRs.
type reqLanes struct {
	criteria  int
	dps       int
	scenarios int
}

func newReqLanes(maxDepth int) reqLanes {
	first := reqFirstFRLane + maxDepth + 1
	return reqLanes{criteria: first, dps: first + 1, scenarios: first + 2}
}

// reqDiagram collects the nodes and links of one requirement tree.
type reqDiagram struct {
	b      *builder
	lanes  reqLanes
	known  map[model.ID]bool // FRs and criteria in this tree
	nodes  []graphNode
	links  []graphLink
	placed map[string]bool
}

func (b *builder) requirementDiagrams() RequirementView {
	set, ok := b.graph.SiblingSet(b.graph.Design)
	if !ok {
		return RequirementView{}
	}
	var view RequirementView
	for _, root := range set.FRs {
		view.Diagrams = append(view.Diagrams, b.requirementDiagram(root))
	}
	return view
}

func (b *builder) requirementDiagram(root model.ID) RequirementDiagram {
	tree := b.requirementTree(root)
	d := b.newReqDiagram(tree)
	for _, fr := range tree {
		d.addFR(fr)
	}
	return RequirementDiagram{Root: b.ref(root), Parts: requirementParts(root, d.nodes, d.links)}
}

// requirementTree lists the FRs under root breadth first, each once.
func (b *builder) requirementTree(root model.ID) []treeFR {
	seen := map[model.ID]bool{root: true}
	queue := []treeFR{{ID: root}}
	for i := 0; i < len(queue); i++ { // the queue grows while it is walked
		fr := queue[i]
		for _, child := range b.requirementChildren(fr.ID) {
			if seen[child] {
				continue
			}
			seen[child] = true
			queue = append(queue, treeFR{ID: child, Parent: fr.ID, Depth: fr.Depth + 1})
		}
	}
	return queue
}

// requirementChildren lists the FRs that the active DPs controlling fr allocate.
func (b *builder) requirementChildren(fr model.ID) []model.ID {
	var children []model.ID
	for _, dp := range b.core.DPs {
		if !b.isActiveDP(dp.ID) || !b.controls(dp.ID, fr) {
			continue
		}
		if set, ok := b.graph.SiblingSet(dp.ID); ok {
			children = append(children, set.FRs...)
		}
	}
	return children
}

func (b *builder) newReqDiagram(tree []treeFR) *reqDiagram {
	maxDepth := 0
	known := map[model.ID]bool{}
	for _, fr := range tree {
		maxDepth = max(maxDepth, fr.Depth)
		known[fr.ID] = true
		for _, c := range b.frs[fr.ID].Criteria {
			known[c.ID] = true
		}
	}
	return &reqDiagram{b: b, lanes: newReqLanes(maxDepth), known: known, placed: map[string]bool{}}
}

// requirementParts splits one tree into drawings of at most maxDiagramNodes nodes and
// lays out each part with its link table.
func requirementParts(root model.ID, nodes []graphNode, links []graphLink) []RequirementPart {
	parts := splitGraph(nodes, links, string(root), maxDiagramNodes)
	out := make([]RequirementPart, 0, len(parts))
	for i, part := range parts {
		drawing := layoutGraph(requirementKey(root, i), requirementTitle(root, i, len(parts)), part.Nodes, part.Links)
		out = append(out, RequirementPart{Drawing: drawing, Relations: relationRows(part.Links)})
	}
	return out
}

func requirementKey(root model.ID, part int) string {
	return fmt.Sprintf("se-d4-%s-%d", strings.ReplaceAll(string(root), ".", "-"), part+1)
}

func requirementTitle(root model.ID, part, parts int) string {
	title := "Requirements under " + string(root)
	if parts > 1 {
		title += fmt.Sprintf(", part %d of %d", part+1, parts)
	}
	return title
}

func relationRows(links []graphLink) []Relation {
	rows := make([]Relation, 0, len(links))
	for _, l := range links {
		rows = append(rows, l.Row)
	}
	return rows
}

// addFR draws one FR with its links to its needs, constraints, parent, criteria, and DPs.
func (d *reqDiagram) addFR(fr treeFR) {
	rec := d.b.frs[fr.ID]
	d.addNode(originBox(fr.ID, reqKindFR, rec.Statement, reqFirstFRLane+fr.Depth, rec.Origin))
	d.addTraces(fr.ID, d.b.needs[fr.ID])
	d.addBoundedBy(fr.ID, rec.BoundedBy)
	d.addParentLink(fr, rec.Parent)
	d.addCriteria(fr.ID, rec.Criteria)
	d.addSatisfiers(fr.ID)
}

// addTraces links fr to each need it traces to. A need that fr inherits is derived.
func (d *reqDiagram) addTraces(fr model.ID, trace assessment.NeedTrace) {
	label := labelSource
	if trace.Inherited() {
		label = labelDerived
	}
	loc := location(d.b.frs[fr].Range)
	for _, need := range trace.Needs {
		d.addNeed(need)
		d.link(fr, need, d.b.relationRow(fr, need, reqRelTrace, label, loc))
	}
}

func (d *reqDiagram) addNeed(id model.ID) {
	rec := d.b.needRecord(id)
	d.addNode(originBox(id, reqKindNeed, rec.Statement, reqLaneNeeds, rec.Origin))
}

// addBoundedBy links each constraint in refs to target.
func (d *reqDiagram) addBoundedBy(target model.ID, refs []model.Ref) {
	for _, ref := range refs {
		d.addConstraint(ref.Target)
		d.link(ref.Target, target, d.b.relationRow(ref.Target, target, reqRelBounded, labelSource, location(ref.Range)))
	}
}

func (d *reqDiagram) addConstraint(id model.ID) {
	rec := d.b.constraintRecord(id)
	d.addNode(originBox(id, reqKindConstraint, rec.Statement, reqLaneNeeds, rec.Origin))
}

// addParentLink links a child FR to the FR whose DP allocates it.
func (d *reqDiagram) addParentLink(fr treeFR, parent *model.Ref) {
	if fr.Parent == "" {
		return
	}
	loc := ""
	if parent != nil {
		loc = location(parent.Range)
	}
	d.link(fr.ID, fr.Parent, d.b.relationRow(fr.ID, fr.Parent, reqRelDerive, labelSource, loc))
}

// addCriteria draws each criterion of fr, or a gap stub when fr has none.
func (d *reqDiagram) addCriteria(fr model.ID, criteria []model.Criterion) {
	if len(criteria) == 0 {
		d.addGap(reqRelRefine, fr, reqKindCriterion, reqStubCriterion, d.lanes.criteria)
	}
	for _, c := range criteria {
		d.addCriterion(fr, c)
	}
}

func (d *reqDiagram) addCriterion(fr model.ID, c model.Criterion) {
	label := originLabel(c.Origin)
	d.addNode(graphNode{ID: string(c.ID), Shape: shapeBox, Col: d.lanes.criteria, Label: label, Lines: nodeLines(reqKindCriterion, string(c.ID), criterionText(c), label)})
	d.link(c.ID, fr, d.b.relationRow(c.ID, fr, reqRelRefine, label, location(c.Range)))
	d.addAllocation(c)
	d.addVerification(c)
}

// addAllocation links a criterion to the criterion it is allocated from. A source outside
// this tree is drawn as a box that says so.
func (d *reqDiagram) addAllocation(c model.Criterion) {
	if c.AllocatedFrom == nil {
		return
	}
	target := c.AllocatedFrom.Target
	if !d.known[target] {
		d.addNode(graphNode{ID: string(target), Shape: shapeBox, Col: d.lanes.criteria, Label: labelSource, Lines: nodeLines(reqKindCriterion, string(target), reqOutsideText, labelSource)})
	}
	d.link(c.ID, target, d.b.relationRow(c.ID, target, reqRelDerive, originLabel(c.Origin), location(c.AllocatedFrom.Range)))
}

// addVerification links each scenario that verifies c, or draws a gap stub when none does.
func (d *reqDiagram) addVerification(c model.Criterion) {
	verified := false
	for _, s := range d.b.core.Scenarios {
		at, ok := refAt(s.Verifies.Items, c.ID)
		if !ok {
			continue
		}
		verified = true
		d.addNode(originBox(s.ID, reqKindScenario, text(s.Description), d.lanes.scenarios, s.Origin))
		d.link(s.ID, c.ID, d.b.relationRow(s.ID, c.ID, reqRelVerify, originLabel(s.Origin), location(at.Range)))
	}
	if !verified {
		d.addGap(reqRelVerify, c.ID, reqKindScenario, reqStubScenario, d.lanes.scenarios)
	}
}

// addSatisfiers draws each DP that controls fr. Inactive DPs are dashed. When no DP is
// active, a gap stub stands in for the missing one.
func (d *reqDiagram) addSatisfiers(fr model.ID) {
	active := false
	for _, dp := range d.b.core.DPs {
		if !d.b.controls(dp.ID, fr) {
			continue
		}
		d.addDP(dp)
		ref, _ := refAt(dp.Controls, fr)
		d.link(dp.ID, fr, d.b.relationRow(dp.ID, fr, reqRelSatisfy, originLabel(dp.Origin), location(ref.Range)))
		active = active || d.b.isActiveDP(dp.ID)
	}
	if !active {
		d.addGap(reqRelSatisfy, fr, reqKindDP, reqStubDP, d.lanes.dps)
	}
}

// addDP draws a DP once, with its bounding constraints. An inactive DP says so.
func (d *reqDiagram) addDP(dp model.DP) {
	kind, dashed := reqKindDP, false
	if !d.b.isActiveDP(dp.ID) {
		kind, dashed = reqKindInactive, true
	}
	node := originBox(dp.ID, kind, dp.Responsibility, d.lanes.dps, dp.Origin)
	node.Dashed = dashed
	if d.addNode(node) {
		d.addBoundedBy(dp.ID, dp.BoundedBy)
	}
}

// addGap draws a dashed stub for a record the source does not have, linked to target.
func (d *reqDiagram) addGap(relation string, target model.ID, kind, text string, col int) {
	stub := stubID(relation, target)
	d.addNode(graphNode{ID: string(stub), Shape: shapeBox, Col: col, Label: labelGap, Dashed: true, Lines: nodeLines(kind, "", text, labelGap)})
	d.link(stub, target, d.b.relationRow("", target, relation, labelGap, ""))
}

// addNode adds a node unless one with its ID is already placed. It reports whether it added one.
func (d *reqDiagram) addNode(n graphNode) bool {
	if d.placed[n.ID] {
		return false
	}
	d.placed[n.ID] = true
	d.nodes = append(d.nodes, n)
	return true
}

func (d *reqDiagram) link(from, to model.ID, row Relation) {
	d.links = append(d.links, graphLink{From: string(from), To: string(to), Row: row})
}

// relationRow builds the table row for one link. An empty source means a gap stub.
func (b *builder) relationRow(source, target model.ID, relation, label, loc string) Relation {
	row := Relation{Target: b.ref(target), Relation: relation, Label: label, Location: loc}
	if source != "" {
		row.Source = b.ref(source)
	}
	return row
}

// needRecord finds a need by ID. A traced need always exists in a valid model.
func (b *builder) needRecord(id model.ID) model.Need {
	for _, n := range b.core.Needs {
		if n.ID == id {
			return n
		}
	}
	return model.Need{Header: model.Header{ID: id}}
}

func (b *builder) constraintRecord(id model.ID) model.Constraint {
	for _, c := range b.core.Constraints {
		if c.ID == id {
			return c
		}
	}
	return model.Constraint{Header: model.Header{ID: id}}
}

// originBox is a box for a record: its kind, its ID, its text, and where it was declared.
func originBox(id model.ID, kind, text string, col int, origin *model.Origin) graphNode {
	label := originLabel(origin)
	return graphNode{ID: string(id), Shape: shapeBox, Col: col, Label: label, Lines: nodeLines(kind, string(id), text, label)}
}

// stubID names the gap stub for one missing relation to target.
func stubID(relation string, target model.ID) model.ID {
	return model.ID("gap:" + relation + ":" + string(target))
}

// refAt finds the ref to id among refs, so a link can point at the line that wrote it.
func refAt(refs []model.Ref, id model.ID) (model.Ref, bool) {
	for _, r := range refs {
		if r.Target == id {
			return r, true
		}
	}
	return model.Ref{}, false
}

// criterionText is the statement of a criterion, or its metric and target when it has none.
func criterionText(c model.Criterion) string {
	if c.Statement != nil {
		return *c.Statement
	}
	if c.Value == nil {
		return text(c.Metric)
	}
	return strings.TrimSpace(strings.Join([]string{text(c.Metric), criterionValue(*c.Value), text(c.Unit)}, " "))
}

func (b *builder) junctionDiagram() JunctionDiagramView {
	rows := b.junctionRows()
	if len(rows) == 0 {
		return JunctionDiagramView{}
	}
	return JunctionDiagramView{Drawing: junctionDrawing(rows), Scopes: rows}
}

// junctionRows gives one row for each scope that has a classification, except master.
func (b *builder) junctionRows() []JunctionScope {
	var rows []JunctionScope
	for _, scope := range b.orderedScopes() {
		if scope.Matrix.Scope == "master" || b.scopes[scope.Matrix.Scope] == nil {
			continue
		}
		rows = append(rows, b.junctionRow(scope))
	}
	return rows
}

func (b *builder) junctionRow(scope *assessment.ScopeResult) JunctionScope {
	id := scope.Matrix.Scope
	kind := assessment.Junction(scope.Classification)
	if kind == "" {
		kind = junctionUnresolved
	}
	bound, couplings := b.couplingsOf(id)
	_, dps := designOrder(scope)
	return JunctionScope{Scope: b.ref(id), Kind: kind, Meaning: junctionMeaning[kind], Bound: bound, Parts: b.junctionParts(dps), Couplings: couplings}
}

// couplingsOf lists the couplings that target scope, and the iteration bound of the last one.
func (b *builder) couplingsOf(scope model.ID) (string, []Ref) {
	var refs []Ref
	bound := ""
	for _, c := range b.core.Couplings {
		if c.Scope.Target != scope {
			continue
		}
		refs = append(refs, b.ref(c.ID))
		if c.IterationBound != nil {
			bound = c.IterationBound.Text('g', -1)
		}
	}
	return bound, refs
}

func (b *builder) junctionParts(dps []model.ID) []JunctionPart {
	var parts []JunctionPart
	for _, dp := range dps {
		if b.isActiveDP(dp) {
			parts = append(parts, b.junctionPart(dp))
		}
	}
	return parts
}

// junctionPart is a nested scope when the DP has its own scope, otherwise a module box
// when some module realizes it, otherwise a gap.
func (b *builder) junctionPart(dp model.ID) JunctionPart {
	part := JunctionPart{DP: b.ref(dp), Text: b.dps[dp].Responsibility}
	if b.scopes[dp] != nil {
		part.Nested = b.ref(dp)
		return part
	}
	module, ok := b.realizerOf(dp)
	if !ok {
		part.Gap, part.Label = true, labelGap
		return part
	}
	part.Module, part.Label = b.ref(module.ID), originLabel(module.Origin)
	return part
}

func (b *builder) realizerOf(dp model.ID) (model.Module, bool) {
	for _, m := range b.core.Modules {
		if containsRef(m.Realizes.Items, dp) {
			return m, true
		}
	}
	return model.Module{}, false
}

// junctionLayout places scope junctions and their parts on a grid, one column per leaf part.
type junctionLayout struct {
	scopes map[string]JunctionScope
	nested map[string]bool
	cursor int
	nodes  []graphNode
	links  []graphLink
}

func junctionDrawing(rows []JunctionScope) GraphDrawing {
	l := newJunctionLayout(rows)
	for _, row := range rows {
		if !l.nested[string(row.Scope.ID)] {
			l.placeScope(row, 0)
		}
	}
	return layoutGraph("se-d14", "Module junctions", l.nodes, l.links)
}

func newJunctionLayout(rows []JunctionScope) *junctionLayout {
	l := &junctionLayout{scopes: map[string]JunctionScope{}, nested: map[string]bool{}}
	for _, row := range rows {
		l.scopes[row.Scope.ID] = row
		for _, p := range row.Parts {
			if p.Nested.ID != "" {
				l.nested[p.Nested.ID] = true
			}
		}
	}
	return l
}

// placeScope draws a scope's junction on row and its parts on the row below. It returns the
// columns that its parts span, so the enclosing scope can place its own junction.
func (l *junctionLayout) placeScope(scope JunctionScope, row int) (first, last int) {
	first, last = -1, -1
	var parts []string
	for _, part := range scope.Parts {
		id, lo, hi := l.placePart(part, row+1)
		parts = append(parts, id)
		if first < 0 {
			first = lo
		}
		last = hi
	}
	if first < 0 {
		first, last = l.cursor, l.cursor
		l.cursor++
	}
	circle := junctionNodeID(scope.Scope.ID)
	l.addCircle(scope, row, (first+last)/2)
	l.addArrows(circle, scope.Kind, parts)
	return first, last
}

// placePart draws one part on row and returns its node ID and the columns it spans.
func (l *junctionLayout) placePart(part JunctionPart, row int) (id string, first, last int) {
	if part.Nested.ID != "" {
		first, last = l.placeScope(l.scopes[part.Nested.ID], row)
		return junctionNodeID(part.Nested.ID), first, last
	}
	col := l.cursor
	l.cursor++
	l.addPart(part, col, row)
	return part.DP.ID, col, col
}

func (l *junctionLayout) addCircle(scope JunctionScope, row, col int) {
	lines := []NodeLine{
		{Text: scope.Kind, DY: circleRadius + circleKindBaseline},
		{Text: scope.Scope.ID, ID: true, DY: circleLineDY},
	}
	l.nodes = append(l.nodes, graphNode{ID: junctionNodeID(scope.Scope.ID), Shape: shapeCircle, Col: col, Row: row, Text: scope.Kind, Label: labelTool, Lines: lines})
}

// circleKindBaseline moves the junction letter down so that it sits in the middle of the circle.
const circleKindBaseline = 5

// addPart draws a module box for a realized DP, or a dashed box with the DP ID for a gap.
func (l *junctionLayout) addPart(part JunctionPart, col, row int) {
	kind, shown := reqKindDP, part.DP.ID
	if !part.Gap {
		kind, shown = junctionModuleKind, part.Module.ID
	}
	l.nodes = append(l.nodes, graphNode{ID: part.DP.ID, Shape: shapeBox, Col: col, Row: row, Label: part.Label, Dashed: part.Gap, Lines: nodeLines(kind, shown, part.Text, part.Label)})
}

// addArrows draws the junction's contains arrows, plus the order arrows of a chain or the
// feedback arrow of a loop. Other kinds draw no order arrows.
func (l *junctionLayout) addArrows(circle, kind string, parts []string) {
	for _, part := range parts {
		l.addLink(circle, part, junctionRelContains)
	}
	switch kind {
	case junctionChain:
		for i := 0; i+1 < len(parts); i++ {
			l.addLink(parts[i], parts[i+1], junctionRelOrder)
		}
	case junctionLoop:
		if len(parts) > 1 {
			l.addLink(parts[len(parts)-1], parts[0], junctionRelFeedback)
		}
	}
}

func (l *junctionLayout) addLink(from, to, relation string) {
	l.links = append(l.links, graphLink{From: from, To: to, Row: Relation{Relation: relation, Label: labelDerived}})
}

func junctionNodeID(scope string) string {
	return junctionNodePrefix + scope
}
