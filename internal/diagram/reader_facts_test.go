package diagram

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/axiomatic-design-hcl/adhcl/internal/validate"
)

const readerFactsModel = `
design "reader" {
  boundary = "Two mechanisms that affect each other."
}

need "n" {
  statement = "N"
}

fr "a" {
  need      = [need.n]
  statement = "A"
}

fr "b" {
  need      = [need.n]
  statement = "B"
}

dp "a" {
  controls       = [fr.a]
  responsibility = "A"
  decision       = "selected"
}

dp "b" {
  controls       = [fr.b]
  responsibility = "B"
  decision       = "selected"
}

cells "rest" {
  scope    = design.reader
  unlisted = "none"
  because  = "Nothing else is shared."
}

influence {
  from      = [dp.a]
  to        = fr.a
  effect    = "material"
  mechanism = "A directly."
}

influence {
  from      = [dp.b]
  to        = fr.b
  effect    = "material"
  mechanism = "B directly."
}

influence {
  from             = [dp.a]
  to               = fr.b
  effect           = "material"
  mechanism        = "A feeds B."
  mechanism_source = "source"
  source           = "section 2"
}

influence {
  from      = [dp.b]
  to        = fr.a
  effect    = "material"
  mechanism = "B feeds A."
}

expect "top" {
  scope          = design.reader
  classification = "coupled"
}
`

func TestPayloadHoldsDefaultCellsExpectationsAndTheLanguage(t *testing.T) {
	// Given a design with a default for unlisted cells, an expectation, and a source locator
	request := writeRecordsFixture(t, readerFactsModel)

	// When the payload is built
	payload := buildRecordsPayload(t, request)

	// Then the default cells and the expectation are records with a source location
	if len(payload.Cells) != 1 || payload.Cells[0].Scope != "design.reader" || payload.Cells[0].Unlisted != "none" || payload.Cells[0].Because != "Nothing else is shared." || payload.Cells[0].BlockType != "cells" || payload.Cells[0].Line == 0 {
		t.Errorf("cells = %+v", payload.Cells)
	}
	if len(payload.Expects) != 1 || payload.Expects[0].Scope != "design.reader" || payload.Expects[0].Classification != "coupled" || payload.Expects[0].BlockType != "expect" || payload.Expects[0].Order != nil {
		t.Errorf("expects = %+v", payload.Expects)
	}
	// And the influence keeps its locator, and the payload names the language contract
	if payload.Influences[2].SourceLocator != "section 2" {
		t.Errorf("influence = %+v", payload.Influences[2])
	}
	if payload.Language != "requirements_hcl/core/1" {
		t.Errorf("language = %q", payload.Language)
	}
}

func TestMatrixHoldsStagesAndOneTrialForEachCrossInfluence(t *testing.T) {
	// Given a design whose two mechanisms form a cycle
	payload := buildRecordsPayload(t, writeRecordsFixture(t, readerFactsModel))

	// When its top matrix is read
	matrix := payload.Snapshots[unconditionalKey].Matrices["design.reader"]

	// Then the cycle is one stage
	if len(matrix.Stages) != 1 || !slices.Equal(matrix.Stages[0], []string{"dp.a", "dp.b"}) {
		t.Errorf("stages = %v", matrix.Stages)
	}
	// And each cross influence has a trial that breaks the cycle, while the diagonal has none
	if len(matrix.Trials) != 2 {
		t.Fatalf("trials = %+v", matrix.Trials)
	}
	for _, trial := range matrix.Trials {
		if trial.Classification != "decoupled" || len(trial.Cycles) != 0 || len(trial.OrderedDPs) != 2 || len(trial.OrderedFRs) != 2 {
			t.Errorf("trial = %+v", trial)
		}
		if trial.FromDP == "dp.a" && (trial.ToFR != "fr.b" || trial.OrderedDPs[0] != "dp.b") {
			t.Errorf("trial = %+v, want dp.b first without dp.a on fr.b", trial)
		}
	}
}

func TestMatrixTrialsLeaveOutUnknownAndMasterCells(t *testing.T) {
	// Given a design with one unknown and one known cross influence
	text := strings.Replace(readerFactsModel, "effect    = \"material\"\n  mechanism = \"B feeds A.\"", "effect    = \"unknown\"", 1)
	text = text[:strings.Index(text, "expect ")]
	payload := buildRecordsPayload(t, writeRecordsFixture(t, text))

	// When its matrices are read
	snapshot := payload.Snapshots[unconditionalKey]

	// Then only the known cross influence has a trial, and the scope stays unresolved in it
	trials := snapshot.Matrices["design.reader"].Trials
	if len(trials) != 1 || trials[0].FromDP != "dp.a" || trials[0].Classification != "unresolved" {
		t.Errorf("trials = %+v", trials)
	}
	// And the whole-system matrix, which repeats these cells, has no trials
	if len(snapshot.Master.Trials) != 0 {
		t.Errorf("master trials = %+v", snapshot.Master.Trials)
	}
}

func TestFingerprintFollowsTheSourceTexts(t *testing.T) {
	// Given the payload of one design file
	request := writeRecordsFixture(t, readerFactsModel)
	first := buildRecordsPayload(t, request)

	// When the file is assessed again without and then with a changed comment
	again := buildRecordsPayload(t, request)
	if err := os.WriteFile(request.Path, []byte(readerFactsModel+"# A comment.\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	changed := buildRecordsPayload(t, validate.Request{Path: request.Path, Profile: "source"})

	// Then the fingerprint has 12 hexadecimal digits and changes only with the text
	if len(first.Fingerprint) != 12 || strings.Trim(first.Fingerprint, "0123456789abcdef") != "" {
		t.Errorf("fingerprint = %q", first.Fingerprint)
	}
	if again.Fingerprint != first.Fingerprint || changed.Fingerprint == first.Fingerprint {
		t.Errorf("fingerprints = %q, %q, %q", first.Fingerprint, again.Fingerprint, changed.Fingerprint)
	}
}
