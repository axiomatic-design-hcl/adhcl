package diagram

import (
	"slices"
	"strconv"

	"github.com/axiomatic-design-hcl/adhcl/internal/model"
)

// Plain-text headers of the verification cross-reference matrix.
const (
	countHeader       = "Count"
	recordedResultRow = "Recorded result"
)

// VCRMView is the verification cross-reference matrix (D7).
type VCRMView struct {
	Parts []GridMatrix
}

// HasData reports whether the design has criteria to verify.
func (v VCRMView) HasData() bool { return len(v.Parts) > 0 }

// Grids returns every grid the diagram renders.
func (v VCRMView) Grids() []GridMatrix { return v.Parts }

func (b *builder) vcrm() VCRMView {
	criteria := b.allCriterionIDs()
	if len(criteria) == 0 {
		return VCRMView{}
	}
	scenarios := b.core.Scenarios
	grid := GridMatrix{
		Title:   "Verification cross-reference matrix",
		Caption: "A V mark means the scenario verifies the criterion; the count column totals each row",
		Corner:  "Criterion",
		Columns: b.scenarioHeaders(scenarios),
		Rows:    b.vcrmRows(criteria, scenarios),
	}
	return VCRMView{Parts: guardGrid(grid)}
}

// allCriterionIDs lists every criterion, grouped by FR in authored order.
func (b *builder) allCriterionIDs() []model.ID {
	var ids []model.ID
	for _, fr := range b.core.FRs {
		for _, criterion := range fr.Criteria {
			ids = append(ids, criterion.ID)
		}
	}
	return ids
}

// scenarioHeaders name each scenario and its kind, then the count column.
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
		return zeroCell(labelDerived)
	}
	return GridCell{Symbol: strconv.Itoa(count), Label: labelDerived}
}

// evidenceRow lists the recorded results of each scenario. Its count cell stays empty,
// because results are not counted.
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
