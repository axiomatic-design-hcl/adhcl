package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	modelDataOpen         = `<script id="model-data" type="application/json">`
	svgNamespace          = "http://www.w3.org/2000/svg"
	unconditionalSnapshot = "unconditional"
	selfModelContextA     = "context.semantic_changes"
	selfModelContextB     = "context.process_failure"
	selfModelCandidate    = "decision.assessment_contracts.candidate.go_hcl_target"
)

// readingLinks are the only network addresses that a page may name: the further reading of its guide.
var readingLinks = []string{
	"https://axiomatic-design-hcl.github.io/learn.html#lesson-1-the-idea-behind-axiomatic-design",
	"https://en.wikipedia.org/wiki/Axiomatic_design",
	"https://scispace.com/papers/design-of-software-systems-based-on-axiomatic-design-1cll9pq68v",
	"https://scispace.com/papers/axiomatic-design-theory-for-systems-2ew81efl0d",
	"https://scispace.com/papers/axiomatic-design-advances-and-applications-41lnfhtghu",
	"https://github.com/axiomatic-design-hcl/spec/blob/main/docs/language.md",
}

// workbenchPayload holds the payload fields that the acceptance cases read.
type workbenchPayload struct {
	Contexts []struct {
		ID string `json:"id"`
	} `json:"contexts"`
	Snapshots map[string]struct {
		ContextID string                 `json:"context_id"`
		Matrices  map[string]matrixCycle `json:"matrices"`
		Master    matrixCycle            `json:"master"`
	} `json:"snapshots"`
	Nav struct {
		DefaultContext string `json:"default_context"`
		Contexts       []struct {
			Key       string `json:"key"`
			Available bool   `json:"available"`
		} `json:"contexts"`
	} `json:"nav"`
}

type matrixCycle struct {
	HasKnownCycle bool `json:"has_known_cycle"`
}

// requireWorkbenchPage checks the structure of the page and returns its decoded payload.
func requireWorkbenchPage(t *testing.T, page string) workbenchPayload {
	t.Helper()
	if n := strings.Count(page, modelDataOpen); n != 1 {
		t.Fatalf("page has %d model-data scripts", n)
	}
	if n := strings.Count(page, "<noscript>"); n != 1 {
		t.Fatalf("page has %d noscript elements", n)
	}
	if !strings.Contains(page, "Content-Security-Policy") || !strings.Contains(page, "default-src 'none'") {
		t.Fatal("page has no restrictive content security policy")
	}
	external := strings.ReplaceAll(page, svgNamespace, "")
	for _, link := range readingLinks {
		external = strings.ReplaceAll(external, link, "")
	}
	if strings.Contains(external, "http://") || strings.Contains(external, "https://") {
		t.Fatal("page names a network address other than the reading links of its guide")
	}
	start := strings.Index(page, modelDataOpen) + len(modelDataOpen)
	end := strings.Index(page[start:], "</script>")
	if end < 0 {
		t.Fatal("model-data script is not closed")
	}
	var payload workbenchPayload
	if err := json.Unmarshal([]byte(page[start:start+end]), &payload); err != nil {
		t.Fatalf("payload is not JSON: %v", err)
	}
	return payload
}

