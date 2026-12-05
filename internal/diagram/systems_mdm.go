package diagram

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/axiomatic-design-hcl/adhcl/internal/assessment"
	"github.com/axiomatic-design-hcl/adhcl/internal/model"
)

// MDMView is the multi-domain matrix (D3): block counts and one block per domain pair.
type MDMView struct {
	Summary []GridMatrix
	Blocks  []MDMBlock
}

// MDMBlock is one domain-by-domain block of the multi-domain matrix.
type MDMBlock struct {
	Row, Column string
	Field       string // the spec field that fills the block
	Legend      string // the meaning of each symbol of the block
	Anchor      string
	Marks       int
	Empty       bool
	Parts       []GridMatrix
}

// HasData reports whether the multi-domain matrix has a summary to show.
func (v MDMView) HasData() bool { return len(v.Summary) > 0 }

// Grids returns the summary and the detail grids of every block.
func (v MDMView) Grids() []GridMatrix {
	grids := slices.Clone(v.Summary)
	for _, block := range v.Blocks {
		grids = append(grids, block.Parts...)
	}
	return grids
}

// mdmDomains lists the domains of the multi-domain matrix in reading order.
var mdmDomains = []string{"Need", "FR", "DP", "PV", "Module", "State", "Scenario"}

// mdmSpec describes one domain-by-domain block and how to decide each of its cells.
type mdmSpec struct {
	row, column string
	field       string
	legend      string
	rowIDs      []model.ID
	columnIDs   []model.ID
	cell        func(row, column model.ID) (GridCell, bool)
}

func (b *builder) mdm() MDMView {
	master := b.masterResult()
	if master == nil {
		return MDMView{}
	}
	var view MDMView
	for _, spec := range b.mdmSpecs(master) {
		view.Blocks = append(view.Blocks, b.mdmBlock(spec))
	}
	view.Summary = mdmSummary(view.Blocks)
	return view
}

// mdmSpecs lists the nine domain-pair blocks in reading order.
func (b *builder) mdmSpecs(master *assessment.ScopeResult) []mdmSpec {
	frs, _ := designOrder(master)
	dps := b.activeMasterDPs(master)
	modules := indexByID(b.core.Modules, func(m model.Module) model.ID { return m.ID })
	return []mdmSpec{
		b.needSpec(frs),
		b.frDPSpec(master, frs, dps),
		b.dpInfluenceSpec(b.pairMaster(master)),
		b.pvSpec(dps),
		b.moduleSpec(dps, modules),
		b.dpStateSpec(dps),
		b.moduleLinkSpec(modules),
		b.moduleStateSpec(modules),
		b.scenarioSpec(frs),
	}
}

func (b *builder) needSpec(frs []model.ID) mdmSpec {
	return mdmSpec{
		row: "Need", column: "FR", field: "fr.need",
		legend:    "X: the FR serves the need. A need that the FR inherits from its parent is Derived.",
		rowIDs:    b.needIDs(),
		columnIDs: frs,
		cell:      b.needTraceCell,
	}
}

// frDPSpec is the master matrix, D1.
func (b *builder) frDPSpec(master *assessment.ScopeResult, frs, dps []model.ID) mdmSpec {
	return mdmSpec{
		row: "FR", column: "DP", field: "influence, cells",
		legend:    "X: the DP has a material effect on the FR. 0: no effect. ?: unknown. This block is the master matrix.",
		rowIDs:    frs,
		columnIDs: dps,
		cell: func(fr, dp model.ID) (GridCell, bool) {
			cell, _ := b.matrixCell(master, fr, dp)
			return cell, isMarked(cell)
		},
	}
}

// dpInfluenceSpec is the design structure matrix, D2.
func (b *builder) dpInfluenceSpec(master pairedMaster) mdmSpec {
	dps := b.pairedDPs(master)
	return mdmSpec{
		row: "DP", column: "DP", field: "influence, cells, dp.controls",
		legend:    "X: the column DP affects the FR of the row DP. 0: no effect. ?: unknown. This block is the design structure matrix.",
		rowIDs:    dps,
		columnIDs: dps,
		cell: func(dp, by model.ID) (GridCell, bool) {
			if dp == by {
				return diagonalCell(), false
			}
			cell := b.dpInfluenceCell(master, dp, by)
			return cell, isMarked(cell)
		},
	}
}

