package diagram

import (
	"strings"

	"github.com/axiomatic-design-hcl/adhcl/internal/assessment"
	"github.com/axiomatic-design-hcl/adhcl/internal/model"
)

// This file holds the parts that the matrix diagrams D2, D3, D7, D8, D10, and D11
// share. Each diagram has its own file: systems_dsm.go, systems_mdm.go, systems_vcrm.go,
// systems_allocation.go, systems_n2.go, and systems_propagation.go.

// Symbols of the matrix diagrams. Each names one kind of link in the spec.
const (
	symbolVerifies = "V"
	symbolRealizes = "R"
	symbolReads    = "R"
	symbolOwns     = "O"
	symbolDepends  = "D"
	symbolContains = "C"
	symbolAffected = "A"
)

// Gap texts name the record that a matrix row, column, or cell would need.
const (
	gapNone        = "None"
	gapMissing     = "Missing"
	gapNoCriterion = "No criterion"
	gapNoResult    = "No recorded result"
	gapNotRealized = "Not realized"
	gapNotDeclared = "Not declared"
	gapNotAssessed = "Not assessed"
)

// branchModules groups the module columns of a matrix for the size guard.
const branchModules = "Modules"

// symbolLink adds its symbol to a cell when the link exists.
type symbolLink struct {
	linked bool
	symbol string
}

// symbolCell lists the symbols of the links that exist. A cell with no links stays
// empty, because the field that would hold the link is declared and lists none.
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

func diagonalCell() GridCell {
	return GridCell{Class: cellDiagonal, Label: labelTool}
}

// zeroCell is a known absence of a link.
func zeroCell(label string) GridCell {
	return GridCell{Symbol: symbolNone, Class: cellZero, Label: label}
}

// unknownCell is a cell that the assessment has no value for.
func unknownCell() GridCell {
	return GridCell{Symbol: symbolUnknown, Class: cellUnknown, Label: labelGap, Explanation: "Unknown: no assessed value"}
}

// undeclaredCell is a cell whose spec field is omitted. Absence asserts nothing, so the
// link is unknown, not zero.
func undeclaredCell(field string) GridCell {
	return GridCell{Symbol: symbolUnknown, Class: cellUnknown, Label: labelGap, Explanation: "Unknown: " + field + " is not declared"}
}

// isMarked reports whether a cell shows a material link.
func isMarked(cell GridCell) bool {
	return cell.Class == cellMark || cell.Class == cellCross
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

func (b *builder) masterResult() *assessment.ScopeResult {
	return assessment.MasterScope(b.res.Scopes)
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

func (b *builder) needIDs() []model.ID {
	return recordIDs(b.core.Needs, func(n model.Need) model.ID { return n.ID })
}

func (b *builder) pvIDs() []model.ID {
	return recordIDs(b.core.PVs, func(p model.PV) model.ID { return p.ID })
}

func (b *builder) moduleIDs() []model.ID {
	return recordIDs(b.core.Modules, func(m model.Module) model.ID { return m.ID })
}

func (b *builder) stateIDs() []model.ID {
	return recordIDs(b.core.States, func(s model.State) model.ID { return s.ID })
}

func (b *builder) scenarioIDs() []model.ID {
	return recordIDs(b.core.Scenarios, func(s model.Scenario) model.ID { return s.ID })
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

func toIDs(values []string) []model.ID {
	ids := make([]model.ID, 0, len(values))
	for _, value := range values {
		ids = append(ids, model.ID(value))
	}
	return ids
}
