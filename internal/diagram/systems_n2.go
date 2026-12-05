package diagram

import (
	"slices"

	"github.com/axiomatic-design-hcl/adhcl/internal/model"
)

// N2View is the module dependency N² chart (D10).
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

// dependencyGraph holds the declared module dependencies and what each module reaches.
type dependencyGraph struct {
	modules []model.Module
	byID    map[model.ID]model.Module
	reach   map[model.ID]map[model.ID]bool
}

func (b *builder) n2() N2View {
	if len(b.core.Modules) == 0 {
		return N2View{}
	}
	graph := newDependencyGraph(b.core.Modules)
	order := graph.order()
	grid := GridMatrix{
		Title:   "N² chart",
		Caption: "Each row module depends on the column modules marked D; a row marked Not declared did not declare its dependencies",
		Corner:  "Module",
		Columns: b.headers(order),
		Rows:    b.n2Rows(graph, order),
	}
	return N2View{Parts: guardGrid(grid), Cycles: b.n2Cycles(graph)}
}

func (b *builder) n2Rows(graph dependencyGraph, order []model.ID) []GridRow {
	rows := make([]GridRow, 0, len(order))
	for _, id := range order {
		module := graph.byID[id]
		row := GridRow{GridHeader: b.header(id)}
		if !module.Dependencies.Present {
			row.Gap = gapNotDeclared
		}
		for _, to := range order {
			cell := b.n2Cell(module, to)
			cell.Cycle = graph.inCycle(id, to)
			row.Cells = append(row.Cells, cell)
		}
		rows = append(rows, row)
	}
	return rows
}

// n2Cell names the module on the diagonal, shows a declared dependency as D, and shows
// every cell of a module without a dependencies field as unknown.
func (b *builder) n2Cell(module model.Module, to model.ID) GridCell {
	switch {
	case module.ID == to:
		cell := diagonalCell()
		cell.Refs = []Ref{b.ref(to)}
		return cell
	case !module.Dependencies.Present:
		return undeclaredCell("module.dependencies")
	case containsRef(module.Dependencies.Items, to):
		return GridCell{Symbol: symbolDepends, Class: cellMark, Label: labelSource}
	default:
		return zeroCell(labelSource)
	}
}

func (b *builder) n2Cycles(graph dependencyGraph) []N2Cycle {
	var cycles []N2Cycle
	for _, members := range graph.cycles() {
		cycles = append(cycles, N2Cycle{Members: b.refs(members)})
	}
	return cycles
}

func newDependencyGraph(modules []model.Module) dependencyGraph {
	graph := dependencyGraph{
		modules: modules,
		byID:    indexByID(modules, func(m model.Module) model.ID { return m.ID }),
		reach:   make(map[model.ID]map[model.ID]bool, len(modules)),
	}
	for _, module := range modules {
		graph.reach[module.ID] = graph.reachableFrom(module.ID)
	}
	return graph
}

// reachableFrom lists every module that the start module reaches through dependencies.
func (g dependencyGraph) reachableFrom(start model.ID) map[model.ID]bool {
	seen := make(map[model.ID]bool)
	stack := []model.ID{start}
	for len(stack) > 0 {
		current := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		for _, next := range g.byID[current].Dependencies.Items {
			if !seen[next.Target] {
				seen[next.Target] = true
				stack = append(stack, next.Target)
			}
		}
	}
	return seen
}

// inCycle reports whether two distinct modules depend on each other, directly or not.
func (g dependencyGraph) inCycle(x, y model.ID) bool {
	return x != y && g.reach[x][y] && g.reach[y][x]
}

// unit lists the module and every module in a cycle with it, in authored order.
func (g dependencyGraph) unit(id model.ID) []model.ID {
	var members []model.ID
	for _, other := range g.modules {
		if other.ID == id || g.inCycle(id, other.ID) {
			members = append(members, other.ID)
		}
	}
	return members
}

// cycles lists each group of modules that depend on each other, in authored order.
func (g dependencyGraph) cycles() [][]model.ID {
	var cycles [][]model.ID
	for _, module := range g.modules {
		if members := g.unit(module.ID); len(members) > 1 && members[0] == module.ID {
			cycles = append(cycles, members)
		}
	}
	return cycles
}

// order places each module after the modules it depends on. A cycle is placed as one
// unit, so its members stay together in authored order. Among the units that are ready,
// the first in authored order goes first, which keeps the order stable.
func (g dependencyGraph) order() []model.ID {
	placed := make(map[model.ID]bool, len(g.modules))
	order := make([]model.ID, 0, len(g.modules))
	for unit := g.nextUnit(placed); unit != nil; unit = g.nextUnit(placed) {
		for _, id := range unit {
			placed[id] = true
		}
		order = append(order, unit...)
	}
	return order
}

// nextUnit returns the first unplaced unit whose dependencies are all placed. The units
// form an acyclic graph, so one is always ready until every module is placed.
func (g dependencyGraph) nextUnit(placed map[model.ID]bool) []model.ID {
	for _, module := range g.modules {
		if placed[module.ID] {
			continue
		}
		if unit := g.unit(module.ID); g.isReady(unit, placed) {
			return unit
		}
	}
	return nil
}

// isReady reports whether every module that the unit depends on is placed or inside the
// unit. A reference to an unknown module does not hold the unit back.
func (g dependencyGraph) isReady(unit []model.ID, placed map[model.ID]bool) bool {
	for _, id := range unit {
		for _, dependency := range g.byID[id].Dependencies.Items {
			_, known := g.byID[dependency.Target]
			if known && !placed[dependency.Target] && !slices.Contains(unit, dependency.Target) {
				return false
			}
		}
	}
	return true
}
