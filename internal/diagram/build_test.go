package diagram

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/axiomatic-design-hcl/adhcl/internal/validate"
)

func TestBuildRejectsBlockedActiveRun(t *testing.T) {
	// Given a run whose assessment is blocked
	runs := []Run{{Key: unconditionalKey, Result: validate.Result{}}}

	// When the payload is built for that run
	_, err := Build(runs, unconditionalKey)

	// Then the build fails with the blocked message
	if err == nil || !strings.Contains(err.Error(), "core assessment is blocked") {
		t.Fatalf("error = %v", err)
	}
}

func TestBuildRejectsMissingActiveRun(t *testing.T) {
	// Given runs that do not include the active key
	result := validate.Run(fixtureRequest("inherit.ad.hcl"))

	// When the payload is built for another key
	_, err := Build([]Run{{Key: unconditionalKey, Result: result}}, "context.missing")

	// Then the build fails
	if err == nil {
		t.Fatal("missing active run accepted")
	}
}

func TestBuildIncludesDesignAndFindings(t *testing.T) {
	// Given a design that lacks a scenario for its leaf requirement
	request := validate.Request{Path: "../../examples/minimal.ad.hcl", Profile: "source"}

	// When the payload is built
	payload := buildRecordsPayload(t, request)

	// Then it holds the design and a warning with a source location
	if payload.Design.ID != "design.thermostat" || payload.Design.Boundary == "" {
		t.Fatalf("design: %+v", payload.Design)
	}
	snapshot := jsonObject(t, payload)["snapshots"].(map[string]any)[unconditionalKey].(map[string]any)
	found := false
	for _, item := range snapshot["findings"].([]any) {
		finding := item.(map[string]any)
		if finding["code"] == "missing_leaf_scenario" && finding["severity"] == "warning" && finding["loc"] != "" {
			found = true
		}
	}
	if !found {
		t.Fatal("missing finding and source location")
	}
}

func TestBuildTakesRecordsFromTheActiveRunAndEmbedsEverySnapshot(t *testing.T) {
	// Given an unconditional run and a run for a declared context
	request := fixtureRequest("systems.ad.hcl")
	contextRequest := request
	contextRequest.Context = "context.normal"
	runs := []Run{
		{Key: unconditionalKey, Result: validate.Run(request)},
		{Key: "context.normal", Result: validate.Run(contextRequest)},
	}

	// When the payload is built with the context active
	payload, err := Build(runs, "context.normal")
	if err != nil {
		t.Fatal(err)
	}

	// Then the context opens first, and both snapshots are embedded
	if payload.Nav.DefaultContext != "context.normal" {
		t.Errorf("default context = %q", payload.Nav.DefaultContext)
	}
	for _, key := range []string{unconditionalKey, "context.normal"} {
		if _, ok := payload.Snapshots[key]; !ok {
			t.Errorf("snapshot %s missing", key)
		}
	}
	if len(payload.Nav.Contexts) != 2 {
		t.Errorf("navigation contexts = %+v", payload.Nav.Contexts)
	}
}

func TestBuildListsBlockedContextAsUnavailable(t *testing.T) {
	// Given a run for a context whose assessment is blocked
	request := fixtureRequest("systems.ad.hcl")
	runs := []Run{
		{Key: unconditionalKey, Result: validate.Run(request)},
		{Key: "context.normal", Result: validate.Result{}},
	}

	// When the payload is built with the unconditional run active
	payload, err := Build(runs, unconditionalKey)
	if err != nil {
		t.Fatal(err)
	}

	// Then the blocked context is unavailable and has no snapshot
	if _, ok := payload.Snapshots["context.normal"]; ok {
		t.Error("a blocked context has a snapshot")
	}
	for _, context := range payload.Nav.Contexts {
		if context.Key == "context.normal" && context.Available {
			t.Errorf("blocked context is available: %+v", context)
		}
	}
}