func (b *builder) pvSpec(dps []model.ID) mdmSpec {
	pvs := indexByID(b.core.PVs, func(p model.PV) model.ID { return p.ID })
	return mdmSpec{
		row: "DP", column: "PV", field: "pv.realizes",
		legend:    "R: the PV realizes the DP.",
		rowIDs:    dps,
		columnIDs: b.pvIDs(),
		cell: func(dp, pv model.ID) (GridCell, bool) {
			return symbolCell(labelSource, symbolLink{containsRef(pvs[pv].Realizes, dp), symbolRealizes})
		},
	}
}

func (b *builder) moduleSpec(dps []model.ID, modules map[model.ID]model.Module) mdmSpec {
	return mdmSpec{
		row: "DP", column: "Module", field: "module.realizes",
		legend:    "R: the module realizes the DP.",
		rowIDs:    dps,
		columnIDs: b.moduleIDs(),
		cell: func(dp, module model.ID) (GridCell, bool) {
			return symbolCell(labelSource, symbolLink{containsRef(modules[module].Realizes.Items, dp), symbolRealizes})
		},
	}
}

func (b *builder) dpStateSpec(dps []model.ID) mdmSpec {
	records := indexByID(b.core.DPs, func(dp model.DP) model.ID { return dp.ID })
	return mdmSpec{
		row: "DP", column: "State", field: "dp.owns_state, dp.reads_state",
		legend:    "O: the DP owns the state. R: the DP reads the state. ?: the DP does not declare owns_state.",
		rowIDs:    dps,
		columnIDs: b.stateIDs(),
		cell: func(dp, state model.ID) (GridCell, bool) {
			return dpStateAccess(records[dp]).cell(state)
		},
	}
}

func (b *builder) moduleLinkSpec(modules map[model.ID]model.Module) mdmSpec {
	ids := b.moduleIDs()
	return mdmSpec{
		row: "Module", column: "Module", field: "module.dependencies, module.contains",
		legend:    "D: the row module depends on the column module. C: the row module contains it. ?: the row module does not declare dependencies.",
		rowIDs:    ids,
		columnIDs: ids,
		cell: func(from, to model.ID) (GridCell, bool) {
			return moduleLinkCell(modules[from], to)
		},
	}
}

// moduleLinkCell marks a declared dependency or containment. Without a dependencies
// field, the absence of a dependency is unknown.
func moduleLinkCell(from model.Module, to model.ID) (GridCell, bool) {
	if from.ID == to {
		return diagonalCell(), false
	}
	cell, marked := symbolCell(labelSource,
		symbolLink{containsRef(from.Dependencies.Items, to), symbolDepends},
		symbolLink{containsRef(from.Contains.Items, to), symbolContains})
	if !marked && !from.Dependencies.Present {
		return undeclaredCell("module.dependencies"), false
	}
	return cell, marked
}

func (b *builder) moduleStateSpec(modules map[model.ID]model.Module) mdmSpec {
	return mdmSpec{
		row: "Module", column: "State", field: "module.owns_state",
		legend:    "O: the module owns the state. ?: the realization module does not declare owns_state.",
		rowIDs:    b.moduleIDs(),
		columnIDs: b.stateIDs(),
		cell: func(module, state model.ID) (GridCell, bool) {
			return moduleStateAccess(modules[module]).cell(state)
		},
	}
}

func (b *builder) scenarioSpec(frs []model.ID) mdmSpec {
	scenarios := indexByID(b.core.Scenarios, func(s model.Scenario) model.ID { return s.ID })
	return mdmSpec{
		row: "Scenario", column: "FR",
		field:     "scenario.verifies, scenario.expect_affected, scenario.expect_unaffected",
		legend:    "V: the scenario verifies a criterion of the FR. A: the scenario expects the FR to change. 0: the scenario expects the FR to stay the same.",
		rowIDs:    b.scenarioIDs(),
		columnIDs: frs,
		cell: func(scenario, fr model.ID) (GridCell, bool) {
			return b.scenarioFRCell(scenarios[scenario], fr)
		},
	}
}

// needTraceCell marks a need that the FR states, and labels an inherited need as derived.
func (b *builder) needTraceCell(need, fr model.ID) (GridCell, bool) {
	trace := b.needs[fr]
	if !slices.Contains(trace.Needs, need) {
		return GridCell{Label: labelSource}, false
	}
	label := labelSource
	if trace.Inherited() {
		label = labelDerived
	}
	return GridCell{Symbol: symbolMaterial, Class: cellMark, Label: label}, true
}

