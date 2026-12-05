package diagram

import (
	"slices"

	"github.com/axiomatic-design-hcl/adhcl/internal/assessment"
	"github.com/axiomatic-design-hcl/adhcl/internal/model"
)

// Results of comparing a scenario's expected effect with the change propagation matrix.
const (
	resultAgrees  = "agrees"
	resultDiffers = "differs"
	resultUnknown = "unknown"
)

// Effect of a DP change on an FR, as a scenario expects it or as the matrix gives it.
const (
	statusAffected   = "affected"
	statusUnaffected = "unaffected"
	statusUnknown    = "unknown"
)

// branchConsequences groups the columns that list what a DP change reaches besides FRs.
const branchConsequences = "Consequences"

// consequenceColumns are the columns after the FRs. Each reads one list of the impact.
var consequenceColumns = []struct {
	name string
	ids  func(assessment.Impact) []string
}{
	{"Scenarios", func(impact assessment.Impact) []string { return impact.Scenarios }},
	{"Modules", func(impact assessment.Impact) []string { return impact.Modules }},
	{"Process variables", func(impact assessment.Impact) []string { return impact.PVs }},
	{"Needs", func(impact assessment.Impact) []string { return impact.Needs }},
}

// PropagationView is the change propagation matrix (D11) and its comparison with the
// change scenarios.
type PropagationView struct {
	Parts   []GridMatrix
	Compare []CompareRow
}

// CompareRow is one expected effect of a change scenario set against the matrix.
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
	for _, column := range consequenceColumns {
		headers = append(headers, GridHeader{Text: column.name, Branch: branchConsequences})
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

// propagationRow shows the impact of one DP. A DP without an assessed impact shows
// every cell as unknown.
func (b *builder) propagationRow(dp model.ID, frs []model.ID) GridRow {
	row := GridRow{GridHeader: b.header(dp)}
	impact, found := impactOf(b.impacts, dp)
	if !found {
		row.Gap = gapNotAssessed
		for range len(frs) + len(consequenceColumns) {
			row.Cells = append(row.Cells, unknownCell())
		}
		return row
	}
	for _, fr := range frs {
		row.Cells = append(row.Cells, impactCell(impactStatus(impact, fr)))
	}
	for _, column := range consequenceColumns {
		row.Cells = append(row.Cells, b.consequenceCell(column.ids(impact)))
	}
	return row
}

// impactStatus is the effect of one assessed DP change on the FR.
func impactStatus(impact assessment.Impact, fr model.ID) string {
	switch {
	case slices.Contains(impact.Affected, string(fr)):
		return statusAffected
	case slices.Contains(impact.Possible, string(fr)):
		return statusUnknown
	default:
		return statusUnaffected
	}
}

func impactCell(status string) GridCell {
	switch status {
	case statusAffected:
		return GridCell{Symbol: symbolAffected, Class: cellMark, Label: labelDerived}
	case statusUnknown:
		return GridCell{Symbol: symbolUnknown, Class: cellUnknown, Label: labelDerived, Explanation: "Possible effect"}
	default:
		return zeroCell(labelDerived)
	}
}

func (b *builder) consequenceCell(ids []string) GridCell {
	if len(ids) == 0 {
		return GridCell{Gap: gapNone, Label: labelDerived}
	}
	return GridCell{Refs: b.refs(toIDs(ids)), Label: labelDerived}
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
		status := b.variedStatus(varied, ref.Target)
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

// variedActiveDPs lists the DPs a scenario changes that are in the snapshot.
func (b *builder) variedActiveDPs(scenario model.Scenario) []model.ID {
	var dps []model.ID
	for _, ref := range scenario.Vary {
		if b.isActiveDP(ref.Target) {
			dps = append(dps, ref.Target)
		}
	}
	return dps
}

// variedStatus combines the effect of every varied DP on the FR. One material effect
// makes the FR affected. Otherwise a possible effect, or a DP without an assessed
// impact, leaves it unknown.
func (b *builder) variedStatus(varied []model.ID, fr model.ID) string {
	if len(varied) == 0 {
		return statusUnknown
	}
	status := statusUnaffected
	for _, dp := range varied {
		impact, found := impactOf(b.impacts, dp)
		effect := statusUnknown
		if found {
			effect = impactStatus(impact, fr)
		}
		switch effect {
		case statusAffected:
			return statusAffected
		case statusUnknown:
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
