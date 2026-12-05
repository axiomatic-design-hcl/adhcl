package diagram

import (
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/axiomatic-design-hcl/adhcl/internal/model"
)

// Status words and spacing of the tree drawings.
const (
	treeInactive      = "Inactive"
	treeNotMeasurable = "Not measurable"
	treeBadgeLift     = 6
	compartmentStep   = 14
	compartmentGap    = 8
)

// Titles of the three tree drawings, which name each SVG for assistive technology.
const (
	decompositionTitle = "Decomposition of functional requirements and design parameters"
	moduleTitle        = "Module structure: each composite and the modules it contains"
	measuresTitle      = "Measures tree: each criterion and the criterion it is allocated from"
)

// DecompositionView is the view of diagram D5, one tree part for each branch of the size guard.
type DecompositionView struct {
	Parts []TreePart
}

// HasData reports whether D5 has anything to draw.
func (v DecompositionView) HasData() bool { return len(v.Parts) > 0 }

// ModuleStructureView is the view of diagram D9, one tree part for each branch of the size guard.
type ModuleStructureView struct {
	Parts []TreePart
}

// HasData reports whether D9 has anything to draw.
func (v ModuleStructureView) HasData() bool { return len(v.Parts) > 0 }

// MeasuresView is the view of diagram D13, one tree part for each branch of the size guard.
type MeasuresView struct {
	Parts []TreePart
}

// HasData reports whether D13 has anything to draw.
func (v MeasuresView) HasData() bool { return len(v.Parts) > 0 }

// treeGroup is the IDs of one part of a tree diagram, and the top-level branch that holds them.
type treeGroup struct {
	branch string
	ids    []model.ID
}

// groupsByBranch applies the size guard. A diagram of up to maxDiagramNodes IDs stays in one
// group. A larger one gets one group for each top-level branch, in order of first use. IDs keep
// their order, and each ID is in exactly one group.
func groupsByBranch(ids []model.ID, branch func(model.ID) string) []treeGroup {
	if len(ids) == 0 {
		return nil
	}
	if len(ids) <= maxDiagramNodes {
		return []treeGroup{{ids: ids}}
	}
	var groups []treeGroup
	position := make(map[string]int)
	for _, id := range ids {
		key := branch(id)
		i, seen := position[key]
		if !seen {
			i = len(groups)
			position[key] = i
			groups = append(groups, treeGroup{branch: key})
		}
		groups[i].ids = append(groups[i].ids, id)
	}
	return groups
}

// treeParts splits the IDs of a tree diagram by top-level branch and builds one part per group.
// Each part gets an anchor from the diagram anchor and its position, so that titles stay unique.
// A split part names its branch in its title.
func treeParts(anchor, title string, ids []model.ID, branch func(model.ID) string, build func([]model.ID) TreePart) []TreePart {
	groups := groupsByBranch(ids, branch)
	parts := make([]TreePart, 0, len(groups))
	for i, group := range groups {
		part := build(group.ids)
		part.Anchor = anchor + "-part-" + strconv.Itoa(i+1)
		part.Title = title
		if len(groups) > 1 {
			part.Title += ", under " + branchName(group.branch)
		}
		parts = append(parts, part)
	}
	return parts
}

// treeBoxes draws each entry of a flattened list at its placement. left gives the left edge of a
// box from its ID and depth, and lines gives the text of the box.
func treeBoxes(items []TreeItem, placed map[model.ID]treeBox, left func(model.ID, int) int, lines func(TreeItem) []NodeLine) []TreeBox {
	boxes := make([]TreeBox, 0, len(items))
	for _, item := range items {
		id := model.ID(item.ID)
		at := placed[id]
		boxes = append(boxes, TreeBox{
			ID: item.ID, Number: item.Number, Label: item.Label,
			X: left(id, at.Depth), Y: at.Y, Width: nodeWidth, Height: at.Height,
			Lines: lines(item), Dashed: item.Note != "",
		})
	}
	return boxes
}

// depthColumn places a box in the column of its depth, in a tree that grows to the right.
func depthColumn(_ model.ID, depth int) int { return treeX(depth) }

