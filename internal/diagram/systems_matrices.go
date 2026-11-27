package diagram

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/axiomatic-design-hcl/adhcl/internal/assessment"
	"github.com/axiomatic-design-hcl/adhcl/internal/model"
)

// Symbols of the matrix diagrams. Each names one kind of link in the spec.
const (
	symbolVerifies = "V"
	symbolRealizes = "R"
	symbolOwns     = "O"
	symbolDepends  = "D"
	symbolContains = "C"
	symbolAffected = "A"
)

// Gap texts name the record that a matrix row or column would need.
const (
	gapMissing     = "Missing"
	gapNoCriterion = "No criterion"
	gapNoResult    = "No recorded result"
	gapNotRealized = "Not realized"
	gapNotDeclared = "Not declared"
	gapNotAssessed = "Not assessed"
)

// Results of comparing a scenario's expected effect with the master matrix.
const (
	resultAgrees  = "agrees"
	resultDiffers = "differs"
	resultUnknown = "unknown"
)

// Effect words of a scenario expectation and of the master matrix.
const (
	statusAffected   = "affected"
	statusUnaffected = "unaffected"
	statusUnknown    = "unknown"
)

// Column branches and labels of the matrices that group their columns.
const (
	branchModules      = "Modules"
	branchPVs          = "Process variables"
	branchConsequences = "Consequences"
	countHeader        = "Count"
	recordedResultRow  = "Recorded result"
)

// mdmDomains lists the domains of the multi-domain matrix in reading order.
var mdmDomains = []string{"Need", "FR", "DP", "PV", "Module", "State", "Scenario"}

// consequenceColumns name the extra columns that list what a DP change reaches besides FRs.
var consequenceColumns = []string{"Scenarios", "Modules", "Process variables", "Needs"}

// DSMView is the design structure matrix of the master scope.
type DSMView struct {
	Parts  []GridMatrix
	Cycles []DSMCycle
}

// DSMCycle is one known precedence cycle and the couplings that explain it.
type DSMCycle struct {
	Members   []Ref
	Couplings []Ref
}

// HasData reports whether the master scope pairs its FRs with active DPs.
func (v DSMView) HasData() bool { return len(v.Parts) > 0 }

// Grids returns every grid the diagram renders.
func (v DSMView) Grids() []GridMatrix { return v.Parts }

// MDMView is the multi-domain matrix: block counts and one block per domain pair.
type MDMView struct {
	Summary []GridMatrix
	Blocks  []MDMBlock
}