// scenarioFRCell marks a scenario that verifies the FR or expects it affected, and zeroes an expected unaffected FR.
func (b *builder) scenarioFRCell(scenario model.Scenario, fr model.ID) (GridCell, bool) {
	verified := b.verifiesFR(scenario, fr)
	affected := containsRef(scenario.ExpectAffected, fr)
	if verified || affected {
		return symbolCell(labelSource,
			symbolLink{verified, symbolVerifies},
			symbolLink{affected, symbolAffected})
	}
	if containsRef(scenario.ExpectUnaffected, fr) {
		return zeroCell(labelSource), false
	}
	return GridCell{Label: labelSource}, false
}

// verifiesFR reports whether the scenario verifies a criterion that belongs to the FR.
func (b *builder) verifiesFR(scenario model.Scenario, fr model.ID) bool {
	for _, ref := range scenario.Verifies.Items {
		if b.criterionFR[ref.Target] == fr {
			return true
		}
	}
	return false
}

// mdmBlock fills one block. An empty block keeps no grid so the page shows a gap card.
func (b *builder) mdmBlock(spec mdmSpec) MDMBlock {
	rows, marks := b.mdmRows(spec)
	block := MDMBlock{
		Row:    spec.row,
		Column: spec.column,
		Field:  spec.field,
		Legend: spec.legend,
		Anchor: mdmAnchor(spec.row, spec.column),
		Marks:  marks,
		Empty:  marks == 0,
	}
	if block.Empty {
		return block
	}
	block.Parts = guardGrid(GridMatrix{
		Title:   spec.row + " by " + spec.column,
		Caption: fmt.Sprintf("Rows are %s, columns are %s", strings.ToLower(spec.row), strings.ToLower(spec.column)),
		Corner:  spec.row,
		Columns: b.headers(spec.columnIDs),
		Rows:    rows,
	})
	return block
}

// mdmRows fills the cells of one block and counts its marks.
func (b *builder) mdmRows(spec mdmSpec) ([]GridRow, int) {
	rows := make([]GridRow, 0, len(spec.rowIDs))
	marks := 0
	for _, rowID := range spec.rowIDs {
		row := GridRow{GridHeader: b.header(rowID)}
		for _, columnID := range spec.columnIDs {
			cell, marked := spec.cell(rowID, columnID)
			if marked {
				marks++
			}
			row.Cells = append(row.Cells, cell)
		}
		rows = append(rows, row)
	}
	return rows, marks
}

// mdmSummary shows the mark count of each block, or the missing field of an empty block.
func mdmSummary(blocks []MDMBlock) []GridMatrix {
	columns := make([]GridHeader, 0, len(mdmDomains))
	for _, domain := range mdmDomains {
		columns = append(columns, GridHeader{Text: domain})
	}
	rows := make([]GridRow, 0, len(mdmDomains))
	for _, row := range mdmDomains {
		summary := GridRow{GridHeader: GridHeader{Text: row}}
		for _, column := range mdmDomains {
			summary.Cells = append(summary.Cells, summaryCell(blocks, row, column))
		}
		rows = append(rows, summary)
	}
	return guardGrid(GridMatrix{
		Title:   "Block counts",
		Caption: "Marks in each block; a block with no recorded links shows its missing field",
		Corner:  "Domain",
		Columns: columns,
		Rows:    rows,
	})
}

// summaryCell counts the marks of one block. A domain pair with no source field has no
// block and stays empty.
func summaryCell(blocks []MDMBlock, row, column string) GridCell {
	i := slices.IndexFunc(blocks, func(block MDMBlock) bool {
		return block.Row == row && block.Column == column
	})
	if i < 0 {
		return GridCell{Label: labelTool, Explanation: "No block for this pair"}
	}
	block := blocks[i]
	if block.Empty {
		return GridCell{Gap: block.Field, Label: labelGap, Explanation: "No marks in this block"}
	}
	return GridCell{Symbol: strconv.Itoa(block.Marks), Label: labelDerived, Explanation: "Marks in this block"}
}

func mdmAnchor(row, column string) string {
	return "se-d3-" + strings.ToLower(row) + "-" + strings.ToLower(column)
}