// itemLines is the text of a box: its numbered ID, then its box text.
func itemLines(item TreeItem) []NodeLine { return boxLines(numbered(item), item.Box) }

// numbered is the ID line of a box, after the hierarchy number when the item has one.
func numbered(item TreeItem) string {
	if item.Number == "" {
		return item.ID
	}
	return item.Number + " " + item.ID
}

// placementsOf maps each key to its placement. Keys and boxes are parallel.
func placementsOf(keys []model.ID, boxes []treeBox) map[model.ID]treeBox {
	placed := make(map[model.ID]treeBox, len(keys))
	for i, key := range keys {
		placed[key] = boxes[i]
	}
	return placed
}

// boxIndex maps each drawn box to its ID, so that lines can find their ends.
func boxIndex(boxes []TreeBox) map[model.ID]TreeBox {
	index := make(map[model.ID]TreeBox, len(boxes))
	for _, box := range boxes {
		index[model.ID(box.ID)] = box
	}
	return index
}

// flattenItems lists every entry in drawing order: each entry, then its subtree.
func flattenItems(items []TreeItem) []TreeItem {
	var flat []TreeItem
	for _, item := range items {
		flat = append(flat, item)
		flat = append(flat, flattenItems(item.Children)...)
	}
	return flat
}

// rightMid and leftMid are the points where a line meets the middle of a box side.
func rightMid(box TreeBox) (int, int) { return box.X + box.Width, box.Y + box.Height/2 }
func leftMid(box TreeBox) (int, int)  { return box.X, box.Y + box.Height/2 }

// decompositionLinks are the links between the FRs and DPs that D5 shows.
type decompositionLinks struct {
	controls    map[model.ID][]model.ID // DP -> the shown FRs it controls
	controllers map[model.ID][]model.ID // FR -> the shown DPs that control it
	childFRs    map[model.ID][]model.ID // active DP -> the FRs whose parent field names it
	frChildren  map[model.ID][]model.ID // FR -> the child FRs below it in the FR column
	dpChildren  map[model.ID][]model.ID // DP -> the DPs below it in the DP column
}

// decompositionRecords lists the FRs of the snapshot and the DPs that control one of them, each in
// authored order. The child FRs of an inactive DP are outside the snapshot, so D5 leaves them out.
func (b *builder) decompositionRecords() (frs, dps []model.ID) {
	for i := range b.core.FRs {
		if id := b.core.FRs[i].ID; b.isActiveFR(id) {
			frs = append(frs, id)
		}
	}
	shown := treeSet(frs)
	for i := range b.core.DPs {
		dp := &b.core.DPs[i]
		if slices.ContainsFunc(dp.Controls, func(ref model.Ref) bool { return shown[ref.Target] }) {
			dps = append(dps, dp.ID)
		}
	}
	return frs, dps
}

// linksOf reads the links of the shown FRs and DPs once for the whole diagram. A child FR belongs
// to the DP that its parent field names, and only an active DP has child FRs.
func (b *builder) linksOf(frs, dps []model.ID) decompositionLinks {
	links := decompositionLinks{
		controls:    make(map[model.ID][]model.ID),
		controllers: make(map[model.ID][]model.ID),
		childFRs:    make(map[model.ID][]model.ID),
		frChildren:  make(map[model.ID][]model.ID),
		dpChildren:  make(map[model.ID][]model.ID),
	}
	for _, fr := range frs {
		if parent := b.frs[fr].Parent; parent != nil && b.isActiveDP(parent.Target) {
			links.childFRs[parent.Target] = append(links.childFRs[parent.Target], fr)
		}
		if parent, ok := b.parentFR[fr]; ok {
			links.frChildren[parent] = append(links.frChildren[parent], fr)
		}
	}
	shown := treeSet(frs)
	for _, dp := range dps {
		for _, ref := range b.dps[dp].Controls {
			if shown[ref.Target] {
				links.controls[dp] = append(links.controls[dp], ref.Target)
				links.controllers[ref.Target] = append(links.controllers[ref.Target], dp)
			}
		}
	}
	for _, dp := range dps {
		links.dpChildren[dp] = links.dpChildrenOf(dp)
	}
	return links
}

