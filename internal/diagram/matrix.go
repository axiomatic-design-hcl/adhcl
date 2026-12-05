package diagram

import (
	"fmt"
	"slices"
	"strings"

	"github.com/axiomatic-design-hcl/adhcl/internal/assessment"
	"github.com/axiomatic-design-hcl/adhcl/internal/model"
	"github.com/axiomatic-design-hcl/adhcl/internal/selection"
)

// Matrix presents an assessed scope. Its grid follows the design order when the scope
// has one, and the authored order otherwise.
type Matrix struct {
	Anchor, Scope, Label, Classification, Meaning string
	ScopeRef                                      Ref
	Master                                        bool
	Grid                                          []GridMatrix // one part, or more when the size guard splits it
	Order                                         []Ref
	Expects                                       []ExpectRow
	Couplings                                     []Ref
	Reasons                                       []Reason
	Unknown, Total                                int
}

// Reason is one authored explanation of a matrix cell.
type Reason struct {
	FR, DP                                 Ref
	Symbol, Text, Locator, Label, Location string
}

// masterScopeID is the ID of the assessed scope that holds every leaf FR and leaf DP.
const masterScopeID model.ID = "master"

func matrixAnchor(scope model.ID) string { return "matrix." + string(scope) }

// orderedScopes returns the assessed scopes in hierarchy order, with the master last.
func (b *builder) orderedScopes() []*assessment.ScopeResult {
	var ordered []*assessment.ScopeResult
	seen := map[model.ID]bool{}
	var walk func(model.ID)
	walk = func(scope model.ID) {
		if seen[scope] {
			return
		}
		seen[scope] = true
		if result := b.scopes[scope]; result != nil {
			ordered = append(ordered, result)
		}
		set, ok := b.graph.SiblingSet(scope)
		if !ok {
			return
		}
		for _, fr := range set.FRs {
			for _, dp := range set.DPs {
				if b.controls(dp, fr) {
					walk(dp)
				}
			}
		}
	}
	walk(b.graph.Design)
	var master *assessment.ScopeResult
	for i := range b.res.Scopes {
		scope := &b.res.Scopes[i]
		if seen[scope.Matrix.Scope] {
			continue
		}
		if scope.Matrix.Scope == masterScopeID {
			master = scope
			continue
		}
		ordered = append(ordered, scope)
	}
	if master != nil {
		ordered = append(ordered, master)
	}
	return ordered
}

func (b *builder) matrices() []Matrix {
	scopes := b.orderedScopes()
	matrices := make([]Matrix, 0, len(scopes))
	for _, scope := range scopes {
		matrices = append(matrices, b.matrix(scope))
	}
	return matrices
}

func (b *builder) matrix(scope *assessment.ScopeResult) Matrix {
	id := scope.Matrix.Scope
	matrix := Matrix{
		Anchor:         matrixAnchor(id),
		Scope:          string(id),
		ScopeRef:       b.ref(id),
		Classification: string(scope.Classification),
		Meaning:        classificationMeaning[scope.Classification],
		Master:         id == masterScopeID,
		Label:          b.matrixLabel(id),
		Couplings:      b.scopeCouplings(id),
	}
	if scope.Classification == assessment.Decoupled {
		matrix.Order = b.refs(scope.Order)
	}
	grid, reasons := b.scopeGrid(scope)
	matrix.Grid = guardGrid(grid)
	matrix.Reasons = reasons
	matrix.Unknown, matrix.Total = countUnknown(grid)
	return matrix
}

// scopeGrid lays out the FR × DP cells of a scope in design order, with the authored
// reasons behind them.
func (b *builder) scopeGrid(scope *assessment.ScopeResult) (GridMatrix, []Reason) {
	frs, dps := designOrder(scope)
	grid := GridMatrix{Caption: "Matrix for " + string(scope.Matrix.Scope), Corner: `FR \ DP`}
	for _, dp := range dps {
		grid.Columns = append(grid.Columns, GridHeader{Ref: b.ref(dp), Branch: b.topBranch(dp)})
	}
	var reasons []Reason
	for _, fr := range frs {
		row := GridRow{GridHeader: GridHeader{Ref: b.ref(fr), Branch: b.topBranch(fr)}}
		for _, dp := range dps {
			cell, cellReasons := b.matrixCell(scope, fr, dp)
			reasons = append(reasons, cellReasons...)
			row.Cells = append(row.Cells, cell)
		}
		grid.Rows = append(grid.Rows, row)
	}
	return grid, reasons
}

// countUnknown returns the number of unknown cells and the number of all cells.
func countUnknown(grid GridMatrix) (unknown, total int) {
	for _, row := range grid.Rows {
		for _, cell := range row.Cells {
			if cell.Class == cellUnknown {
				unknown++
			}
			total++
		}
	}
	return unknown, total
}

func (b *builder) scopeCouplings(scope model.ID) []Ref {
	var couplings []Ref
	for _, coupling := range b.core.Couplings {
		if coupling.Scope.Target == scope {
			couplings = append(couplings, b.ref(coupling.ID))
		}
	}
	return couplings
}