func acceptanceWorkbench(t *testing.T, binary string) {
	// Given the example models, including a project given by manifest and by directory
	inputs := []string{
		repoPath(t, "examples", "architecture.ad.hcl"),
		repoPath(t, "examples", "minimal.ad.hcl"),
		repoPath(t, "examples", "project", "model.ad.project.hcl"),
		repoPath(t, "examples", "project"),
	}
	dir := t.TempDir()
	for _, input := range inputs {
		// When the page is written to standard output and over an existing file
		got := runCLI(t, binary, "", "diagram", input)
		target := writeFile(t, dir, "page.html", "old")
		replaced := runCLI(t, binary, "", "diagram", "-o", target, input)

		// Then both runs succeed quietly and the file holds the same page
		requireExit(t, got, 0)
		requireExit(t, replaced, 0)
		if got.stderr != "" || replaced.stderr != "" || replaced.stdout != "" {
			t.Fatalf("%s: unexpected output: %q %q", input, got.stderr, replaced.stderr)
		}
		if readFile(t, target) != got.stdout {
			t.Fatalf("%s: -o did not replace the file with the page", input)
		}
		payload := requireWorkbenchPage(t, got.stdout)
		if payload.Nav.DefaultContext != unconditionalSnapshot {
			t.Fatalf("%s: default context is %q", input, payload.Nav.DefaultContext)
		}
	}

	// Given a model without contexts
	// When its page is written
	minimal := requireWorkbenchPage(t, runCLI(t, binary, "", "diagram", repoPath(t, "examples", "minimal.ad.hcl")).stdout)

	// Then it has one snapshot and no known cycle
	if len(minimal.Snapshots) != 1 || len(minimal.Nav.Contexts) != 1 {
		t.Fatalf("minimal model has %d snapshots and %d contexts", len(minimal.Snapshots), len(minimal.Nav.Contexts))
	}
	snapshot, ok := minimal.Snapshots[unconditionalSnapshot]
	if !ok {
		t.Fatal("minimal model has no unconditional snapshot")
	}
	for scope, matrix := range snapshot.Matrices {
		if matrix.HasKnownCycle {
			t.Errorf("minimal scope %s has a cycle", scope)
		}
	}
	if snapshot.Master.HasKnownCycle {
		t.Error("minimal master matrix has a cycle")
	}

	// Given a candidate and a context of the self-description model
	self := repoPath(t, "testdata", "spec", "examples", "requirements_hcl.ad.hcl")

	// When the page is written with both selected
	got := runCLI(t, binary, "", "diagram", "--candidate", selfModelCandidate, "--context", selfModelContextA, self)

	// Then the run succeeds quietly and the context opens first
	requireExit(t, got, 0)
	if got.stderr != "" {
		t.Fatalf("unexpected stderr: %s", got.stderr)
	}
	if payload := requireWorkbenchPage(t, got.stdout); payload.Nav.DefaultContext != selfModelContextA {
		t.Fatalf("default context is %q", payload.Nav.DefaultContext)
	}
}

func acceptanceWorkbenchContexts(t *testing.T, binary string) {
	// Given a model that declares one usable context and one whose workload disagrees with the design
	self := repoPath(t, "testdata", "spec", "examples", "requirements_hcl.ad.hcl")

	// When the page is written without and with --context for the usable context
	plain := runCLI(t, binary, "", "diagram", self)
	selected := runCLI(t, binary, "", "diagram", "--context", selfModelContextA, self)

	// Then the usable context has a snapshot and the blocked context is listed as unavailable
	requireExit(t, plain, 0)
	requireExit(t, selected, 0)
	for name, page := range map[string]string{"without --context": plain.stdout, "with --context": selected.stdout} {
		payload := requireWorkbenchPage(t, page)
		if len(payload.Contexts) != 2 || len(payload.Snapshots) != 2 {
			t.Fatalf("%s: got %d snapshots and %d contexts", name, len(payload.Snapshots), len(payload.Contexts))
		}
		if _, ok := payload.Snapshots[unconditionalSnapshot]; !ok {
			t.Errorf("%s: missing unconditional snapshot", name)
		}
		if snapshot, ok := payload.Snapshots[selfModelContextA]; !ok || snapshot.ContextID != selfModelContextA {
			t.Errorf("%s: missing snapshot for %s", name, selfModelContextA)
		}
		if _, ok := payload.Snapshots[selfModelContextB]; ok {
			t.Errorf("%s: blocked context %s has a snapshot", name, selfModelContextB)
		}
		requireContextAvailability(t, name, payload, selfModelContextA, true)
		requireContextAvailability(t, name, payload, selfModelContextB, false)
	}
	if got := requireWorkbenchPage(t, plain.stdout).Nav.DefaultContext; got != unconditionalSnapshot {
		t.Errorf("default context is %q without --context", got)
	}
	if got := requireWorkbenchPage(t, selected.stdout).Nav.DefaultContext; got != selfModelContextA {
		t.Errorf("default context is %q with --context", got)
	}
}

// requireContextAvailability checks the availability that nav.contexts reports for one key.
func requireContextAvailability(t *testing.T, name string, payload workbenchPayload, key string, want bool) {
	t.Helper()
	for _, entry := range payload.Nav.Contexts {
		if entry.Key == key {
			if entry.Available != want {
				t.Errorf("%s: context %s available = %t, want %t", name, key, entry.Available, want)
			}
			return
		}
	}
	t.Errorf("%s: nav.contexts has no entry for %s", name, key)
}

