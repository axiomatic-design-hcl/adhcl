package diagram

import (
	"fmt"
	"strings"

	"github.com/axiomatic-design-hcl/adhcl/internal/assessment"
	"github.com/axiomatic-design-hcl/adhcl/internal/model"
)

// Systems holds the systems engineering diagrams. Each field comes from its own pure
// builder, and no builder reads the output of another, so the diagrams stay independent.
// D1 is the master matrix of the architecture tab and has no field here.
type Systems struct {
	Cards           []SystemsCard
	Symbols         []SymbolMeaning     // legend entries of the symbols that the page uses
	Requirements    RequirementView     // D4
	Decomposition   DecompositionView   // D5
	DSM             DSMView             // D2
	MDM             MDMView             // D3
	RTM             RTMView             // D6
	VCRM            VCRMView            // D7
	Allocation      AllocationView      // D8
	ModuleStructure ModuleStructureView // D9
	N2              N2View              // D10
	Propagation     PropagationView     // D11
	Trades          TradeView           // D12
	Measures        MeasuresView        // D13
	JunctionDiagram JunctionDiagramView // D14
}

// SystemsCard is one entry of the index on the systems tab.
type SystemsCard struct {
	DiagramInfo
	HasData   bool
	HomeTitle string // title of the tab that holds the diagram, when it is not the systems tab
}

// diagramData is implemented by every diagram view. A view without data still renders
// one gap card.
type diagramData interface{ HasData() bool }

// masterMatrix is the D1 view: the master matrix of the architecture tab.
type masterMatrix struct{ matrix *Matrix }

func (m masterMatrix) HasData() bool { return m.matrix != nil }

func (b *builder) systems(page Page) Systems {
	s := Systems{
		Requirements:    b.requirementDiagrams(),
		Decomposition:   b.decomposition(),
		DSM:             b.dsm(),
		MDM:             b.mdm(),
		RTM:             b.rtm(),
		VCRM:            b.vcrm(),
		Allocation:      b.allocation(),
		ModuleStructure: b.moduleStructure(),
		N2:              b.n2(),
		Propagation:     b.propagation(),
		Trades:          b.trades(),
		Measures:        b.measures(),
		JunctionDiagram: b.junctionDiagram(),
	}
	views := map[string]diagramData{
		"D1": masterMatrix{masterOf(page.Matrices)}, "D2": s.DSM, "D3": s.MDM, "D4": s.Requirements,
		"D5": s.Decomposition, "D6": s.RTM, "D7": s.VCRM, "D8": s.Allocation, "D9": s.ModuleStructure,
		"D10": s.N2, "D11": s.Propagation, "D12": s.Trades, "D13": s.Measures, "D14": s.JunctionDiagram,
	}
	for _, info := range diagramInfos {
		s.Cards = append(s.Cards, SystemsCard{DiagramInfo: info, HasData: views[info.Number].HasData(), HomeTitle: tabTitle(info.Home)})
	}
	s.Symbols = usedSymbols(s.DSM, s.MDM, s.VCRM, s.Allocation, s.N2, s.Propagation)
	return s
}

// tabTitle returns the title of a tab, or "" for an empty or unknown ID.
func tabTitle(id string) string {
	for _, tab := range tabDefinitions {
		if tab.ID == id {
			return tab.Title
		}
	}
	return ""
}

// dataCount is the "Has" text of the systems tab.
func (s Systems) dataCount() string {
	count := 0
	for _, card := range s.Cards {
		if card.HasData {
			count++
		}
	}
	return fmt.Sprintf("%d of %d diagrams have data", count, len(s.Cards))
}

func masterOf(matrices []Matrix) *Matrix {
	for i := range matrices {
		if matrices[i].Master {
			return &matrices[i]
		}
	}
	return nil
}

// topBranch returns the root FR above an FR, a DP, or a criterion, for the size guard.
// It returns "" for a record outside the FR hierarchy.
func (b *builder) topBranch(id model.ID) string {
	if fr, ok := b.criterionFR[id]; ok {
		id = fr
	}
	if dp := b.dps[id]; dp != nil && len(dp.Controls) > 0 {
		id = dp.Controls[0].Target
	}
	if _, ok := b.frs[id]; !ok {
		return ""
	}
	seen := map[model.ID]bool{}
	for parent, ok := b.parentFR[id]; ok && !seen[parent]; parent, ok = b.parentFR[parent] {
		seen[parent] = true
		id = parent
	}
	return string(id)
}

// isActiveDP reports whether a DP is in the assessed snapshot.
func (b *builder) isActiveDP(id model.ID) bool { return b.res.Snapshot.ActiveDPs[id] }

// impactOf returns the impact of one master DP, if the tool computed one.
func impactOf(impacts []assessment.Impact, dp model.ID) (assessment.Impact, bool) {
	for _, impact := range impacts {
		if impact.DP == string(dp) {
			return impact, true
		}
	}
	return assessment.Impact{}, false
}

// SymbolMeaning is one matrix symbol of the systems diagrams, for the page legend.
type SymbolMeaning struct{ Symbol, Meaning string }

// symbolMeanings lists the symbols that the systems diagrams add, in legend order.
var symbolMeanings = []SymbolMeaning{
	{symbolVerifies, "verifies"}, {symbolRealizes, "realizes or reads"}, {symbolOwns, "owns"},
	{symbolDepends, "depends on"}, {symbolContains, "contains"}, {symbolAffected, "affected"},
}

// gridSource is implemented by a diagram view that draws GridMatrix tables.
type gridSource interface{ Grids() []GridMatrix }

// usedSymbols returns the legend entries of the symbols that some grid uses. A cell can
// hold several symbols separated by spaces, for example "O R".
func usedSymbols(sources ...gridSource) []SymbolMeaning {
	used := map[string]bool{}
	for _, source := range sources {
		for _, grid := range source.Grids() {
			for _, row := range grid.Rows {
				for _, cell := range row.Cells {
					for _, symbol := range strings.Fields(cell.Symbol) {
						used[symbol] = true
					}
				}
			}
		}
	}
	var out []SymbolMeaning
	for _, s := range symbolMeanings {
		if used[s.Symbol] {
			out = append(out, s)
		}
	}
	return out
}