// Matrix symbols.
const (
	symbolMaterial = "X"
	symbolNone     = "0"
	symbolUnknown  = "?"
)

// matrixCell gives the symbol, the class, and the reasons of one assessed cell.
func (b *builder) matrixCell(scope *assessment.ScopeResult, fr, dp model.ID) (GridCell, []Reason) {
	assessed := scope.Matrix.Cell(fr, dp)
	cell := effectCell(assessed.Effect, scope.Pairing[fr] == dp)
	reasons := b.cellReasons(fr, dp, cell.Symbol, assessed)
	if len(reasons) > 0 {
		cell.Explanation, cell.Label = joinReasons(reasons), reasons[0].Label
	}
	if assessed.Conflict {
		cell.Symbol += " (conflict)"
		cell.Explanation = strings.TrimSpace(cell.Explanation + " Conflict.")
	}
	return cell, reasons
}

// effectCell shows one assessed effect. A material effect of the paired DP is the
// diagonal mark; any other material effect is a cross effect.
func effectCell(effect assessment.Effect, paired bool) GridCell {
	switch effect {
	case assessment.EffectMaterial:
		if paired {
			return GridCell{Symbol: symbolMaterial, Class: cellMark, Label: labelSource}
		}
		return GridCell{Symbol: symbolMaterial, Class: cellCross, Label: labelSource}
	case assessment.EffectNone:
		return GridCell{Symbol: symbolNone, Class: cellZero, Label: labelSource}
	}
	return GridCell{Symbol: symbolUnknown, Class: cellUnknown, Label: labelGap, Explanation: "Unknown: no declared effect"}
}

func joinReasons(reasons []Reason) string {
	explanations := make([]string, 0, len(reasons))
	for _, reason := range reasons {
		explanations = append(explanations, fmt.Sprintf("%s (%s)", reason.Text, reason.Location))
	}
	return strings.Join(explanations, "; ")
}

// designOrder returns the FRs and DPs of a scope in design order when the scope has
// one: each DP of the order, with the FR that it controls in the same position.
// Axis items outside the order keep their authored order after it.
func designOrder(scope *assessment.ScopeResult) ([]model.ID, []model.ID) {
	if len(scope.Order) == 0 {
		return scope.Matrix.FRs, scope.Matrix.DPs
	}
	paired := map[model.ID]model.ID{}
	for fr, dp := range scope.Pairing {
		paired[dp] = fr
	}
	var frs, dps []model.ID
	for _, dp := range scope.Order {
		dps = append(dps, dp)
		if fr, ok := paired[dp]; ok {
			frs = append(frs, fr)
		}
	}
	for _, fr := range scope.Matrix.FRs {
		if !slices.Contains(frs, fr) {
			frs = append(frs, fr)
		}
	}
	for _, dp := range scope.Matrix.DPs {
		if !slices.Contains(dps, dp) {
			dps = append(dps, dp)
		}
	}
	return frs, dps
}

func (b *builder) matrixLabel(id model.ID) string {
	switch {
	case id == masterScopeID:
		return "All leaf FRs and leaf DPs"
	case id == b.graph.Design:
		return "Level 1"
	}
	parent := string(id)
	if alias := b.aliases[id]; alias != "" {
		parent = alias
	}
	return fmt.Sprintf("Level %d, under %s", b.depths[id], parent)
}

// cellReasons collects the authored explanations of one cell: the influence records
// that apply, or the default of the sibling set when the cell comes from it.
func (b *builder) cellReasons(fr, dp model.ID, symbol string, cell assessment.Cell) []Reason {
	var reasons []Reason
	for _, group := range [][]selection.AppliedInfluence{cell.Exact, cell.Unknowns} {
		for _, applied := range group {
			record := applied.Record
			if record == nil {
				continue
			}
			var parts []string
			if record.Mechanism != nil {
				parts = append(parts, *record.Mechanism)
			}
			if record.Because != nil {
				parts = append(parts, *record.Because)
			}
			if len(parts) == 0 {
				continue
			}
			reason := Reason{FR: b.ref(fr), DP: b.ref(dp), Symbol: symbol, Text: strings.Join(parts, " "), Locator: text(record.SourceLocator), Label: labelSource, Location: location(record.Range)}
			if record.MechanismSource != nil && *record.MechanismSource == model.MechanismInferred || record.MechanismSource == nil && record.Origin != nil && *record.Origin == model.OriginInferred {
				reason.Label = labelInferred
			}
			reasons = append(reasons, reason)
		}
	}
	if cell.FromDefault {
		for _, set := range b.graph.SiblingSets {
			if !slices.Contains(set.FRs, fr) || !slices.Contains(set.DPs, dp) {
				continue
			}
			for _, declared := range b.core.Cells {
				if declared.Scope.Target == set.Scope && declared.Because != nil {
					reasons = append(reasons, Reason{FR: b.ref(fr), DP: b.ref(dp), Symbol: symbol, Text: *declared.Because, Label: originLabel(declared.Origin), Location: location(declared.Range)})
				}
			}
		}
	}
	return reasons
}