// dpChildrenOf lists the DPs that control the child FRs of a DP, without the DP itself.
func (l decompositionLinks) dpChildrenOf(dp model.ID) []model.ID {
	var children []model.ID
	for _, fr := range l.childFRs[dp] {
		for _, other := range l.controllers[fr] {
			if other != dp {
				children = append(children, other)
			}
		}
	}
	return children
}

// decomposition draws the FR tree and the DP tree side by side (D5).
func (b *builder) decomposition() DecompositionView {
	frs, dps := b.decompositionRecords()
	links := b.linksOf(frs, dps)
	parts := treeParts("se-d5", decompositionTitle, slices.Concat(frs, dps), b.topBranch, func(ids []model.ID) TreePart {
		return b.decompositionPart(links, ids)
	})
	return DecompositionView{Parts: parts}
}

// decompositionPart draws one part of D5 and the nested list of the same entries.
func (b *builder) decompositionPart(links decompositionLinks, ids []model.ID) TreePart {
	frs, dps := b.splitFRsAndDPs(ids)
	walk := &decompositionWalk{b: b, links: links, inPart: treeSet(ids), listed: make(map[model.ID]bool)}
	list := walk.roots(frs, dps)
	return TreePart{Drawing: b.decompositionDrawing(links, frs, dps, list), List: list}
}

// splitFRsAndDPs separates the IDs of a part, keeping their order.
func (b *builder) splitFRsAndDPs(ids []model.ID) (frs, dps []model.ID) {
	for _, id := range ids {
		if _, ok := b.frs[id]; ok {
			frs = append(frs, id)
		} else {
			dps = append(dps, id)
		}
	}
	return frs, dps
}

// decompositionWalk nests one part of D5. An FR lists the DPs that control it, and a DP lists
// its child FRs. Each entry is listed once.
type decompositionWalk struct {
	b      *builder
	links  decompositionLinks
	inPart map[model.ID]bool
	listed map[model.ID]bool
}

// roots lists the FRs that no FR of the part is the parent of, then anything not yet listed.
func (w *decompositionWalk) roots(frs, dps []model.ID) []TreeItem {
	var top []model.ID
	for _, fr := range frs {
		if !w.inPart[w.b.parentFR[fr]] {
			top = append(top, fr)
		}
	}
	items := w.items(top, w.frItem)
	items = append(items, w.items(dps, w.dpItem)...)
	return append(items, w.items(frs, w.frItem)...)
}

// items nests each ID of the part that is not yet listed.
func (w *decompositionWalk) items(ids []model.ID, item func(model.ID) TreeItem) []TreeItem {
	var items []TreeItem
	for _, id := range ids {
		if w.inPart[id] && !w.listed[id] {
			items = append(items, item(id))
		}
	}
	return items
}

func (w *decompositionWalk) frItem(fr model.ID) TreeItem {
	w.listed[fr] = true
	item := w.b.frEntry(fr)
	item.Children = w.items(w.links.controllers[fr], w.dpItem)
	return item
}

func (w *decompositionWalk) dpItem(dp model.ID) TreeItem {
	w.listed[dp] = true
	item := w.b.dpEntry(dp)
	item.Children = w.items(w.links.childFRs[dp], w.frItem)
	return item
}

// frEntry is the list entry and box text of one FR.
func (b *builder) frEntry(id model.ID) TreeItem {
	fr := b.frs[id]
	return TreeItem{
		ID: string(id), Ref: b.ref(id), Number: b.numbers[id],
		Text: fr.Statement, Box: fr.Statement, Label: originLabel(fr.Origin),
	}
}

// dpEntry is the list entry of one DP. An inactive DP is boxed with the word Inactive.
func (b *builder) dpEntry(id model.ID) TreeItem {
	dp := b.dps[id]
	item := TreeItem{
		ID: string(id), Ref: b.ref(id), Number: b.numbers[id],
		Text: dp.Responsibility, Box: dp.Responsibility, Label: originLabel(dp.Origin),
	}
	if !b.isActiveDP(id) {
		item.Note = treeInactive
		item.Box = treeInactive
	}
	return item
}

