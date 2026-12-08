package diagram

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/axiomatic-design-hcl/adhcl/internal/validate"
)

func TestBuildEmbedsTheAdmittedTextOfEveryCoreFile(t *testing.T) {
	// Given a design split over two core files in a directory
	dir := t.TempDir()
	files := map[string]string{
		"b_rest.ad.hcl":   "dp \"x\" {\n  controls       = [fr.x]\n  responsibility = \"X\"\n  decision       = \"selected\"\n}\n",
		"a_design.ad.hcl": "design \"texts\" {\n  boundary = \"A design in two files.\"\n}\n\nneed \"n\" {\n  statement = \"A <need> & more.\"\n}\n\nfr \"x\" {\n  need      = [need.n]\n  statement = \"X\"\n}\n",
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	// When the payload is built from the directory
	payload := buildRecordsPayload(t, validate.Request{Path: dir, Profile: "source"})

	// Then it holds each file's exact text once, in file-name order, under the name that its records carry
	if len(payload.SourceTexts) != 2 || payload.SourceTexts[0].File != "a_design.ad.hcl" || payload.SourceTexts[1].File != "b_rest.ad.hcl" {
		t.Fatalf("source texts = %+v", payload.SourceTexts)
	}
	for _, source := range payload.SourceTexts {
		if source.Text != files[source.File] {
			t.Errorf("text of %s = %q, want %q", source.File, source.Text, files[source.File])
		}
	}
	if fr := findFR(t, payload, "fr.x"); fr.File != payload.SourceTexts[0].File {
		t.Errorf("fr.x file %q does not name a source text", fr.File)
	}
}

func TestSourceTextsLeaveOutTheManifestAndAttachments(t *testing.T) {
	// Given the example project with one core file and three attachments
	request := validate.Request{Path: filepath.Join("..", "..", "examples", "project", "model.ad.project.hcl"), Profile: "source"}

	// When its payload is built
	payload := buildRecordsPayload(t, request)

	// Then only the core file has a source text
	if len(payload.SourceTexts) != 1 || payload.SourceTexts[0].File != "design.ad.hcl" {
		t.Fatalf("source texts = %+v", payload.SourceTexts)
	}
	want, err := os.ReadFile(filepath.Join("..", "..", "examples", "project", "design.ad.hcl"))
	if err != nil {
		t.Fatal(err)
	}
	if payload.SourceTexts[0].Text != string(want) {
		t.Error("the text differs from the core file")
	}
}

func TestRecordsAndInfluencesSpanTheirWholeBlock(t *testing.T) {
	// Given an FR block on lines 9-13 and an influence block on lines 21-26
	request := writeRecordsFixture(t, "design \"span\" {\n  boundary = \"B\"\n}\n\nneed \"n\" {\n  statement = \"N\"\n}\n\nfr \"x\" {\n  need      = [need.n]\n  statement = \"X\"\n\n}\n\ndp \"x\" {\n  controls       = [fr.x]\n  responsibility = \"X\"\n  decision       = \"selected\"\n}\n\ninfluence {\n  from      = [dp.x]\n  to        = fr.x\n  effect    = \"material\"\n  mechanism = \"M\"\n}\n")

	// When the payload is built
	payload := buildRecordsPayload(t, request)

	// Then each record states its file and the first and the last line of its block
	fr := findFR(t, payload, "fr.x")
	lines := strings.Split(payload.SourceTexts[0].Text, "\n")
	if fr.Line != 9 || fr.EndLine != 13 || lines[fr.EndLine-1] != "}" {
		t.Errorf("fr.x spans %d-%d", fr.Line, fr.EndLine)
	}
	if len(payload.Influences) != 1 {
		t.Fatalf("influences = %+v", payload.Influences)
	}
	if inf := payload.Influences[0]; inf.File != fr.File || inf.Line != 21 || inf.EndLine != 26 {
		t.Errorf("influence at %s %d-%d", inf.File, inf.Line, inf.EndLine)
	}
}
