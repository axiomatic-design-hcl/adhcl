package assessment

import (
	"maps"

	"github.com/axiomatic-design-hcl/adhcl/internal/model"
)

// WithoutInfluence assesses a paired scope as if the DP had no effect on the FR. The pairing
// stays the pairing of the scope. The given scope does not change.
func WithoutInfluence(scope ScopeResult, fr, dp model.ID) ScopeResult {
	matrix := scope.Matrix
	matrix.Cells = maps.Clone(scope.Matrix.Cells)
	if matrix.Cells == nil {
		matrix.Cells = map[model.ID]map[model.ID]Cell{}
	}
	row := maps.Clone(matrix.Cells[fr])
	if row == nil {
		row = map[model.ID]Cell{}
	}
	row[dp] = Cell{FR: fr, DP: dp, Effect: EffectNone}
	matrix.Cells[fr] = row
	controls := make(map[model.ID][]model.ID, len(scope.Pairing))
	for paired, owner := range scope.Pairing {
		controls[owner] = []model.ID{paired}
	}
	trial, _ := Classify(matrix, controls)
	return trial
}