// decompositionDrawing puts the FR tree on the left and the DP tree on the right, mirrored, so that each
// DP sits beside the FRs it controls.
func (b *builder) decompositionDrawing(links decompositionLinks, frs, dps []model.ID, list []TreeItem) TreeDrawing {
	frForest := layoutForest(frs, links.frChildren, uniformHeights(len(frs)))
	dpForest := layoutForest(dps, links.dpChildren, uniformHeights(len(dps)))
	placed := placementsOf(frs, frForest.Boxes)
	maps.Copy(placed, placementsOf(dps, dpForest.Boxes))
	cols := max(treeColumns(frForest), treeColumns(dpForest))
	dpBlock := blockWidth(cols) + columnStep
	boxes := treeBoxes(flattenItems(list), placed, b.decompositionColumn(cols, dpBlock), itemLines)
	edges, badges := b.zigzag(links, dps, boxIndex(boxes))
	return TreeDrawing{
		Width:  dpBlock + blockWidth(cols),
		Height: max(frForest.Bottom, dpForest.Bottom) + treeMargin,
		Boxes:  boxes,
		Edges:  edges,
		Badges: badges,
	}
}

// decompositionColumn gives the left edge of an FR box, which grows right from the left block, and of
// a DP box, which grows left from the right block so that DP roots sit at the far right.
func (b *builder) decompositionColumn(cols, dpBlock int) func(model.ID, int) int {
	return func(id model.ID, depth int) int {
		if _, isFR := b.frs[id]; isFR {
			return treeX(depth)
		}
		return dpBlock + treeX(cols-1-depth)
	}
}

// zigzag draws, for each DP, a thin line to each FR it controls, and a curved arrow to each of its
// child FRs, with a badge that gives the classification of that child set. An end outside the part
// has no box, so its line is left out.
func (b *builder) zigzag(links decompositionLinks, dps []model.ID, boxes map[model.ID]TreeBox) ([]TreeEdge, []TreeBadge) {
	var edges []TreeEdge
	var badges []TreeBadge
	for _, dp := range dps {
		for _, fr := range presentIDs(links.controls[dp], boxes) {
			edges = append(edges, b.controlLine(dp, fr, boxes))
		}
		children := presentIDs(links.childFRs[dp], boxes)
		for _, child := range children {
			edges = append(edges, b.childArrow(dp, child, boxes))
		}
		if badge, ok := b.childSetBadge(dp, children, boxes); ok {
			badges = append(badges, badge)
		}
	}
	return edges, badges
}

// presentIDs keeps the IDs that have a box in the drawing, in their order.
func presentIDs(ids []model.ID, boxes map[model.ID]TreeBox) []model.ID {
	var present []model.ID
	for _, id := range ids {
		if _, ok := boxes[id]; ok {
			present = append(present, id)
		}
	}
	return present
}

// controlLine is the thin line from an FR to a DP that controls it.
func (b *builder) controlLine(dp, fr model.ID, boxes map[model.ID]TreeBox) TreeEdge {
	x1, y1 := rightMid(boxes[fr])
	x2, y2 := leftMid(boxes[dp])
	return TreeEdge{From: string(fr), To: string(dp), Path: elbowPath(x1, y1, x2, y2), Label: originLabel(b.dps[dp].Origin)}
}

// childArrow is the curved arrow from a DP to one child FR. Its tip touches the FR and points left.
func (b *builder) childArrow(dp, child model.ID, boxes map[model.ID]TreeBox) TreeEdge {
	x1, y1 := leftMid(boxes[dp])
	x2, y2 := rightMid(boxes[child])
	return TreeEdge{
		From: string(dp), To: string(child),
		Path: curvePath(x1, y1, x2, y2), Arrow: arrowPoints(x2, y2, -1),
		Label: originLabel(b.frs[child].Origin),
	}
}