// MDMBlock is one domain-by-domain block of the multi-domain matrix.
type MDMBlock struct {
	Row, Column string
	Field       string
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

// VCRMView is the verification criterion matrix.
type VCRMView struct {
	Parts []GridMatrix
}

// HasData reports whether the design has criteria to verify.
func (v VCRMView) HasData() bool { return len(v.Parts) > 0 }

// Grids returns every grid the diagram renders.
func (v VCRMView) Grids() []GridMatrix { return v.Parts }

// AllocationView shows which elements realize each DP and which elements own or read each state.
type AllocationView struct {
	Realization []GridMatrix
	States      []GridMatrix
}

// HasData reports whether the master scope has active DPs to allocate.
func (v AllocationView) HasData() bool { return len(v.Realization) > 0 }

// Grids returns the realization grid followed by the state grid.
func (v AllocationView) Grids() []GridMatrix {
	return append(slices.Clone(v.Realization), v.States...)
}

// N2View is the N2 diagram of module dependencies.
type N2View struct {
	Parts  []GridMatrix
	Cycles []N2Cycle
}

// N2Cycle is one group of modules that depend on each other.
type N2Cycle struct {
	Members []Ref
}

// HasData reports whether the design declares modules.
func (v N2View) HasData() bool { return len(v.Parts) > 0 }

// Grids returns every grid the diagram renders.
func (v N2View) Grids() []GridMatrix { return v.Parts }

// PropagationView compares the assessed change propagation with scenario expectations.
type PropagationView struct {
	Parts   []GridMatrix
	Compare []CompareRow
}

// CompareRow is one expected effect of a change scenario set against the master matrix.
type CompareRow struct {
	Scenario Ref
	DPs      []Ref
	FR       Ref
	Expected string
	Matrix   string
	Result   string
}

// HasData reports whether the master scope has active DPs to propagate from.
func (v PropagationView) HasData() bool { return len(v.Parts) > 0 }

// Grids returns every grid the diagram renders.
func (v PropagationView) Grids() []GridMatrix { return v.Parts }

// mdmSpec describes one domain-by-domain block and how to decide each of its cells.
type mdmSpec struct {
	row, column string
	field       string
	rowIDs      []model.ID
	columnIDs   []model.ID
	cell        func(row, column model.ID) (GridCell, bool)
}

// symbolLink adds its symbol to a cell when the link exists.
type symbolLink struct {
	linked bool
	symbol string
}

// realizationColumn is one element that realizes DPs: a module or a process variable.
type realizationColumn struct {
	id       model.ID
	branch   string
	realizes []model.Ref
}

// stateColumn is one element that owns or reads states: a DP or a module.
type stateColumn struct {
	id     model.ID
	branch string
	owns   []model.Ref
	reads  []model.Ref
}

func (b *builder) dsm() DSMView {
	master := b.masterResult()
	frOf := b.frOfDP(master)
	dps := b.pairedDPs(master, frOf)
	if len(dps) == 0 {
		return DSMView{}
	}
	grid := GridMatrix{
		Title:   "Design structure matrix",
		Caption: "Each row DP against each column DP: a mark means the column DP affects the row DP's FR",
		Corner:  "DP",
		Columns: b.headers(dps),
		Rows:    b.dsmRows(master, frOf, dps),
	}
	return DSMView{Parts: guardGrid(grid), Cycles: b.dsmCycles(master, frOf)}
}

func (b *builder) dsmRows(master *assessment.ScopeResult, frOf map[model.ID]model.ID, dps []model.ID) []GridRow {
	rows := make([]GridRow, 0, len(dps))
	for _, dp := range dps {
		row := GridRow{GridHeader: b.header(dp)}
		for _, by := range dps {
			row.Cells = append(row.Cells, b.dsmCell(master, frOf, dp, by))
		}
		rows = append(rows, row)
	}
	return rows
}

// dsmCell shows the diagonal as the DP number and marks each material influence.
func (b *builder) dsmCell(master *assessment.ScopeResult, frOf map[model.ID]model.ID, dp, by model.ID) GridCell {
	if dp == by {
		cell := diagonalCell()
		cell.Symbol = b.numbers[dp]
		return cell
	}
	cell := b.dpInfluenceCell(master, frOf, dp, by)
	cell.Cycle = inSameCycle(master.Cycles, dp, by)
	return cell
}

func (b *builder) dsmCycles(master *assessment.ScopeResult, frOf map[model.ID]model.ID) []DSMCycle {
	cycles := make([]DSMCycle, 0, len(master.Cycles))
	for _, members := range master.Cycles {
		cycles = append(cycles, DSMCycle{
			Members:   b.refs(members),
			Couplings: b.refs(b.couplingsCovering(members, frOf)),
		})
	}
	return cycles
}

// couplingsCovering lists the couplings whose Affects include every FR paired with the DPs.
func (b *builder) couplingsCovering(dps []model.ID, frOf map[model.ID]model.ID) []model.ID {
	frs := make([]model.ID, 0, len(dps))
	for _, dp := range dps {
		if fr, ok := frOf[dp]; ok {
			frs = append(frs, fr)
		}
	}
	var ids []model.ID
	for _, coupling := range b.core.Couplings {
		if coversAll(coupling.Affects, frs) {
			ids = append(ids, coupling.ID)
		}
	}
	return ids
}

func (b *builder) mdm() MDMView {
	master := b.masterResult()
	if master == nil {
		return MDMView{}
	}
	frs, _ := designOrder(master)
	dps := b.activeMasterDPs(master)
	var view MDMView
	for _, spec := range b.mdmSpecs(master, frs, dps) {
		view.Blocks = append(view.Blocks, b.mdmBlock(spec))
	}
	view.Summary = mdmSummary(view.Blocks)
	return view
}

// mdmSpecs lists the nine domain-pair blocks in reading order.
func (b *builder) mdmSpecs(master *assessment.ScopeResult, frs, dps []model.ID) []mdmSpec {
	return []mdmSpec{
		b.needSpec(frs),
		b.frDPSpec(master, frs, dps),
		b.dpInfluenceSpec(master, dps),
		b.pvSpec(dps),
		b.moduleSpec(dps),
		b.stateSpec(dps),
		b.moduleDependencySpec(),
		b.moduleStateSpec(),
		b.scenarioSpec(frs),
	}
}

func (b *builder) needSpec(frs []model.ID) mdmSpec {
	return mdmSpec{
		row: "Need", column: "FR", field: "fr.need",
		rowIDs:    recordIDs(b.core.Needs, func(n model.Need) model.ID { return n.ID }),
		columnIDs: frs,
		cell:      b.needTraceCell,
	}
}

func (b *builder) frDPSpec(master *assessment.ScopeResult, frs, dps []model.ID) mdmSpec {
	return mdmSpec{
		row: "FR", column: "DP", field: "cells",
		rowIDs:    frs,
		columnIDs: dps,
		cell: func(fr, dp model.ID) (GridCell, bool) {
			cell, _ := b.matrixCell(master, fr, dp)
			return cell, isMarked(cell)
		},
	}
}

func (b *builder) dpInfluenceSpec(master *assessment.ScopeResult, dps []model.ID) mdmSpec {
	frOf := b.frOfDP(master)
	return mdmSpec{
		row: "DP", column: "DP", field: "influences",
		rowIDs:    dps,
		columnIDs: dps,
		cell: func(dp, by model.ID) (GridCell, bool) {
			cell := b.dpInfluenceCell(master, frOf, dp, by)
			return cell, isMarked(cell)
		},
	}
}

func (b *builder) pvSpec(dps []model.ID) mdmSpec {
	pvs := indexByID(b.core.PVs, func(p model.PV) model.ID { return p.ID })
	return mdmSpec{
		row: "DP", column: "PV", field: "pv.realizes",
		rowIDs:    dps,
		columnIDs: recordIDs(b.core.PVs, func(p model.PV) model.ID { return p.ID }),
		cell: func(dp, pv model.ID) (GridCell, bool) {
			return symbolCell(labelSource, symbolLink{containsRef(pvs[pv].Realizes, dp), symbolRealizes})
		},
	}
}

func (b *builder) moduleSpec(dps []model.ID) mdmSpec {
	modules := indexByID(b.core.Modules, func(m model.Module) model.ID { return m.ID })
	return mdmSpec{
		row: "DP", column: "Module", field: "module.realizes",
		rowIDs:    dps,
		columnIDs: recordIDs(b.core.Modules, func(m model.Module) model.ID { return m.ID }),
		cell: func(dp, module model.ID) (GridCell, bool) {
			return symbolCell(labelSource, symbolLink{containsRef(modules[module].Realizes.Items, dp), symbolRealizes})
		},
	}
}

func (b *builder) stateSpec(dps []model.ID) mdmSpec {
	records := indexByID(b.core.DPs, func(dp model.DP) model.ID { return dp.ID })
	return mdmSpec{
		row: "DP", column: "State", field: "dp.owns_state, dp.reads_state",
		rowIDs:    dps,
		columnIDs: recordIDs(b.core.States, func(s model.State) model.ID { return s.ID }),
		cell: func(dp, state model.ID) (GridCell, bool) {
			record := records[dp]
			return symbolCell(labelSource,
				symbolLink{containsRef(record.OwnsState.Items, state), symbolOwns},
				symbolLink{containsRef(record.ReadsState, state), symbolRealizes})
		},
	}
}

func (b *builder) moduleDependencySpec() mdmSpec {
	modules := indexByID(b.core.Modules, func(m model.Module) model.ID { return m.ID })
	ids := recordIDs(b.core.Modules, func(m model.Module) model.ID { return m.ID })
	return mdmSpec{
		row: "Module", column: "Module", field: "module.dependencies, module.contains",
		rowIDs:    ids,
		columnIDs: ids,
		cell: func(from, to model.ID) (GridCell, bool) {
			if from == to {
				return diagonalCell(), false
			}
			return symbolCell(labelSource,
				symbolLink{containsRef(modules[from].Dependencies.Items, to), symbolDepends},
				symbolLink{containsRef(modules[from].Contains.Items, to), symbolContains})
		},
	}
}

func (b *builder) moduleStateSpec() mdmSpec {
	modules := indexByID(b.core.Modules, func(m model.Module) model.ID { return m.ID })
	return mdmSpec{
		row: "Module", column: "State", field: "module.owns_state",
		rowIDs:    recordIDs(b.core.Modules, func(m model.Module) model.ID { return m.ID }),
		columnIDs: recordIDs(b.core.States, func(s model.State) model.ID { return s.ID }),
		cell: func(module, state model.ID) (GridCell, bool) {
			return symbolCell(labelSource, symbolLink{containsRef(modules[module].OwnsState.Items, state), symbolOwns})
		},
	}
}

func (b *builder) scenarioSpec(frs []model.ID) mdmSpec {
	scenarios := indexByID(b.core.Scenarios, func(s model.Scenario) model.ID { return s.ID })
	return mdmSpec{
		row: "Scenario", column: "FR",
		field:     "scenario.verifies, scenario.expect_affected, scenario.expect_unaffected",
		rowIDs:    recordIDs(b.core.Scenarios, func(s model.Scenario) model.ID { return s.ID }),
		columnIDs: frs,
		cell: func(scenario, fr model.ID) (GridCell, bool) {
			return b.scenarioFRCell(scenarios[scenario], fr)
		},
	}
}

// mdmBlock fills one block. An empty block keeps no grid so the page shows a gap card.
func (b *builder) mdmBlock(spec mdmSpec) MDMBlock {
	rows, marks := b.mdmRows(spec)
	block := MDMBlock{
		Row:    spec.row,
		Column: spec.column,
		Field:  spec.field,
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

func (b *builder) vcrm() VCRMView {
	criteria := b.vcrmCriteriaIDs()
	if len(criteria) == 0 {
		return VCRMView{}
	}
	scenarios := b.core.Scenarios
	grid := GridMatrix{
		Title:   "Verification criterion matrix",
		Caption: "A V mark means the scenario verifies the criterion; the count column totals each row",
		Corner:  "Criterion",
		Columns: b.scenarioHeaders(scenarios),
		Rows:    b.vcrmRows(criteria, scenarios),
	}
	return VCRMView{Parts: guardGrid(grid)}
}

// vcrmCriteriaIDs lists every criterion in authored order.
func (b *builder) vcrmCriteriaIDs() []model.ID {
	var ids []model.ID
	for _, fr := range b.core.FRs {
		for _, criterion := range fr.Criteria {
			ids = append(ids, criterion.ID)
		}
	}
	return ids
}

func (b *builder) scenarioHeaders(scenarios []model.Scenario) []GridHeader {
	headers := make([]GridHeader, 0, len(scenarios)+1)
	for _, scenario := range scenarios {
		header := b.header(scenario.ID)
		header.Note = string(scenario.Kind)
		if len(scenario.Verifies.Items) == 0 {
			header.Gap = gapNoCriterion
		}
		headers = append(headers, header)
	}
	return append(headers, GridHeader{Text: countHeader})
}

func (b *builder) vcrmRows(criteria []model.ID, scenarios []model.Scenario) []GridRow {
	rows := make([]GridRow, 0, len(criteria)+1)
	for _, criterion := range criteria {
		rows = append(rows, b.criterionRow(criterion, scenarios))
	}
	return append(rows, b.evidenceRow(scenarios))
}

func (b *builder) criterionRow(criterion model.ID, scenarios []model.Scenario) GridRow {
	row := GridRow{GridHeader: b.header(criterion)}
	count := 0
	for _, scenario := range scenarios {
		cell, verified := verifyCell(scenario, criterion)
		if verified {
			count++
		}
		row.Cells = append(row.Cells, cell)
	}
	row.Cells = append(row.Cells, countCell(count))
	if count == 0 {
		row.Gap = gapMissing
	}
	return row
}

// verifyCell marks a scenario that verifies the criterion and keeps the source range of the reference.
func verifyCell(scenario model.Scenario, criterion model.ID) (GridCell, bool) {
	i := slices.IndexFunc(scenario.Verifies.Items, func(ref model.Ref) bool {
		return ref.Target == criterion
	})
	if i < 0 {
		return GridCell{Label: labelSource}, false
	}
	return GridCell{
		Symbol:   symbolVerifies,
		Class:    cellMark,
		Label:    labelSource,
		Location: location(scenario.Verifies.Items[i].Range),
	}, true
}

func countCell(count int) GridCell {
	if count == 0 {
		return GridCell{Symbol: symbolNone, Class: cellZero, Label: labelDerived}
	}
	return GridCell{Symbol: strconv.Itoa(count), Label: labelDerived}
}

func (b *builder) evidenceRow(scenarios []model.Scenario) GridRow {
	row := GridRow{GridHeader: GridHeader{Text: recordedResultRow}}
	for _, scenario := range scenarios {
		row.Cells = append(row.Cells, b.evidenceCell(scenario.ID))
	}
	row.Cells = append(row.Cells, GridCell{Label: labelDerived})
	return row
}

// evidenceCell lists the recorded results of one scenario, or a gap when none is recorded.
func (b *builder) evidenceCell(scenario model.ID) GridCell {
	var ids []model.ID
	for _, evidence := range b.core.Evidence {
		if evidence.Scenario.Target == scenario {
			ids = append(ids, evidence.ID)
		}
	}
	if len(ids) == 0 {
		return GridCell{Gap: gapNoResult, Label: labelGap}
	}
	return GridCell{Refs: b.refs(ids), Label: labelSource}
}

func (b *builder) allocation() AllocationView {
	dps := b.activeMasterDPs(b.masterResult())
	if len(dps) == 0 {
		return AllocationView{}
	}
	return AllocationView{
		Realization: guardGrid(b.realizationGrid(dps)),
		States:      b.stateGrids(dps),
	}
}

func (b *builder) realizationGrid(dps []model.ID) GridMatrix {
	columns := b.realizationColumns()
	headers := make([]GridHeader, 0, len(columns))
	for _, column := range columns {
		headers = append(headers, b.columnHeader(column.id, column.branch))
	}
	rows := make([]GridRow, 0, len(dps))
	for _, dp := range dps {
		rows = append(rows, b.realizationRow(dp, columns))
	}
	return GridMatrix{
		Title:   "Realization",
		Caption: "R: the module or process variable realizes the DP",
		Corner:  "DP",
		Columns: headers,
		Rows:    rows,
	}
}

// realizationColumns lists modules then process variables in authored order.
func (b *builder) realizationColumns() []realizationColumn {
	columns := make([]realizationColumn, 0, len(b.core.Modules)+len(b.core.PVs))
	for _, module := range b.core.Modules {
		columns = append(columns, realizationColumn{id: module.ID, branch: branchModules, realizes: module.Realizes.Items})
	}
	for _, pv := range b.core.PVs {
		columns = append(columns, realizationColumn{id: pv.ID, branch: branchPVs, realizes: pv.Realizes})
	}
	return columns
}

// realizationRow gives a DP a gap when no element realizes it.
func (b *builder) realizationRow(dp model.ID, columns []realizationColumn) GridRow {
	row := GridRow{GridHeader: b.header(dp)}
	realized := false
	for _, column := range columns {
		cell, marked := symbolCell(labelSource, symbolLink{containsRef(column.realizes, dp), symbolRealizes})
		realized = realized || marked
		row.Cells = append(row.Cells, cell)
	}
	if !realized {
		row.Gap = gapNotRealized
	}
	return row
}

// stateGrids returns no grid when the design declares no states.
func (b *builder) stateGrids(dps []model.ID) []GridMatrix {
	if len(b.core.States) == 0 {
		return nil
	}
	columns := b.stateColumns(dps)
	headers := make([]GridHeader, 0, len(columns))
	for _, column := range columns {
		headers = append(headers, b.columnHeader(column.id, column.branch))
	}
	states := recordIDs(b.core.States, func(s model.State) model.ID { return s.ID })
	rows := make([]GridRow, 0, len(states))
	for _, state := range states {
		rows = append(rows, b.stateRow(state, columns))
	}
	return guardGrid(GridMatrix{
		Title:   "State access",
		Caption: "O: the DP or module owns the state; R: the DP reads the state",
		Corner:  "State",
		Columns: headers,
		Rows:    rows,
	})
}

// stateColumns lists the active DPs then the modules.
func (b *builder) stateColumns(dps []model.ID) []stateColumn {
	records := indexByID(b.core.DPs, func(dp model.DP) model.ID { return dp.ID })
	columns := make([]stateColumn, 0, len(dps)+len(b.core.Modules))
	for _, dp := range dps {
		record := records[dp]
		columns = append(columns, stateColumn{id: dp, branch: b.topBranch(dp), owns: record.OwnsState.Items, reads: record.ReadsState})
	}
	for _, module := range b.core.Modules {
		columns = append(columns, stateColumn{id: module.ID, branch: branchModules, owns: module.OwnsState.Items})
	}
	return columns
}

func (b *builder) stateRow(state model.ID, columns []stateColumn) GridRow {
	row := GridRow{GridHeader: b.header(state)}
	for _, column := range columns {
		cell, _ := symbolCell(labelSource,
			symbolLink{containsRef(column.owns, state), symbolOwns},
			symbolLink{containsRef(column.reads, state), symbolRealizes})
		row.Cells = append(row.Cells, cell)
	}
	return row
}

func (b *builder) n2() N2View {
	modules := b.core.Modules
	if len(modules) == 0 {
		return N2View{}
	}
	order := dependencyOrder(modules)
	reach := dependencyReach(modules)
	records := indexByID(modules, func(m model.Module) model.ID { return m.ID })
	grid := GridMatrix{
		Title:   "N2 diagram",
		Caption: "Each row module depends on the column modules marked D; a row marked Not declared did not declare its dependencies",
		Corner:  "Module",
		Columns: b.headers(order),
		Rows:    b.n2Rows(order, records, reach),
	}
	return N2View{Parts: guardGrid(grid), Cycles: b.n2Cycles(modules, reach)}
}

func (b *builder) n2Rows(order []model.ID, records map[model.ID]model.Module, reach map[model.ID]map[model.ID]bool) []GridRow {
	rows := make([]GridRow, 0, len(order))
	for _, id := range order {
		rows = append(rows, b.n2Row(records[id], order, reach))
	}
	return rows
}

func (b *builder) n2Row(module model.Module, order []model.ID, reach map[model.ID]map[model.ID]bool) GridRow {
	row := GridRow{GridHeader: b.header(module.ID)}
	if !module.Dependencies.Present {
		row.Gap = gapNotDeclared
	}
	for _, to := range order {
		cell := n2Cell(module, to)
		cell.Cycle = mutuallyReachable(reach, module.ID, to)
		row.Cells = append(row.Cells, cell)
	}
	return row
}

// n2Cell shows a declared dependency as D and an undeclared one as unknown.
func n2Cell(module model.Module, to model.ID) GridCell {
	if module.ID == to {
		return diagonalCell()
	}
	if !module.Dependencies.Present {
		return unknownCell()
	}
	if containsRef(module.Dependencies.Items, to) {
		return GridCell{Symbol: symbolDepends, Class: cellMark, Label: labelSource}
	}
	return GridCell{Symbol: symbolNone, Class: cellZero, Label: labelSource}
}

func (b *builder) n2Cycles(modules []model.Module, reach map[model.ID]map[model.ID]bool) []N2Cycle {
	var cycles []N2Cycle
	for _, module := range modules {
		members := cycleMembers(modules, reach, module.ID)
		if len(members) > 1 && members[0] == module.ID {
			cycles = append(cycles, N2Cycle{Members: b.refs(members)})
		}
	}
	return cycles
}

// cycleMembers lists the module and every module that depends on it mutually, in authored order.
func cycleMembers(modules []model.Module, reach map[model.ID]map[model.ID]bool, id model.ID) []model.ID {
	var members []model.ID
	for _, other := range modules {
		if other.ID == id || mutuallyReachable(reach, id, other.ID) {
			members = append(members, other.ID)
		}
	}
	return members
}

// dependencyOrder places each module after the modules it depends on. Modules in a
// cycle cannot be placed, so they follow in authored order.
func dependencyOrder(modules []model.Module) []model.ID {
	placed := make(map[model.ID]bool, len(modules))
	order := make([]model.ID, 0, len(modules))
	for len(order) < len(modules) {
		next, ok := firstReadyModule(modules, placed)
		if !ok {
			break
		}
		placed[next] = true
		order = append(order, next)
	}
	for _, module := range modules {
		if !placed[module.ID] {
			order = append(order, module.ID)
		}
	}
	return order
}

func firstReadyModule(modules []model.Module, placed map[model.ID]bool) (model.ID, bool) {
	for _, module := range modules {
		if !placed[module.ID] && allPlaced(module.Dependencies.Items, placed) {
			return module.ID, true
		}
	}
	return "", false
}

func allPlaced(refs []model.Ref, placed map[model.ID]bool) bool {
	for _, ref := range refs {
		if !placed[ref.Target] {
			return false
		}
	}
	return true
}

// dependencyReach maps each module to every module it reaches through dependencies.
func dependencyReach(modules []model.Module) map[model.ID]map[model.ID]bool {
	edges := make(map[model.ID][]model.Ref, len(modules))
	for _, module := range modules {
		edges[module.ID] = module.Dependencies.Items
	}
	reach := make(map[model.ID]map[model.ID]bool, len(modules))
	for _, module := range modules {
		reach[module.ID] = reachableFrom(module.ID, edges)
	}
	return reach
}

func reachableFrom(start model.ID, edges map[model.ID][]model.Ref) map[model.ID]bool {
	seen := make(map[model.ID]bool)
	stack := []model.ID{start}
	for len(stack) > 0 {
		current := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		for _, next := range edges[current] {
			if !seen[next.Target] {
				seen[next.Target] = true
				stack = append(stack, next.Target)
			}
		}
	}
	return seen
}

func mutuallyReachable(reach map[model.ID]map[model.ID]bool, x, y model.ID) bool {
	return x != y && reach[x][y] && reach[y][x]
}

func (b *builder) propagation() PropagationView {
	master := b.masterResult()
	dps := b.activeMasterDPs(master)
	if len(dps) == 0 {
		return PropagationView{}
	}
	frs, _ := designOrder(master)
	grid := GridMatrix{
		Title:   "Change propagation",
		Caption: "A: the DP change affects the FR; ?: it may affect the FR; 0: it does not",
		Corner:  "DP",
		Columns: b.propagationHeaders(frs),
		Rows:    b.propagationRows(dps, frs),
	}
	return PropagationView{Parts: guardGrid(grid), Compare: b.compareRows()}
}

func (b *builder) propagationHeaders(frs []model.ID) []GridHeader {
	headers := b.headers(frs)
	for _, name := range consequenceColumns {
		headers = append(headers, GridHeader{Text: name, Branch: branchConsequences})
	}
	return headers
}

func (b *builder) propagationRows(dps, frs []model.ID) []GridRow {
	rows := make([]GridRow, 0, len(dps))
	for _, dp := range dps {
		rows = append(rows, b.propagationRow(dp, frs))
	}
	return rows
}

func (b *builder) propagationRow(dp model.ID, frs []model.ID) GridRow {
	row := GridRow{GridHeader: b.header(dp)}
	impact, found := impactOf(b.impacts, dp)
	if !found {
		row.Gap = gapNotAssessed
	}
	for _, fr := range frs {
		row.Cells = append(row.Cells, impactCell(impact, found, fr))
	}
	for _, ids := range consequenceIDs(impact) {
		row.Cells = append(row.Cells, b.listCell(found, ids))
	}
	return row
}

// consequenceIDs lists the scenario, module, PV, and need columns in the order of consequenceColumns.
func consequenceIDs(impact assessment.Impact) [][]string {
	return [][]string{impact.Scenarios, impact.Modules, impact.PVs, impact.Needs}
}

func impactCell(impact assessment.Impact, found bool, fr model.ID) GridCell {
	if !found {
		return unknownCell()
	}
	switch {
	case slices.Contains(impact.Affected, string(fr)):
		return GridCell{Symbol: symbolAffected, Class: cellMark, Label: labelDerived}
	case slices.Contains(impact.Possible, string(fr)):
		return GridCell{Symbol: symbolUnknown, Class: cellUnknown, Label: labelDerived, Explanation: "Possible effect"}
	default:
		return GridCell{Symbol: symbolNone, Class: cellZero, Label: labelDerived}
	}
}

func (b *builder) listCell(found bool, ids []string) GridCell {
	if !found {
		return unknownCell()
	}
	if len(ids) == 0 {
		return GridCell{Gap: "None", Label: labelDerived}
	}
	return GridCell{Refs: b.refs(toIDs(ids)), Label: labelDerived}
}

func toIDs(values []string) []model.ID {
	ids := make([]model.ID, 0, len(values))
	for _, value := range values {
		ids = append(ids, model.ID(value))
	}
	return ids
}

func (b *builder) compareRows() []CompareRow {
	var rows []CompareRow
	for _, scenario := range b.core.Scenarios {
		varied := b.variedActiveDPs(scenario)
		rows = append(rows, b.compareRowsFor(scenario, scenario.ExpectAffected, statusAffected, varied)...)
		rows = append(rows, b.compareRowsFor(scenario, scenario.ExpectUnaffected, statusUnaffected, varied)...)
	}
	return rows
}

func (b *builder) compareRowsFor(scenario model.Scenario, expected []model.Ref, expectedStatus string, varied []model.ID) []CompareRow {
	rows := make([]CompareRow, 0, len(expected))
	for _, ref := range expected {
		status := b.matrixStatus(varied, ref.Target)
		rows = append(rows, CompareRow{
			Scenario: b.ref(scenario.ID),
			DPs:      b.refs(varied),
			FR:       b.ref(ref.Target),
			Expected: expectedStatus,
			Matrix:   status,
			Result:   compareResult(expectedStatus, status),
		})
	}
	return rows
}

// variedActiveDPs lists the DPs a scenario changes that the master scope assesses.
func (b *builder) variedActiveDPs(scenario model.Scenario) []model.ID {
	var dps []model.ID
	for _, ref := range scenario.Vary {
		if b.isActiveDP(ref.Target) {
			dps = append(dps, ref.Target)
		}
	}
	return dps
}

// matrixStatus reports whether any varied DP affects the FR. A possible effect or a missing
// assessment makes the status unknown.
func (b *builder) matrixStatus(varied []model.ID, fr model.ID) string {
	if len(varied) == 0 {
		return statusUnknown
	}
	status := statusUnaffected
	for _, dp := range varied {
		impact, found := impactOf(b.impacts, dp)
		if !found {
			return statusUnknown
		}
		if slices.Contains(impact.Affected, string(fr)) {
			return statusAffected
		}
		if slices.Contains(impact.Possible, string(fr)) {
			status = statusUnknown
		}
	}
	return status
}

func compareResult(expected, matrix string) string {
	switch {
	case matrix == statusUnknown:
		return resultUnknown
	case expected == matrix:
		return resultAgrees
	default:
		return resultDiffers
	}
}

func (b *builder) masterResult() *assessment.ScopeResult {
	return assessment.MasterScope(b.res.Scopes)
}

// frOfDP maps each active DP of the master scope to the FR it is paired with.
func (b *builder) frOfDP(master *assessment.ScopeResult) map[model.ID]model.ID {
	frOf := make(map[model.ID]model.ID)
	if master == nil {
		return frOf
	}
	for fr, dp := range master.Pairing {
		if b.isActiveDP(dp) {
			frOf[dp] = fr
		}
	}
	return frOf
}

// pairedDPs lists the active DPs that have a paired FR, in design order.
func (b *builder) pairedDPs(master *assessment.ScopeResult, frOf map[model.ID]model.ID) []model.ID {
	if master == nil {
		return nil
	}
	_, dps := designOrder(master)
	var paired []model.ID
	for _, dp := range dps {
		if _, ok := frOf[dp]; ok {
			paired = append(paired, dp)
		}
	}
	return paired
}

// activeMasterDPs lists the active DPs of the master scope in design order.
func (b *builder) activeMasterDPs(master *assessment.ScopeResult) []model.ID {
	if master == nil {
		return nil
	}
	_, dps := designOrder(master)
	var active []model.ID
	for _, dp := range dps {
		if b.isActiveDP(dp) {
			active = append(active, dp)
		}
	}
	return active
}

// dpInfluenceCell reads the master cell of the row DP's FR against the column DP.
// A material cross means the column DP affects the FR, so it is shown as a plain mark.
func (b *builder) dpInfluenceCell(master *assessment.ScopeResult, frOf map[model.ID]model.ID, dp, by model.ID) GridCell {
	if dp == by {
		return diagonalCell()
	}
	fr, paired := frOf[dp]
	if !paired {
		return unknownCell()
	}
	cell, _ := b.matrixCell(master, fr, by)
	if cell.Class == cellCross {
		cell.Class = cellMark
	}
	return cell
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
		return GridCell{Symbol: symbolNone, Class: cellZero, Label: labelSource}, false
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

// header is the grid header of one record, with its number and top-level branch.
func (b *builder) header(id model.ID) GridHeader {
	return GridHeader{Ref: b.ref(id), Note: b.numbers[id], Branch: b.topBranch(id)}
}

func (b *builder) headers(ids []model.ID) []GridHeader {
	headers := make([]GridHeader, 0, len(ids))
	for _, id := range ids {
		headers = append(headers, b.header(id))
	}
	return headers
}

// columnHeader is the header of a column that groups its elements under the given branch.
func (b *builder) columnHeader(id model.ID, branch string) GridHeader {
	header := b.header(id)
	header.Branch = branch
	return header
}

func diagonalCell() GridCell {
	return GridCell{Class: cellDiagonal, Label: labelTool}
}

func unknownCell() GridCell {
	return GridCell{Symbol: symbolUnknown, Class: cellUnknown, Label: labelGap, Explanation: "Unknown: no assessed value"}
}

// isMarked reports whether a cell shows a material link.
func isMarked(cell GridCell) bool {
	return cell.Class == cellMark || cell.Class == cellCross
}

// symbolCell lists the symbols of the links that exist. A cell with no links stays empty.
func symbolCell(label string, links ...symbolLink) (GridCell, bool) {
	var symbols []string
	for _, link := range links {
		if link.linked {
			symbols = append(symbols, link.symbol)
		}
	}
	if len(symbols) == 0 {
		return GridCell{Label: label}, false
	}
	return GridCell{Symbol: strings.Join(symbols, " "), Class: cellMark, Label: label}, true
}

// inSameCycle reports whether both DPs belong to one known cycle.
func inSameCycle(cycles [][]model.ID, x, y model.ID) bool {
	for _, members := range cycles {
		if slices.Contains(members, x) && slices.Contains(members, y) {
			return true
		}
	}
	return false
}

// coversAll reports whether the references include every listed ID.
func coversAll(refs []model.Ref, ids []model.ID) bool {
	if len(ids) == 0 {
		return false
	}
	for _, id := range ids {
		if !containsRef(refs, id) {
			return false
		}
	}
	return true
}

// indexByID maps each record to its ID for lookups that do not depend on map order.
func indexByID[T any](items []T, key func(T) model.ID) map[model.ID]T {
	index := make(map[model.ID]T, len(items))
	for _, item := range items {
		index[key(item)] = item
	}
	return index
}

// recordIDs lists the IDs of the records in authored order.
func recordIDs[T any](items []T, key func(T) model.ID) []model.ID {
	ids := make([]model.ID, 0, len(items))
	for _, item := range items {
		ids = append(ids, key(item))
	}
	return ids
}
