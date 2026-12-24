// Package diagram builds and renders a view of an assessed design.
package diagram

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/axiomatic-design-hcl/adhcl/internal/assessment"
	"github.com/axiomatic-design-hcl/adhcl/internal/model"
	"github.com/axiomatic-design-hcl/adhcl/internal/validate"
)

// Run is the assessment of one design under one operating context. Key is "unconditional"
// or the ID of a context.
type Run struct {
	Key    string
	Result validate.Result
}

// builder holds the indexes that every part of the payload reads. Its records come from the
// active run. The FR and DP sets of a design do not depend on the operating context.
type builder struct {
	res         validate.Result
	base        string // directory that displayed paths are relative to
	core        *model.Core
	graph       *model.Graph
	aliases     map[model.ID]string
	needs       map[model.ID]assessment.NeedTrace
	dps         map[model.ID]*model.DP
	numbers     map[model.ID]string   // FR and DP -> hierarchy number
	depths      map[model.ID]int      // sibling set scope -> level, from 1
	criterionFR map[model.ID]model.ID // criterion -> the FR that holds it
}

func newBuilder(res validate.Result) *builder {
	graph := res.Snapshot.Graph
	b := &builder{res: res, base: inputBase(res.Input), core: &graph.Core, graph: graph, aliases: map[model.ID]string{}, dps: map[model.ID]*model.DP{}, numbers: map[model.ID]string{}, depths: map[model.ID]int{}, criterionFR: map[model.ID]model.ID{}}
	b.needs = assessment.EffectiveNeeds(b.core)
	alias := func(h model.Header) {
		if h.Alias != nil {
			b.aliases[h.ID] = *h.Alias
		}
	}
	for _, fr := range b.core.FRs {
		alias(fr.Header)
		for _, criterion := range fr.Criteria {
			b.criterionFR[criterion.ID] = fr.ID
		}
	}
	for i := range b.core.DPs {
		b.dps[b.core.DPs[i].ID] = &b.core.DPs[i]
		alias(b.core.DPs[i].Header)
	}
	for _, module := range b.core.Modules {
		alias(module.Header)
	}
	b.number(graph.Design, "", 1)
	return b
}

// number walks the sibling-set tree and gives each FR and DP its hierarchy number.
// A DP takes the number of the first FR that it controls. Inactive DPs get no number.
func (b *builder) number(scope model.ID, prefix string, depth int) {
	set, ok := b.graph.SiblingSet(scope)
	if !ok || b.depths[scope] != 0 {
		return
	}
	b.depths[scope] = depth
	for i, fr := range set.FRs {
		number := fmt.Sprintf("%s%d", prefix, i+1)
		b.numbers[fr] = number
		for _, dp := range set.DPs {
			if _, done := b.numbers[dp]; done || !b.controls(dp, fr) || !b.res.Snapshot.ActiveDPs[dp] {
				continue
			}
			b.numbers[dp] = number
			b.number(dp, number+".", depth+1)
		}
	}
}

// inputBase is the directory that every displayed path is relative to: the input itself for a
// directory, and the directory that holds the file for a core file or a manifest.
func inputBase(input string) string {
	if info, err := os.Stat(input); err == nil && info.IsDir() {
		return input
	}
	return filepath.Dir(input)
}

// relative shows a file path relative to the input, with forward slashes. A path that is not
// under the input stays as it is.
func (b *builder) relative(name string) string {
	rel, err := filepath.Rel(b.base, name)
	if name == "" || err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return name
	}
	return filepath.ToSlash(rel)
}

func (b *builder) controls(dp, fr model.ID) bool {
	record := b.dps[dp]
	return record != nil && containsRef(record.Controls, fr)
}

// Build derives the payload without changing any assessment. The records come from the run with
// the key active. A run for another key adds its snapshot to the payload.
func Build(runs []Run, active string) (Payload, error) {
	index := slices.IndexFunc(runs, func(run Run) bool { return run.Key == active })
	if index < 0 {
		return Payload{}, fmt.Errorf("no assessment for the operating context %q", active)
	}
	res := runs[index].Result
	if res.Snapshot == nil || res.Snapshot.Graph == nil {
		return Payload{}, errors.New("core assessment is blocked")
	}
	b := newBuilder(res)
	snapshots, contexts := b.snapshots(runs)
	leafFRs, leafDPs := assessment.LeafFRs(res.Snapshot), assessment.LeafDPs(res.Snapshot)
	texts := b.sourceTexts()
	payload := Payload{
		Language:     string(model.LanguageCore1),
		Fingerprint:  fingerprint(texts),
		Files:        b.files(),
		Design:       b.design(),
		Sources:      b.sources(),
		Workloads:    b.workloads(),
		Assumptions:  b.assumptions(),
		Contexts:     b.contexts(),
		Stakeholders: b.stakeholders(),
		Needs:        b.needRecords(),
		Constraints:  b.constraints(),
		FRs:          b.frRecords(idSet(leafFRs)),
		DPs:          b.dpRecords(idSet(leafDPs)),
		ActiveFRIDs:  b.activeFRs(),
		ActiveDPIDs:  b.activeDPs(),
		LeafFRIDs:    modelIDs(leafFRs),
		LeafDPIDs:    modelIDs(leafDPs),
		Decisions:    b.decisions(),
		Couplings:    b.couplings(),
		States:       b.states(),
		Modules:      b.moduleRecords(),
		Flows:        b.flows(),
		Scenarios:    b.scenarios(),
		PVs:          b.pvs(),
		Cells:        b.cells(),
		Expects:      b.expects(),
		Snapshots:    snapshots,
		Guide:        newGuide(),
		SourceTexts:  texts,
	}
	payload.Influences, payload.InactiveInfluences = b.influences()
	payload.Nav = b.nav(active, snapshots, contexts, payload.LeafFRIDs)
	return payload, nil
}

func idSet(ids []model.ID) map[model.ID]bool {
	set := make(map[model.ID]bool, len(ids))
	for _, id := range ids {
		set[id] = true
	}
	return set
}

// activeFRs lists the active FRs in authored order.
func (b *builder) activeFRs() []string {
	ids := make([]string, 0, len(b.core.FRs))
	for _, fr := range b.core.FRs {
		if b.res.Snapshot.ActiveFRs[fr.ID] {
			ids = append(ids, string(fr.ID))
		}
	}
	return ids
}

// activeDPs lists the active DPs in authored order.
func (b *builder) activeDPs() []string {
	ids := make([]string, 0, len(b.core.DPs))
	for _, dp := range b.core.DPs {
		if b.res.Snapshot.ActiveDPs[dp.ID] {
			ids = append(ids, string(dp.ID))
		}
	}
	return ids
}

// files returns the distinct file names of the authored records, sorted.
func (b *builder) files() []string {
	files := []string{}
	for _, declaration := range b.core.Declarations() {
		if name := b.relative(declaration.Range.Filename); name != "" && !slices.Contains(files, name) {
			files = append(files, name)
		}
	}
	slices.Sort(files)
	return files
}