// childSetBadge puts the classification of a DP's child set on the midpoint of its first arrow.
// A DP without drawn children, or without an assessed classification, has no badge.
func (b *builder) childSetBadge(dp model.ID, children []model.ID, boxes map[model.ID]TreeBox) (TreeBadge, bool) {
	scope := b.scopes[dp]
	if len(children) == 0 || scope == nil || scope.Classification == "" {
		return TreeBadge{}, false
	}
	x1, y1 := leftMid(boxes[dp])
	x2, y2 := rightMid(boxes[children[0]])
	return TreeBadge{X: (x1 + x2) / 2, Y: (y1+y2)/2 - treeBadgeLift, Text: string(scope.Classification)}, true
}

// treeRoot follows parent links to the top of a containment tree. A cycle stops at the
// first module that repeats.
func treeRoot(parentOf map[model.ID]model.ID, id model.ID) model.ID {
	seen := map[model.ID]bool{id: true}
	for {
		parent, ok := parentOf[id]
		if !ok || seen[parent] {
			return id
		}
		seen[parent] = true
		id = parent
	}
}

// moduleTree holds the modules in authored order and the composition lines between them.
type moduleTree struct {
	ids      []model.ID
	modules  map[model.ID]*model.Module
	lines    []compositionLine
	parentOf map[model.ID]model.ID
	children map[model.ID][]model.ID
	seen     map[compositionKey]bool
}

// compositionLine is one line from a composite to a module it contains. Label is the origin
// of the record that states the containment.
type compositionLine struct {
	parent, child model.ID
	label         string
}

type compositionKey struct{ parent, child model.ID }

// containment reads the containment links: a module's contains list, and its within reference.
func (b *builder) containment() *moduleTree {
	t := &moduleTree{
		modules:  make(map[model.ID]*model.Module),
		parentOf: make(map[model.ID]model.ID),
		children: make(map[model.ID][]model.ID),
		seen:     make(map[compositionKey]bool),
	}
	for i := range b.core.Modules {
		m := &b.core.Modules[i]
		t.modules[m.ID] = m
		t.ids = append(t.ids, m.ID)
	}
	for i := range b.core.Modules {
		m := &b.core.Modules[i]
		for _, child := range m.Contains.Items {
			t.add(m.ID, child.Target, originLabel(m.Origin))
		}
		if m.Within != nil {
			t.add(m.Within.Target, m.ID, originLabel(m.Origin))
		}
	}
	return t
}

// add records that a composite contains a module, once per pair. The first composite that
// contains a module places it in the tree.
func (t *moduleTree) add(parent, child model.ID, label string) {
	key := compositionKey{parent: parent, child: child}
	if t.modules[parent] == nil || t.modules[child] == nil || t.seen[key] {
		return
	}
	t.seen[key] = true
	t.lines = append(t.lines, compositionLine{parent: parent, child: child, label: label})
	if _, placed := t.parentOf[child]; !placed {
		t.parentOf[child] = parent
		t.children[parent] = append(t.children[parent], child)
	}
}

// root is the top module of the containment tree that holds a module.
func (t *moduleTree) root(id model.ID) string { return string(treeRoot(t.parentOf, id)) }

// moduleStructure draws the containment tree of the modules (D9).
func (b *builder) moduleStructure() ModuleStructureView {
	tree := b.containment()
	parts := treeParts("se-d9", moduleTitle, tree.ids, tree.root, func(ids []model.ID) TreePart {
		return b.modulePart(tree, ids)
	})
	return ModuleStructureView{Parts: parts}
}

// moduleView is one module of D9: its list entry, and the lines and height of its box.
type moduleView struct {
	entry  TreeItem
	lines  []NodeLine
	height int
}

