package diagram

import (
	"slices"

	"github.com/axiomatic-design-hcl/adhcl/internal/assessment"
	"github.com/axiomatic-design-hcl/adhcl/internal/model"
	"github.com/axiomatic-design-hcl/adhcl/internal/result"
)

// DSMView is the design structure matrix (D2) of the master scope.
type DSMView struct {
	Parts  []GridMatrix
	Cycles []DSMCycle
	// PairingFindings are the codes of the findings that explain why the master scope
	// has no pairing. The gap card links to them.
	PairingFindings []string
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

// pairingFindingCodes are the codes of the findings that leave a scope without a pairing.
var pairingFindingCodes = []string{result.CodeAmbiguousPairing, result.CodeUncontrolledRequirement}

// pairedMaster is the master scope with the FR that each of its active DPs controls.
type pairedMaster struct {
	scope *assessment.ScopeResult
	frOf  map[model.ID]model.ID
}

func (b *builder) dsm() DSMView {
	master := b.pairMaster(b.masterResult())
	dps := b.pairedDPs(master)
	if len(dps) == 0 {
		return DSMView{PairingFindings: b.masterPairingFindings()}
	}
	dps = groupCycleMembers(dps, master.scope.Cycles)
	grid := GridMatrix{
		Title:   "Design structure matrix",
		Caption: "Each row DP against each column DP: a mark means the column DP affects the row DP's FR",
		Corner:  "DP",
		Columns: b.headers(dps),
		Rows:    b.dsmRows(master, dps),
	}
	return DSMView{Parts: guardGrid(grid), Cycles: b.dsmCycles(master)}
}

// pairMaster maps each active DP of the scope to the FR it is paired with.
func (b *builder) pairMaster(scope *assessment.ScopeResult) pairedMaster {
	master := pairedMaster{scope: scope, frOf: make(map[model.ID]model.ID)}
	if scope == nil {
		return master
	}
	for fr, dp := range scope.Pairing {
		if b.isActiveDP(dp) {
			master.frOf[dp] = fr
		}
	}
	return master
}

// pairedDPs lists the active DPs that have a paired FR, in design order.
func (b *builder) pairedDPs(master pairedMaster) []model.ID {
	if master.scope == nil {
		return nil
	}
	_, dps := designOrder(master.scope)
	var paired []model.ID
	for _, dp := range dps {
		if _, ok := master.frOf[dp]; ok {
			paired = append(paired, dp)
		}
	}
	return paired
}

// masterPairingFindings lists the codes of the master findings that explain a missing pairing.
func (b *builder) masterPairingFindings() []string {
	var codes []string
	for _, finding := range b.res.Findings {
		if model.ID(finding.Subject) == masterScopeID && slices.Contains(pairingFindingCodes, finding.Code) && !slices.Contains(codes, finding.Code) {
			codes = append(codes, finding.Code)
		}
	}
	return codes
}

// groupCycleMembers keeps the order but moves the members of each cycle next to the
// first of them, so that each cycle is one block on the diagonal.
func groupCycleMembers(order []model.ID, cycles [][]model.ID) []model.ID {
	grouped := make([]model.ID, 0, len(order))
	for _, id := range order {
		if slices.Contains(grouped, id) {
			continue
		}
		cycle := cycleContaining(cycles, id)
		for _, member := range order {
			if member == id || slices.Contains(cycle, member) {
				grouped = append(grouped, member)
			}
		}
	}
	return grouped
}

func cycleContaining(cycles [][]model.ID, id model.ID) []model.ID {
	for _, members := range cycles {
		if slices.Contains(members, id) {
			return members
		}
	}
	return nil
}

func (b *builder) dsmRows(master pairedMaster, dps []model.ID) []GridRow {
	rows := make([]GridRow, 0, len(dps))
	for _, dp := range dps {
		row := GridRow{GridHeader: b.header(dp)}
		for _, by := range dps {
			row.Cells = append(row.Cells, b.dsmCell(master, dp, by))
		}
		rows = append(rows, row)
	}
	return rows
}

// dsmCell shows the diagonal as the DP number and marks each material influence.
func (b *builder) dsmCell(master pairedMaster, dp, by model.ID) GridCell {
	if dp == by {
		cell := diagonalCell()
		cell.Symbol = b.numbers[dp]
		return cell
	}
	cell := b.dpInfluenceCell(master, dp, by)
	cell.Cycle = inSameCycle(master.scope.Cycles, dp, by)
	return cell
}

// inSameCycle reports whether both DPs belong to one known cycle.
func inSameCycle(cycles [][]model.ID, x, y model.ID) bool {
	return slices.Contains(cycleContaining(cycles, x), y)
}

// dpInfluenceCell reads the master cell of the row DP's FR against the column DP. Every
// mark off the diagonal of a DSM is a cross effect, so it shows as a plain mark.
func (b *builder) dpInfluenceCell(master pairedMaster, dp, by model.ID) GridCell {
	cell, _ := b.matrixCell(master.scope, master.frOf[dp], by)
	if cell.Class == cellCross {
		cell.Class = cellMark
	}
	return cell
}

func (b *builder) dsmCycles(master pairedMaster) []DSMCycle {
	cycles := make([]DSMCycle, 0, len(master.scope.Cycles))
	for _, members := range master.scope.Cycles {
		cycles = append(cycles, DSMCycle{
			Members:   b.refs(members),
			Couplings: b.refs(b.couplingsCovering(members, master.frOf)),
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
