package assessment

import (
	"slices"

	"github.com/axiomatic-design-hcl/adhcl/internal/model"
	"github.com/axiomatic-design-hcl/adhcl/internal/selection"
)

// Impact separates known effects from effects whose assessment is unknown.
type Impact struct {
	DP                                                 string
	Affected, Possible, Needs, Scenarios, Modules, PVs []string
}

// Impacts returns the known and possible effects of each master DP. Needs follow the
// inheritance rule of EffectiveNeeds, and scenarios include those that verify a
// criterion of an affected FR or of one of its ancestor FRs.
func Impacts(snapshot *selection.Snapshot, scopes []ScopeResult) []Impact {
	master := MasterScope(scopes)
	if master == nil {
		return nil
	}
	index := newImpactIndex(snapshot)
	var impacts []Impact
	for _, dp := range master.Matrix.DPs {
		impacts = append(impacts, index.of(master.Matrix, dp))
	}
	return impacts
}

// ImpactsAll returns the impact of every active DP, in authored order. A DP that is a column of
// the master matrix uses its master column, which shows effects across branches. Any other
// DP, which is a parent of child FRs, uses the column of the sibling scope that holds it.
func ImpactsAll(snapshot *selection.Snapshot, scopes []ScopeResult) []Impact {
	index := newImpactIndex(snapshot)
	columns := columnOwners(scopes)
	var impacts []Impact
	for _, dp := range snapshot.Graph.Core.DPs {
		if !snapshot.ActiveDPs[dp.ID] {
			continue
		}
		var matrix Matrix
		if owner := columns[dp.ID]; owner != nil {
			matrix = *owner
		}
		impacts = append(impacts, index.of(matrix, dp.ID))
	}
	return impacts
}

// ImpactOf returns the known and possible effects of one DP, read from the column that the
// matrix holds for it. A DP that is not a column of the matrix has no affected or possible FR.
func ImpactOf(snapshot *selection.Snapshot, matrix Matrix, dp model.ID) Impact {
	return newImpactIndex(snapshot).of(matrix, dp)
}

// columnOwners maps each DP to the matrix that gives its column. The master matrix wins, then
// the first sibling scope that holds the DP.
func columnOwners(scopes []ScopeResult) map[model.ID]*Matrix {
	owners := make(map[model.ID]*Matrix)
	claim := func(matrix *Matrix) {
		for _, dp := range matrix.DPs {
			if owners[dp] == nil {
				owners[dp] = matrix
			}
		}
	}
	if master := MasterScope(scopes); master != nil {
		claim(&master.Matrix)
	}
	for i := range scopes {
		if scopes[i].Matrix.Scope != masterScope {
			claim(&scopes[i].Matrix)
		}
	}
	return owners
}

// impactIndex holds the lookups that the impact of every DP shares.
type impactIndex struct {
	snapshot  *selection.Snapshot
	effective map[model.ID]NeedTrace
	frs       map[model.ID]*model.FR
	controls  map[model.ID][]model.ID
}

func newImpactIndex(snapshot *selection.Snapshot) *impactIndex {
	core := &snapshot.Graph.Core
	index := &impactIndex{
		snapshot:  snapshot,
		effective: EffectiveNeeds(core),
		frs:       make(map[model.ID]*model.FR, len(core.FRs)),
		controls:  make(map[model.ID][]model.ID, len(core.DPs)),
	}
	for i := range core.FRs {
		index.frs[core.FRs[i].ID] = &core.FRs[i]
	}
	for _, dp := range core.DPs {
		for _, ref := range dp.Controls {
			index.controls[dp.ID] = append(index.controls[dp.ID], ref.Target)
		}
	}
	return index
}

// of reads the effects of dp from its column in matrix and follows them to needs,
// scenarios, modules, and PVs.
func (index *impactIndex) of(matrix Matrix, dp model.ID) Impact {
	core := &index.snapshot.Graph.Core
	affected, possible := readColumn(matrix, dp)
	impact := Impact{DP: string(dp), Affected: idStrings(affected), Possible: idStrings(possible)}
	affectedSet := idSet(affected)
	needs, criteria := map[model.ID]bool{}, map[model.ID]bool{}
	for _, fr := range matrix.FRs {
		if !affectedSet[fr] {
			continue
		}
		for _, need := range index.effective[fr].Needs {
			needs[need] = true
		}
		collectCriteria(fr, index.frs, index.controls, criteria, map[model.ID]bool{})
	}
	for _, need := range core.Needs {
		if needs[need.ID] {
			impact.Needs = append(impact.Needs, string(need.ID))
		}
	}
	scenarios := map[model.ID]bool{}
	for _, scenario := range core.Scenarios {
		if referencesAny(scenario.Verifies.Items, criteria) {
			scenarios[scenario.ID] = true
			impact.Scenarios = append(impact.Scenarios, string(scenario.ID))
		}
	}
	for _, module := range core.Modules {
		if slices.Contains(index.snapshot.Modules[module.ID], dp) || referencesAny(module.AcceptanceChecks.Items, criteria) || referencesAny(module.AcceptanceChecks.Items, scenarios) {
			impact.Modules = append(impact.Modules, string(module.ID))
		}
	}
	realized := map[model.ID]bool{dp: true}
	for _, pv := range core.PVs {
		if referencesAny(pv.Realizes, realized) {
			impact.PVs = append(impact.PVs, string(pv.ID))
		}
	}
	return impact
}

// readColumn returns the FRs that dp materially affects and the FRs that it may affect in the
// matrix, in row order. A DP that is not a column of the matrix affects none.
func readColumn(matrix Matrix, dp model.ID) (affected, possible []model.ID) {
	if !slices.Contains(matrix.DPs, dp) {
		return nil, nil
	}
	for _, fr := range matrix.FRs {
		switch matrix.Cell(fr, dp).Effect {
		case EffectMaterial:
			affected = append(affected, fr)
		case EffectUnknown:
			possible = append(possible, fr)
		}
	}
	return affected, possible
}

// idStrings converts IDs to strings. It returns nil for no IDs.
func idStrings(ids []model.ID) []string {
	var out []string
	for _, id := range ids {
		out = append(out, string(id))
	}
	return out
}

// collectCriteria adds the criteria of fr and of its ancestor FRs.
func collectCriteria(fr model.ID, frs map[model.ID]*model.FR, controls map[model.ID][]model.ID, criteria, seen map[model.ID]bool) {
	record := frs[fr]
	if record == nil || seen[fr] {
		return
	}
	seen[fr] = true
	for _, criterion := range record.Criteria {
		criteria[criterion.ID] = true
	}
	if record.Parent != nil {
		for _, ancestor := range controls[record.Parent.Target] {
			collectCriteria(ancestor, frs, controls, criteria, seen)
		}
	}
}

func referencesAny(refs []model.Ref, ids map[model.ID]bool) bool {
	for _, ref := range refs {
		if ids[ref.Target] {
			return true
		}
	}
	return false
}