// modulePart draws one part of D9 and its nested list. Each module is a box of compartments, and
// each composite has a composition line to each module it contains.
func (b *builder) modulePart(tree *moduleTree, ids []model.ID) TreePart {
	views := make(map[model.ID]moduleView, len(ids))
	heights := make([]int, len(ids))
	for i, id := range ids {
		views[id] = b.moduleView(tree.modules[id])
		heights[i] = views[id].height
	}
	forest := layoutForest(ids, tree.children, heights)
	list := nestedItems(forest.Shape, func(i int) TreeItem { return views[ids[i]].entry })
	boxes := treeBoxes(flattenItems(list), placementsOf(ids, forest.Boxes), depthColumn, func(item TreeItem) []NodeLine {
		return views[model.ID(item.ID)].lines
	})
	return TreePart{
		Drawing: TreeDrawing{
			Width:  blockWidth(treeColumns(forest)),
			Height: forest.Bottom + treeMargin,
			Boxes:  boxes,
			Edges:  tree.compositionEdges(boxIndex(boxes)),
		},
		List: list,
	}
}

// moduleView builds the list entry and the box of one module.
func (b *builder) moduleView(m *model.Module) moduleView {
	id := string(m.ID)
	details := b.moduleDetails(m)
	lines, height := moduleCardLines(id, details)
	return moduleView{
		entry:  TreeItem{ID: id, Ref: b.ref(m.ID), Label: originLabel(m.Origin), Details: details},
		lines:  lines,
		height: height,
	}
}

// moduleDetails lists the compartments of a module box in the order that the diagram shows them.
func (b *builder) moduleDetails(m *model.Module) []TreeDetail {
	return []TreeDetail{
		{Name: "Realizes", Refs: b.modelRefs(m.Realizes.Items)},
		{Name: "Owns state", Refs: b.modelRefs(m.OwnsState.Items)},
		{Name: "Inputs", Values: m.Inputs.Items},
		{Name: "Outputs", Values: m.Outputs.Items},
		{Name: "Invariants", Values: m.Invariants.Items},
		{Name: "Failure behavior", Values: singleValue(m.FailureBehavior)},
		{Name: "Acceptance checks", Refs: b.modelRefs(m.AcceptanceChecks.Items)},
	}
}

// singleValue is the one value of an optional text field, or none when the field is missing.
func singleValue(p *string) []string {
	if s := text(p); s != "" {
		return []string{s}
	}
	return nil
}

// moduleCardLines lays out the module ID, then each compartment as a name line and its value
// lines. It returns the lines and the height of the box.
func moduleCardLines(id string, details []TreeDetail) ([]NodeLine, int) {
	lines := boxLines(id, "")
	dy := lines[len(lines)-1].DY + textLineGap
	for _, detail := range details {
		lines = append(lines, NodeLine{Text: detail.Name, DY: dy})
		dy += compartmentStep
		for _, line := range compartmentValue(detail) {
			lines = append(lines, NodeLine{Text: line, DY: dy})
			dy += compartmentStep
		}
		dy += compartmentGap
	}
	return lines, dy
}