func payloadBytes(t *testing.T, request validate.Request) []byte {
	t.Helper()
	payload := buildRecordsPayload(t, request)
	data, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestPayloadBytesAreDeterministic(t *testing.T) {
	// Given the same design assessed twice
	request := fixtureRequest("systems.ad.hcl")

	// When the payload is built and encoded each time
	first, second := payloadBytes(t, request), payloadBytes(t, request)

	// Then the bytes are equal
	if !bytes.Equal(first, second) {
		t.Fatal("payload bytes differ between builds")
	}
}

func TestPayloadKeysFollowTheContractOrder(t *testing.T) {
	// Given an encoded payload
	data := payloadBytes(t, fixtureRequest("inherit.ad.hcl"))

	// When the top-level keys are read in encoded order
	decoder := json.NewDecoder(bytes.NewReader(data))
	if _, err := decoder.Token(); err != nil {
		t.Fatal(err)
	}
	var keys []string
	for decoder.More() {
		token, err := decoder.Token()
		if err != nil {
			t.Fatal(err)
		}
		keys = append(keys, token.(string))
		var skipped json.RawMessage
		if err := decoder.Decode(&skipped); err != nil {
			t.Fatal(err)
		}
	}

	// Then they follow the order of the contract
	want := []string{"language", "fingerprint", "files", "design", "sources", "workloads", "assumptions", "contexts", "stakeholders", "needs", "constraints", "frs", "dps", "active_fr_ids", "active_dp_ids", "leaf_fr_ids", "leaf_dp_ids", "decisions", "couplings", "states", "modules", "flows", "scenarios", "pvs", "influences", "inactive_influences", "cells", "expects", "snapshots", "nav", "guide", "source_texts"}
	if strings.Join(keys, " ") != strings.Join(want, " ") {
		t.Errorf("keys = %v\nwant   %v", keys, want)
	}
}

const hostileModel = `
design "escape" {
  boundary = "A design whose text tries to break out of the page."
}

source "doc" {
  title = "Line\u2028break & <b>bold</b>"
}

need "n" {
  statement = "</script><script>alert(1)</script><!--"
}

fr "x" {
  need      = [need.n]
  statement = "X"
}

dp "x" {
  controls       = [fr.x]
  responsibility = "X"
  decision       = "selected"
}
`

func TestRenderKeepsModelTextInsideThePayload(t *testing.T) {
	// Given model text with a script end tag, an HTML comment opener, and U+2028
	payload := buildRecordsPayload(t, writeRecordsFixture(t, hostileModel))

	// When the page is rendered
	var page bytes.Buffer
	if err := Render(&page, payload); err != nil {
		t.Fatal(err)
	}

	// Then the page has no more script tags than its template, and the payload holds the escaped text
	if opened, closed := strings.Count(page.String(), "<script"), strings.Count(page.String(), "</script"); opened != 2 || closed != 2 {
		t.Errorf("script tags: %d opened, %d closed, want 2 and 2", opened, closed)
	}
	for _, want := range []string{`\u003c/script\u003e\u003cscript\u003ealert(1)`, `\u2028`, `\u0026`, `\u003c!--`} {
		if !strings.Contains(page.String(), want) {
			t.Errorf("page lacks the escaped text %s", want)
		}
	}
	if strings.ContainsRune(page.String(), '\u2028') {
		t.Error("page contains a raw U+2028")
	}
}

func TestRenderIsDeterministicAndHoldsTheTitle(t *testing.T) {
	// Given one payload
	payload := buildRecordsPayload(t, fixtureRequest("inherit.ad.hcl"))

	// When it is rendered twice
	var first, second bytes.Buffer
	if err := Render(&first, payload); err != nil {
		t.Fatal(err)
	}
	if err := Render(&second, payload); err != nil {
		t.Fatal(err)
	}

	// Then the pages are equal, and the title comes from the navigation
	if !bytes.Equal(first.Bytes(), second.Bytes()) {
		t.Fatal("page bytes differ between renders")
	}
	if !strings.Contains(first.String(), "<title>design.inherit · adhcl workbench</title>") {
		t.Error("page lacks the title")
	}
}
