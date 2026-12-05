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

// JunctionDiagramView is the module junction drawing, split by top-level branch when
// large, with one row per scope.
type JunctionDiagramView struct {
	Drawings []GraphDrawing
	Scopes   []JunctionScope
}

// HasData reports whether there is any scope to draw.
func (v JunctionDiagramView) HasData() bool {
	return len(v.Scopes) > 0
}

// JunctionScope is the engineering tab's junction row of one scope, with the active DPs
// of the scope in design order.
type JunctionScope struct {
	JunctionRow
	Parts []JunctionPart
}

// JunctionPart is one active DP in a scope: a nested scope, the modules that realize
// it, or a gap when no module does.
type JunctionPart struct {
	DP      Ref
	Modules []Ref
	Nested  Ref
	Text    string
	Label   string
}

// Gap reports whether the part is a DP that no module realizes.
func (p JunctionPart) Gap() bool {
	return p.Nested.ID == "" && len(p.Modules) == 0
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
	junctionChain       = "C"
	junctionLoop        = "F"
	junctionModuleKind  = "Module"
	junctionModulesKind = "Modules"
	junctionNodePrefix  = "junction:"
	junctionRelContains = "contains"
	junctionRelOrder    = "order"
	junctionRelFeedback = "feedback"
)

// treeFR is one FR in a requirement tree, with the FR whose DP allocates it and the
// top-level branch it belongs to. The root FR is branch 0.
type treeFR struct {
	ID     model.ID
	Parent model.ID
	Depth  int
	Branch int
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

// reqDiagram collects the nodes and links of one requirement tree. Branch is the
// top-level branch of the FR being drawn; it tags every node and link for the size guard.
type reqDiagram struct {
	b      *builder
	lanes  reqLanes
	known  map[model.ID]bool // FRs and criteria in this tree
	branch int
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
		d.branch = fr.Branch
		d.addFR(fr)
	}
	return RequirementDiagram{Root: b.ref(root), Parts: requirementParts(root, d.nodes, d.links)}
}

