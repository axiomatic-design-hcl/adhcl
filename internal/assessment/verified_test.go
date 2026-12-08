package assessment

import (
	"testing"

	"github.com/axiomatic-design-hcl/adhcl/internal/model"
	"github.com/axiomatic-design-hcl/adhcl/internal/selection"
)

// verifiedTestModel has four criteria on one FR. A scenario under context.lab with steps
// verifies one, a scenario without steps verifies another, and an unconditional scenario with
// steps verifies the last two, one of which holds only under context.lab.
const verifiedTestModel = `context "lab" {
  description = "Controlled test bench."
}

fr "capture" {
  need      = [need.record_payments]
  statement = "Capture each accepted payment."

  criterion "durable" {
    statement = "A captured payment survives a restart."
  }

  criterion "fast" {
    statement = "A payment is captured within the agreed time."
  }

  criterion "audited" {
    statement = "Each captured payment leaves an audit entry."
  }

  criterion "lab_only" {
    statement = "The bench clock stays within one second of the reference."
    under     = context.lab
  }
}

dp "writer" {
  controls       = [fr.capture]
  responsibility = "Write the captured payment."
  decision       = "selected"
}

scenario "restart_check" {
  kind     = "operational"
  verifies = [fr.capture.criterion.durable]
  steps    = ["Capture a payment, restart the service, and read the payment back."]
  under    = context.lab
}

scenario "speed_check" {
  kind     = "operational"
  verifies = [fr.capture.criterion.fast]
}

scenario "audit_check" {
  kind     = "operational"
  verifies = [fr.capture.criterion.audited, fr.capture.criterion.lab_only]
  steps    = ["Capture a payment and read its audit entry."]
}
`

func TestVerifiedCriteriaFollowTheSelectedContext(t *testing.T) {
	// Given a scenario under a context and an unconditional scenario, both with steps.
	source := hierarchyTestDesign + verifiedTestModel
	_, labSnapshot := cellsBuild(t, source, selection.Request{Context: "context.lab"})
	_, defaultSnapshot := cellsBuild(t, source, selection.Request{})

	// When the verified criteria are listed for each snapshot.
	underLab := VerifiedCriteria(labSnapshot)
	withoutContext := VerifiedCriteria(defaultSnapshot)

	// Then the scoped scenario and the scoped criterion count only in the lab snapshot.
	leavesTestRequireIDs(t, "lab criteria", underLab,
		"fr.capture.criterion.durable", "fr.capture.criterion.audited", "fr.capture.criterion.lab_only")
	leavesTestRequireIDs(t, "default criteria", withoutContext, "fr.capture.criterion.audited")
}

func TestVerifiedCriteriaIgnoreScenariosWithoutSteps(t *testing.T) {
	// Given a scenario that names a criterion but has no steps.
	_, snapshot := cellsBuild(t, hierarchyTestDesign+verifiedTestModel, selection.Request{Context: "context.lab"})

	// When the verified criteria are listed.
	got := VerifiedCriteria(snapshot)

	// Then that criterion is not verified.
	for _, id := range got {
		if id == model.ID("fr.capture.criterion.fast") {
			t.Fatalf("verified criteria %v include fr.capture.criterion.fast, want it absent", got)
		}
	}
}

func TestVerifiedCriteriaIsEmptyWithoutScenarios(t *testing.T) {
	// Given a design with no scenario.
	snapshot := hierarchyTestSnapshot(t, hierarchyTestDesign, hierarchyTestStoreTree)

	// When the verified criteria are listed.
	got := VerifiedCriteria(snapshot)

	// Then the list is empty and not nil, so that it encodes as an empty JSON list.
	if got == nil || len(got) != 0 {
		t.Fatalf("verified criteria = %#v, want an empty non-nil list", got)
	}
}
