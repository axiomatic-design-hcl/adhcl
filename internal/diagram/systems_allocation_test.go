package diagram

import (
	"testing"

	"github.com/axiomatic-design-hcl/adhcl/internal/model"
)

func TestAllocationMarksRealizesReferences(t *testing.T) {
	// Given the fixture and the realizes references of its modules and process variables
	_, b := matricesBuilder(t, "")
	realizes := map[model.ID][]model.Ref{}
	for _, module := range b.core.Modules {
		realizes[module.ID] = module.Realizes.Items
	}
	for _, pv := range b.core.PVs {
		realizes[pv.ID] = pv.Realizes
	}

	// When the allocation is built
	grid := b.allocation().Realization[0]

	// Then each reference to an active DP is one R in the row of the DP and the column of the element
	references := 0
	for element, refs := range realizes {
		for _, ref := range refs {
			if !b.isActiveDP(ref.Target) {
				continue
			}
			references++
			if cell := matricesCell(t, grid, string(ref.Target), string(element)); cell.Symbol != symbolRealizes {
				t.Errorf("%s by %s = %q, want R", ref.Target, element, cell.Symbol)
			}
		}
	}
	if got := matricesCountSymbol([]GridMatrix{grid}, symbolRealizes); got != references {
		t.Errorf("R marks = %d, want %d realizes references", got, references)
	}
}

func TestAllocationUnrealizedDPShowsNotRealized(t *testing.T) {
	// Given the fixture, where load_balancer is realized by no module and no process variable
	_, b := matricesBuilder(t, "")

	// When the allocation is built
	grid := b.allocation().Realization[0]

	// Then the load_balancer row is marked Not realized
	if row := matricesRow(t, grid, "dp.load_balancer"); row.Gap != gapNotRealized {
		t.Errorf("load_balancer row gap = %q, want Not realized", row.Gap)
	}
}

func TestAllocationStateTableMarksEachReader(t *testing.T) {
	// Given the fixture, where call_record is read by address_check and route_solver
	_, b := matricesBuilder(t, "")

	// When the allocation is built
	states := b.allocation().States

	// Then both readers are marked R in the call_record row
	for _, dp := range []string{"dp.address_check", "dp.route_solver"} {
		if cell := matricesCell(t, states[0], "state.call_record", dp); cell.Symbol != symbolReads {
			t.Errorf("call_record by %s = %q, want R", dp, cell.Symbol)
		}
	}
}

func TestAllocationOmittedOwnershipShowsUnknown(t *testing.T) {
	// Given the fixture, where report_job omits owns_state and address_check declares owns_state = []
	_, b := matricesBuilder(t, "")

	// When the allocation is built
	states := b.allocation().States[0]

	// Then report_job's ownership of call_record is unknown, and address_check's absence of fleet is known
	if cell := matricesCell(t, states, "state.call_record", "dp.report_job"); cell.Symbol != symbolUnknown || cell.Class != cellUnknown {
		t.Errorf("call_record by report_job = %q class %q, want unknown", cell.Symbol, cell.Class)
	}
	if cell := matricesCell(t, states, "state.fleet", "dp.address_check"); cell.Symbol != "" {
		t.Errorf("fleet by address_check = %q, want no mark", cell.Symbol)
	}
}
