package diagram

import (
	"slices"
	"testing"

	"github.com/axiomatic-design-hcl/adhcl/internal/model"
)

// n2Module is a module that declares the given dependencies.
func n2Module(id model.ID, dependencies ...model.ID) model.Module {
	module := model.Module{Header: model.Header{ID: id}}
	module.Dependencies.Present = true
	for _, dependency := range dependencies {
		module.Dependencies.Items = append(module.Dependencies.Items, model.Ref{Target: dependency})
	}
	return module
}

func TestN2UndeclaredDependenciesDifferFromEmptyList(t *testing.T) {
	// Given the fixture, where reports declares no dependencies and intake omits the field
	_, b := matricesBuilder(t, "")

	// When the N2 chart is built
	grid := b.n2().Parts[0]

	// Then reports shows known zeros, and intake shows Not declared with unknown cells
	if reports := matricesRow(t, grid, "module.reports"); reports.Gap != "" {
		t.Errorf("reports row gap = %q, want none for a declared empty list", reports.Gap)
	}
	if got := matricesCell(t, grid, "module.reports", "module.intake").Symbol; got != symbolNone {
		t.Errorf("reports to intake = %q, want %q", got, symbolNone)
	}
	if intake := matricesRow(t, grid, "module.intake"); intake.Gap != gapNotDeclared {
		t.Errorf("intake row gap = %q, want Not declared", intake.Gap)
	}
	if cell := matricesCell(t, grid, "module.intake", "module.address"); cell.Symbol != symbolUnknown {
		t.Errorf("intake to address = %q, want %q", cell.Symbol, symbolUnknown)
	}
}

func TestN2MarksEqualDependencyReferences(t *testing.T) {
	// Given the fixture and the dependencies references of its modules
	_, b := matricesBuilder(t, "")

	// When the N2 chart is built
	grid := b.n2().Parts[0]

	// Then each reference is one D in the row of the module and the column of its dependency
	references := 0
	for _, module := range b.core.Modules {
		for _, ref := range module.Dependencies.Items {
			references++
			if cell := matricesCell(t, grid, string(module.ID), string(ref.Target)); cell.Symbol != symbolDepends {
				t.Errorf("%s to %s = %q, want D", module.ID, ref.Target, cell.Symbol)
			}
		}
	}
	if got := matricesCountSymbol([]GridMatrix{grid}, symbolDepends); got != references {
		t.Errorf("D marks = %d, want %d dependencies references", got, references)
	}
}

func TestN2TwoModuleCycleIsOneBlock(t *testing.T) {
	// Given the fixture, where address and routing depend on each other
	_, b := matricesBuilder(t, "")

	// When the N2 chart is built
	view := b.n2()
	grid := view.Parts[0]

	// Then both marks sit inside one cycle block, and one cycle lists both modules
	for _, pair := range [][2]string{{"module.address", "module.routing"}, {"module.routing", "module.address"}} {
		if cell := matricesCell(t, grid, pair[0], pair[1]); cell.Symbol != symbolDepends || !cell.Cycle {
			t.Errorf("%s to %s = %q cycle %v, want D in a cycle", pair[0], pair[1], cell.Symbol, cell.Cycle)
		}
	}
	if len(view.Cycles) != 1 {
		t.Fatalf("cycles = %d, want 1", len(view.Cycles))
	}
	if got := refIDs(view.Cycles[0].Members); !slices.Equal(got, []model.ID{"module.address", "module.routing"}) {
		t.Errorf("cycle members = %v, want address and routing", got)
	}
}

func TestN2PlacesCycleAsOneUnitBeforeItsDependents(t *testing.T) {
	// Given a cycle between a and b, and mid, which depends on a and is authored between them
	_, b := matricesBuilder(t, "")
	b.core.Modules = []model.Module{n2Module("module.a", "module.b"), n2Module("module.mid", "module.a"), n2Module("module.b", "module.a")}

	// When the N2 chart is built
	columns := matricesColumnIDs(b.n2().Parts[0])

	// Then the cycle members come together, and mid follows the modules it depends on
	if want := []string{"module.a", "module.b", "module.mid"}; !slices.Equal(columns, want) {
		t.Errorf("order = %v, want %v", columns, want)
	}
}

func TestN2DiagonalNamesEachModule(t *testing.T) {
	// Given the fixture
	_, b := matricesBuilder(t, "")

	// When the N2 chart is built
	grid := b.n2().Parts[0]

	// Then each diagonal cell links to the module of its row
	for i, row := range grid.Rows {
		if refs := row.Cells[i].Refs; len(refs) != 1 || refs[0].ID != row.Ref.ID {
			t.Errorf("diagonal of %s = %v, want the module itself", row.Ref.ID, refs)
		}
	}
}
