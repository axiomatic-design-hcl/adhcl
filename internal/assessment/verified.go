package assessment

import (
	"github.com/axiomatic-design-hcl/adhcl/internal/model"
	"github.com/axiomatic-design-hcl/adhcl/internal/selection"
)

// VerifiedCriteria lists the applicable criteria of the active FRs that an applicable scenario
// with steps verifies, in authored order. A scenario without steps verifies nothing. A scenario
// or a criterion that is conditional on a context counts only when the snapshot applies it.
// The list is empty, never nil.
func VerifiedCriteria(snapshot *selection.Snapshot) []model.ID {
	checker := newProfileChecker(snapshot)
	named := checker.namedByVerifyingScenarios()
	verified := make([]model.ID, 0, len(named))
	for i := range checker.core.FRs {
		fr := &checker.core.FRs[i]
		if !snapshot.ActiveFRs[fr.ID] {
			continue
		}
		for _, criterion := range checker.applicableCriteria(fr) {
			if named[criterion] {
				verified = append(verified, criterion)
			}
		}
	}
	return verified
}

// namedByVerifyingScenarios collects the IDs that the applicable scenarios with steps verify.
func (c *profileChecker) namedByVerifyingScenarios() map[model.ID]bool {
	named := make(map[model.ID]bool)
	for i := range c.core.Scenarios {
		scenario := &c.core.Scenarios[i]
		if len(scenario.Steps.Items) == 0 || !c.applies(scenario.Under) {
			continue
		}
		for _, ref := range scenario.Verifies.Items {
			named[ref.Target] = true
		}
	}
	return named
}