// compartmentValue wraps the value of a compartment to the box. An empty compartment shows the gap label.
func compartmentValue(detail TreeDetail) []string {
	if detail.Empty() {
		return []string{labelGap}
	}
	parts := make([]string, 0, len(detail.Refs)+len(detail.Values))
	for _, ref := range detail.Refs {
		parts = append(parts, ref.ID)
	}
	parts = append(parts, detail.Values...)
	first, second := wrap(strings.Join(parts, "; "))
	var lines []string
	for _, line := range []string{first, second} {
		if line != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

// compositionEdges draws one line from each composite to each module it contains. A filled
// diamond marks the composite end.
func (t *moduleTree) compositionEdges(boxes map[model.ID]TreeBox) []TreeEdge {
	var edges []TreeEdge
	for _, line := range t.lines {
		parent, parentOK := boxes[line.parent]
		child, childOK := boxes[line.child]
		if !parentOK || !childOK {
			continue
		}
		x1, y1 := rightMid(parent)
		x2, y2 := leftMid(child)
		edges = append(edges, TreeEdge{
			From: string(line.parent), To: string(line.child),
			Path: elbowPath(x1, y1, x2, y2), Arrow: diamondPoints(x1, y1), Label: line.label,
		})
	}
	return edges
}

// measures draws the measures tree of the criteria (D13).
func (b *builder) measures() MeasuresView {
	criteria, ids := b.criterionRecords()
	parts := treeParts("se-d13", measuresTitle, ids, b.topBranch, func(group []model.ID) TreePart {
		return b.measurePart(criteria, group)
	})
	return MeasuresView{Parts: parts}
}

// criterionRecords indexes every criterion by ID, and lists the IDs in authored order.
func (b *builder) criterionRecords() (map[model.ID]*model.Criterion, []model.ID) {
	records := make(map[model.ID]*model.Criterion)
	var ids []model.ID
	for i := range b.core.FRs {
		fr := &b.core.FRs[i]
		for j := range fr.Criteria {
			c := &fr.Criteria[j]
			records[c.ID] = c
			ids = append(ids, c.ID)
		}
	}
	return records, ids
}

// measurePart draws one part of D13 and its nested list. Each allocation line runs from the
// criterion it is allocated from to the criterion that is allocated.
func (b *builder) measurePart(criteria map[model.ID]*model.Criterion, ids []model.ID) TreePart {
	forest := layoutForest(ids, allocationChildren(criteria, ids), uniformHeights(len(ids)))
	list := nestedItems(forest.Shape, func(i int) TreeItem { return b.measureEntry(ids[i], criteria[ids[i]]) })
	boxes := treeBoxes(flattenItems(list), placementsOf(ids, forest.Boxes), depthColumn, itemLines)
	return TreePart{
		Drawing: TreeDrawing{
			Width:  blockWidth(treeColumns(forest)),
			Height: forest.Bottom + treeMargin,
			Boxes:  boxes,
			Edges:  allocationEdges(criteria, ids, boxIndex(boxes)),
		},
		List: list,
	}
}

// allocationChildren maps each criterion to the criteria in ids that are allocated from it.
func allocationChildren(criteria map[model.ID]*model.Criterion, ids []model.ID) map[model.ID][]model.ID {
	children := make(map[model.ID][]model.ID)
	for _, id := range ids {
		if from := criteria[id].AllocatedFrom; from != nil {
			children[from.Target] = append(children[from.Target], id)
		}
	}
	return children
}

// allocationEdges draws one arrow from each criterion to each criterion allocated from it.
func allocationEdges(criteria map[model.ID]*model.Criterion, ids []model.ID, boxes map[model.ID]TreeBox) []TreeEdge {
	var edges []TreeEdge
	for _, id := range ids {
		c := criteria[id]
		if c.AllocatedFrom == nil {
			continue
		}
		from := c.AllocatedFrom.Target
		parent, parentOK := boxes[from]
		child, childOK := boxes[id]
		if !parentOK || !childOK {
			continue
		}
		x1, y1 := rightMid(parent)
		x2, y2 := leftMid(child)
		edges = append(edges, TreeEdge{
			From: string(from), To: string(id),
			Path: elbowPath(x1, y1, x2, y2), Arrow: arrowPoints(x2, y2, 1), Label: originLabel(c.Origin),
		})
	}
	return edges
}

// measureEntry is the list entry and box of one criterion. A criterion without a metric, an
// operator, and a value shows its statement, and its box carries the Not measurable tag.
func (b *builder) measureEntry(id model.ID, c *model.Criterion) TreeItem {
	item := TreeItem{
		ID: string(id), Ref: b.ref(id), Label: originLabel(c.Origin),
		Text: criterionPredicate(c), Details: b.measureDetails(id, c),
	}
	item.Box = item.Text
	if item.Text == "" {
		item.Text = text(c.Statement)
		item.Note = treeNotMeasurable
		item.Box = treeNotMeasurable + ": " + item.Text
	}
	return item
}

// measureDetails lists the FR that holds a criterion, and the links that it has.
func (b *builder) measureDetails(id model.ID, c *model.Criterion) []TreeDetail {
	details := []TreeDetail{{Name: "Functional requirement", Refs: []Ref{b.ref(b.criterionFR[id])}}}
	if c.Under != nil {
		details = append(details, TreeDetail{Name: "Under", Refs: []Ref{b.ref(c.Under.Target)}})
	}
	if c.AllocatedFrom != nil {
		details = append(details, TreeDetail{Name: "Allocated from", Refs: []Ref{b.ref(c.AllocatedFrom.Target)}})
	}
	return details
}
