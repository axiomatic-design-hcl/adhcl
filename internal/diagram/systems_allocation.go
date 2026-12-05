package diagram

import (
	"slices"

	"github.com/axiomatic-design-hcl/adhcl/internal/model"
)

// branchPVs groups the process variable columns of the realization grid.
const branchPVs = "Process variables"

// AllocationView is the allocation matrix (D8): which elements realize each DP, and
// which elements own or read each state.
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

// realizationColumn is one element that realizes DPs: a module or a process variable.
type realizationColumn struct {
	id       model.ID
	branch   string
	realizes []model.Ref
}

// stateAccess is what one DP or module declares about states.
type stateAccess struct {
	id          model.ID
	owns, reads []model.Ref
	// ownershipKnown is false when owns_state is omitted, which leaves ownership unspecified.
	ownershipKnown bool
}

// stateColumn is one DP or module column of the state grid.
type stateColumn struct {
	stateAccess
	branch string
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
	states := b.stateIDs()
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
		columns = append(columns, stateColumn{stateAccess: dpStateAccess(records[dp]), branch: b.topBranch(dp)})
	}
	for _, module := range b.core.Modules {
		columns = append(columns, stateColumn{stateAccess: moduleStateAccess(module), branch: branchModules})
	}
	return columns
}

func (b *builder) stateRow(state model.ID, columns []stateColumn) GridRow {
	row := GridRow{GridHeader: b.header(state)}
	for _, column := range columns {
		cell, _ := column.cell(state)
		row.Cells = append(row.Cells, cell)
	}
	return row
}

func dpStateAccess(dp model.DP) stateAccess {
	return stateAccess{id: dp.ID, owns: dp.OwnsState.Items, reads: dp.ReadsState, ownershipKnown: dp.OwnsState.Present}
}

// moduleStateAccess treats a composite module as owning nothing, because the spec does
// not let it introduce state ownership of its own.
func moduleStateAccess(module model.Module) stateAccess {
	return stateAccess{id: module.ID, owns: module.OwnsState.Items, ownershipKnown: module.OwnsState.Present || module.Contains.Present}
}

// cell marks ownership with O and reads with R. With no mark and owns_state omitted,
// ownership of the state is unknown.
func (a stateAccess) cell(state model.ID) (GridCell, bool) {
	cell, marked := symbolCell(labelSource,
		symbolLink{containsRef(a.owns, state), symbolOwns},
		symbolLink{containsRef(a.reads, state), symbolReads})
	if !marked && !a.ownershipKnown {
		return undeclaredCell("owns_state"), false
	}
	return cell, marked
}