func acceptanceDiagramUnknownContext(t *testing.T, binary string) {
	// Given an existing output file and a context that the model does not declare
	model := repoPath(t, "examples", "architecture.ad.hcl")
	target := writeFile(t, t.TempDir(), "existing.html", "original")

	// When the page is requested for that context
	got := runCLI(t, binary, "", "diagram", "--context", "context.missing", "-o", target, model)

	// Then the command reports the blocked assessment and writes nothing
	requireExit(t, got, 1)
	if got.stdout != "" || got.stderr == "" || readFile(t, target) != "original" {
		t.Fatal("unknown context changed output")
	}
}

func acceptanceDiagram(t *testing.T, binary string) {
	model := repoPath(t, "examples", "architecture.ad.hcl")
	first := runCLI(t, binary, "", "diagram", model)
	requireExit(t, first, 0)
	if first.stderr != "" || !strings.HasPrefix(first.stdout, "<!doctype html>") {
		t.Fatalf("unexpected output: %s", first.stderr)
	}
	requireWorkbenchPage(t, first.stdout)
	second := runCLI(t, binary, "", "diagram", model)
	if first.stdout != second.stdout {
		t.Fatal("output is not deterministic")
	}
	dir := t.TempDir()
	for _, flag := range []string{"-o", "--output", "--output="} {
		target := filepath.Join(dir, "page.html")
		if err := os.WriteFile(target, []byte("old"), 0600); err != nil {
			t.Fatal(err)
		}
		args := []string{"diagram"}
		if flag == "--output=" {
			args = append(args, flag+target)
		} else {
			args = append(args, flag, target)
		}
		args = append(args, model)
		got := runCLI(t, binary, "", args...)
		requireExit(t, got, 0)
		if got.stdout != "" || readFile(t, target) != first.stdout {
			t.Fatalf("%s did not deliver the page", flag)
		}
	}
	missing := filepath.Join(dir, "missing", "out.html")
	got := runCLI(t, binary, "", "diagram", "-o", missing, model)
	requireExit(t, got, 1)
	if !strings.Contains(got.stderr, missing) {
		t.Fatalf("missing path in error: %s", got.stderr)
	}
	bad := writeFile(t, dir, "bad.ad.hcl", "design {\n")
	target := writeFile(t, dir, "existing.html", "original")
	got = runCLI(t, binary, "", "diagram", "-o", target, bad)
	requireExit(t, got, 1)
	if got.stdout != "" || got.stderr == "" || readFile(t, target) != "original" {
		t.Fatal("blocked assessment changed output")
	}
	for _, args := range [][]string{{"diagram"}, {"diagram", "-o"}, {"diagram", "-o", "x", "--output=y", model}, {"validate", "-o", "x", model}} {
		requireExit(t, runCLI(t, binary, "", args...), 2)
	}
	if f, err := os.OpenFile("/dev/full", os.O_WRONLY, 0); err == nil {
		defer f.Close()
		requireExit(t, execCLI(t, binary, "", f, "diagram", model), 1)
	}
	expectation := "\nexpect \"receipt_order\" {\n scope = design.receipt\n classification = \"decoupled\"\n order = [dp.exact_addition, dp.amount_admission]\n}\n"
	path := writeFile(t, dir, "expectation.ad.hcl", readFile(t, starterPath(t, "design.ad.hcl"))+expectation)
	got = runCLI(t, binary, "", "diagram", path)
	requireExit(t, got, 0)
	if !strings.Contains(got.stdout, "failed_expectation") {
		t.Fatal("missing failed expectation")
	}
	for _, input := range []string{repoPath(t, "examples", "project", "model.ad.project.hcl"), repoPath(t, "examples", "project")} {
		got = runCLI(t, binary, "", "diagram", input)
		requireExit(t, got, 0)
		report := runCLI(t, binary, "", "validate", input)
		for _, code := range findingCodes(report.stdout) {
			if !strings.Contains(got.stdout, code) {
				t.Errorf("%s: missing %s", input, code)
			}
		}
	}
	self := repoPath(t, "testdata", "spec", "examples", "requirements_hcl.ad.hcl")
	candidate := "decision.assessment_contracts.candidate.go_hcl_target"
	context := "context.semantic_changes"
	got = runCLI(t, binary, "", "diagram", "--candidate", candidate, "--context", context, self)
	requireExit(t, got, 0)
	if !strings.Contains(got.stdout, candidate) || !strings.Contains(got.stdout, context) {
		t.Fatal("selected candidate or context missing")
	}
}