// requirementTree lists the FRs under root breadth first, each once. Each child of root
// starts a branch, and deeper FRs keep the branch of their parent.
func (b *builder) requirementTree(root model.ID) []treeFR {
	seen := map[model.ID]bool{root: true}
	queue := []treeFR{{ID: root}}
	branches := 0
	for i := 0; i < len(queue); i++ { // the queue grows while it is walked
		fr := queue[i]
		for _, child := range b.requirementChildren(fr.ID) {
			if seen[child] {
				continue
			}
			seen[child] = true
			branch := fr.Branch
			if fr.Depth == 0 {
				branches++
				branch = branches
			}
			queue = append(queue, treeFR{ID: child, Parent: fr.ID, Depth: fr.Depth + 1, Branch: branch})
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
		stackRows(part.Nodes)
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
	label := originLabel(rec.Origin)
	d.addNode(recordBox(rec.Header, reqKindFR, rec.Statement, reqFirstFRLane+fr.Depth))
	d.addTraces(rec, d.b.needs[fr.ID])
	d.addBoundedBy(fr.ID, rec.BoundedBy, label)
	d.addParentLink(fr, rec.Parent, label)
	d.addCriteria(fr.ID, rec.Criteria)
	d.addSatisfiers(fr.ID)
}

// addTraces links fr to each need it traces to. A need that fr inherits is Derived and
// points at the FR; a need that fr names points at its entry in the need field.
func (d *reqDiagram) addTraces(fr *model.FR, trace assessment.NeedTrace) {
	for _, need := range trace.Needs {
		label, loc := labelDerived, location(fr.Range)
		if !trace.Inherited() {
			ref, _ := refAt(fr.Need.Items, need)
			label, loc = originLabel(fr.Origin), location(ref.Range)
		}
		d.addNeed(need)
		d.link(fr.ID, need, d.b.relationRow(fr.ID, need, reqRelTrace, label, loc))
	}
}

func (d *reqDiagram) addNeed(id model.ID) {
	rec := d.b.needRecord(id)
	d.addNode(recordBox(rec.Header, reqKindNeed, rec.Statement, reqLaneNeeds))
}

// addBoundedBy links each constraint in refs to target. Label is the label of the
// record that declares the bounded_by field.
func (d *reqDiagram) addBoundedBy(target model.ID, refs []model.Ref, label string) {
	for _, ref := range refs {
		d.addConstraint(ref.Target)
		d.link(ref.Target, target, d.b.relationRow(ref.Target, target, reqRelBounded, label, location(ref.Range)))
	}
}

func (d *reqDiagram) addConstraint(id model.ID) {
	rec := d.b.constraintRecord(id)
	d.addNode(recordBox(rec.Header, reqKindConstraint, rec.Statement, reqLaneNeeds))
}

// addParentLink links a child FR to the FR whose DP allocates it. Label is the label of
// the child FR, which declares the parent field.
func (d *reqDiagram) addParentLink(fr treeFR, parent *model.Ref, label string) {
	if fr.Parent == "" {
		return
	}
	loc := ""
	if parent != nil {
		loc = location(parent.Range)
	}
	d.link(fr.ID, fr.Parent, d.b.relationRow(fr.ID, fr.Parent, reqRelDerive, label, loc))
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
	d.addNode(recordBox(c.Header, reqKindCriterion, criterionText(c), d.lanes.criteria))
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
		d.addNode(recordBox(d.b.criterionHeader(target), reqKindCriterion, reqOutsideText, d.lanes.criteria))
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
		d.addNode(recordBox(s.Header, reqKindScenario, text(s.Description), d.lanes.scenarios))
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
	node := recordBox(dp.Header, kind, dp.Responsibility, d.lanes.dps)
	node.Dashed = dashed
	if d.addNode(node) {
		d.addBoundedBy(dp.ID, dp.BoundedBy, originLabel(dp.Origin))
	}
}

// addGap draws a dashed stub for a record the source does not have, linked to target.
func (d *reqDiagram) addGap(relation string, target model.ID, kind, text string, col int) {
	stub := stubID(relation, target)
	d.addNode(graphNode{ID: string(stub), Shape: shapeBox, Col: col, Label: labelGap, Dashed: true, Lines: nodeLines(kind, "", text, labelGap)})
	d.link(stub, target, d.b.relationRow("", target, relation, labelGap, ""))
}

// addNode adds a node in the current branch unless one with its ID is already placed.
// It reports whether it added one.
func (d *reqDiagram) addNode(n graphNode) bool {
	if d.placed[n.ID] {
		return false
	}
	d.placed[n.ID] = true
	n.Branch = d.branch
	d.nodes = append(d.nodes, n)
	return true
}

func (d *reqDiagram) link(from, to model.ID, row Relation) {
	d.links = append(d.links, graphLink{From: string(from), To: string(to), Row: row, Branch: d.branch})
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

// criterionHeader finds the header of a criterion through the FR that holds it.
func (b *builder) criterionHeader(id model.ID) model.Header {
	if fr := b.frs[b.criterionFR[id]]; fr != nil {
		for _, c := range fr.Criteria {
			if c.ID == id {
				return c.Header
			}
		}
	}
	return model.Header{ID: id}
}

// recordBox is a box for a record: its kind, its ID, its text, where it was declared, and
// the sources it cites as hover text.
func recordBox(h model.Header, kind, text string, col int) graphNode {
	label := originLabel(h.Origin)
	return graphNode{ID: string(h.ID), Shape: shapeBox, Col: col, Label: label, Note: citesNote(h.Cites), Lines: nodeLines(kind, string(h.ID), text, label)}
}

// citesNote lists the sources that a record cites, or nothing when it cites none.
func citesNote(cites []model.Ref) string {
	if len(cites) == 0 {
		return ""
	}
	ids := make([]string, len(cites))
	for i, c := range cites {
		ids[i] = string(c.Target)
	}
	return "Cites " + strings.Join(ids, ", ")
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

// criterionText is the statement of a criterion, otherwise its metric, operator, and
// target, otherwise its metric alone.
func criterionText(c model.Criterion) string {
	if c.Statement != nil {
		return *c.Statement
	}
	if predicate := criterionPredicate(&c); predicate != "" {
		return predicate
	}
	return text(c.Metric)
}

// junctionDiagram draws the engineering tab's junction rows, so the two cannot disagree.
func (b *builder) junctionDiagram() JunctionDiagramView {
	var scopes []JunctionScope
	for _, row := range b.junctions() {
		scopes = append(scopes, b.junctionScope(row))
	}
	if len(scopes) == 0 {
		return JunctionDiagramView{}
	}
	return JunctionDiagramView{Drawings: junctionDrawings(scopes), Scopes: scopes}
}

// junctionScope adds the active DPs of a scope, in design order, to its junction row.
func (b *builder) junctionScope(row JunctionRow) JunctionScope {
	_, dps := designOrder(b.scopes[model.ID(row.ScopeID)])
	return JunctionScope{JunctionRow: row, Parts: b.junctionParts(dps)}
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

// junctionPart is a nested scope when the DP has its own scope, otherwise the modules
// that realize it, otherwise a gap.
func (b *builder) junctionPart(dp model.ID) JunctionPart {
	part := JunctionPart{DP: b.ref(dp), Text: b.dps[dp].Responsibility}
	if b.scopes[dp] != nil {
		part.Nested = b.ref(dp)
		return part
	}
	for _, m := range b.core.Modules {
		if containsRef(m.Realizes.Items, dp) {
			part.Modules = append(part.Modules, b.ref(m.ID))
			if part.Label == "" {
				part.Label = originLabel(m.Origin)
			}
		}
	}
	if part.Gap() {
		part.Label = labelGap
	}
	return part
}

// junctionLayout places scope junctions and their parts on a grid, one column per leaf
// part. When expand is false, a nested scope is drawn as its junction alone.
type junctionLayout struct {
	scopes map[string]JunctionScope
	expand bool
	cursor int
	nodes  []graphNode
	links  []graphLink
}

// junctionPlan is one drawing: a scope, drawn with or without its nested scopes.
type junctionPlan struct {
	scope  JunctionScope
	expand bool
}

// junctionDrawings draws each top-level scope with all the scopes nested in it.
func junctionDrawings(scopes []JunctionScope) []GraphDrawing {
	index, nested := indexScopes(scopes)
	var plans []junctionPlan
	for _, s := range scopes {
		if !nested[s.Scope.ID] {
			plans = append(plans, junctionPlans(index, s)...)
		}
	}
	drawings := make([]GraphDrawing, 0, len(plans))
	for i, plan := range plans {
		l := &junctionLayout{scopes: index, expand: plan.expand}
		l.placeScope(plan.scope, 0)
		drawings = append(drawings, layoutGraph(fmt.Sprintf("se-d14-%d", i+1), junctionTitle(plan.scope, i, len(plans)), l.nodes, l.links))
	}
	return drawings
}

// indexScopes maps each scope ID to its scope, and marks the scopes nested in another.
func indexScopes(scopes []JunctionScope) (index map[string]JunctionScope, nested map[string]bool) {
	index, nested = map[string]JunctionScope{}, map[string]bool{}
	for _, s := range scopes {
		index[s.Scope.ID] = s
		for _, p := range s.Parts {
			if p.Nested.ID != "" {
				nested[p.Nested.ID] = true
			}
		}
	}
	return index, nested
}

// junctionPlans is the size guard of the junction diagram. A scope tree that fits is one
// drawing. A larger tree is drawn with its nested scopes folded to their junctions, and
// each nested scope follows in drawings of its own, so no node or arrow is lost.
func junctionPlans(index map[string]JunctionScope, scope JunctionScope) []junctionPlan {
	if junctionNodeCount(index, scope) <= maxDiagramNodes {
		return []junctionPlan{{scope: scope, expand: true}}
	}
	plans := []junctionPlan{{scope: scope}}
	for _, part := range scope.Parts {
		if part.Nested.ID != "" {
			plans = append(plans, junctionPlans(index, index[part.Nested.ID])...)
		}
	}
	return plans
}

// junctionNodeCount counts the junctions and boxes of a scope and every scope in it.
func junctionNodeCount(index map[string]JunctionScope, scope JunctionScope) int {
	count := 1
	for _, part := range scope.Parts {
		if part.Nested.ID != "" {
			count += junctionNodeCount(index, index[part.Nested.ID])
		} else {
			count++
		}
	}
	return count
}

func junctionTitle(scope JunctionScope, drawing, drawings int) string {
	if drawings == 1 {
		return "Module junctions"
	}
	return fmt.Sprintf("Module junctions under %s, part %d of %d", scope.Scope.ID, drawing+1, drawings)
}

// placeScope draws a scope's junction on row, centred over the parts that it places on
// the row below, and the arrows between them.
func (l *junctionLayout) placeScope(scope JunctionScope, row int) {
	first := l.cursor
	var parts []string
	for _, part := range scope.Parts {
		parts = append(parts, l.placePart(part, row+1))
	}
	if len(parts) == 0 {
		l.nextColumn() // a scope with no active DP still needs a column for its junction
	}
	l.addCircle(scope, row, (first+l.cursor-1)/2)
	l.addArrows(junctionNodeID(scope.Scope.ID), scope.Junction, parts)
}

// placePart draws one part on row and returns its node ID.
func (l *junctionLayout) placePart(part JunctionPart, row int) string {
	if part.Nested.ID == "" {
		l.addPart(part, l.nextColumn(), row)
		return part.DP.ID
	}
	nested := l.scopes[part.Nested.ID]
	if l.expand {
		l.placeScope(nested, row)
	} else {
		l.addCircle(nested, row, l.nextColumn())
	}
	return junctionNodeID(part.Nested.ID)
}

func (l *junctionLayout) nextColumn() int {
	col := l.cursor
	l.cursor++
	return col
}

// circleKindBaseline moves the junction letter down so that it sits in the middle of the circle.
const circleKindBaseline = 5

func (l *junctionLayout) addCircle(scope JunctionScope, row, col int) {
	lines := []NodeLine{
		{Text: scope.Junction, DY: circleRadius + circleKindBaseline},
		{Text: scope.Scope.ID, ID: true, DY: circleLineDY},
	}
	l.nodes = append(l.nodes, graphNode{ID: junctionNodeID(scope.Scope.ID), Shape: shapeCircle, Col: col, Row: row, Label: labelDerived, Note: scope.Meaning, Lines: lines})
}

// addPart draws the module box of a realized DP, or a dashed box with the DP ID for a
// gap. A DP that several modules realize shows its ID and the module IDs.
func (l *junctionLayout) addPart(part JunctionPart, col, row int) {
	kind, shown, text := reqKindDP, part.DP.ID, part.Text
	switch {
	case len(part.Modules) == 1:
		kind, shown = junctionModuleKind, part.Modules[0].ID
	case len(part.Modules) > 1:
		kind, text = junctionModulesKind, joinRefIDs(part.Modules)
	}
	l.nodes = append(l.nodes, graphNode{ID: part.DP.ID, Shape: shapeBox, Col: col, Row: row, Label: part.Label, Dashed: part.Gap(), Lines: nodeLines(kind, shown, text, part.Label)})
}

func joinRefIDs(refs []Ref) string {
	ids := make([]string, len(refs))
	for i, r := range refs {
		ids[i] = r.ID
	}
	return strings.Join(ids, ", ")
}

// addArrows draws the junction's contains arrows, plus the order arrows of a chain or the
// feedback arrow of a loop. Other kinds draw no order arrows.
func (l *junctionLayout) addArrows(circle, kind string, parts []string) {
	for _, part := range parts {
		l.addLink(circle, part, junctionRelContains)
	}
	switch kind {
	case junctionChain:
		for i := range len(parts) - 1 {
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
