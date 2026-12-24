package diagram

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/axiomatic-design-hcl/adhcl/internal/validate"
)

const svgNamespace = "http://www.w3.org/2000/svg"

// readingLinks are the only network addresses that the page itself may name. The guide shows
// them as links to read further; nothing is loaded from them.
var readingLinks = []string{
	"https://axiomatic-design-hcl.github.io/learn.html#lesson-1-the-idea-behind-axiomatic-design",
	"https://en.wikipedia.org/wiki/Axiomatic_design",
	"https://scispace.com/papers/design-of-software-systems-based-on-axiomatic-design-1cll9pq68v",
	"https://scispace.com/papers/axiomatic-design-theory-for-systems-2ew81efl0d",
	"https://scispace.com/papers/axiomatic-design-advances-and-applications-41lnfhtghu",
	"https://github.com/axiomatic-design-hcl/spec/blob/main/docs/language.md",
}

// scriptHostileModel carries text that would end the payload script element or break
// the JavaScript parser if it reached the page unescaped.
const scriptHostileModel = `
design "escape" {
  boundary = "A design whose text tries to break out of the page."
}

source "doc" {
  title = "Line\u2028break"
}

need "n" {
  statement = "</script><script>alert(1)</script>"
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

func renderPage(t *testing.T, request validate.Request) string {
	t.Helper()
	var page bytes.Buffer
	if err := Render(&page, buildRecordsPayload(t, request)); err != nil {
		t.Fatal(err)
	}
	return page.String()
}

func selfContainmentRequests() map[string]validate.Request {
	root := filepath.Join("..", "..")
	return map[string]validate.Request{
		"architecture": {Path: filepath.Join(root, "examples", "architecture.ad.hcl"), Profile: "source"},
		"minimal":      {Path: filepath.Join(root, "examples", "minimal.ad.hcl"), Profile: "source"},
		"systems":      fixtureRequest("systems.ad.hcl"),
	}
}

func TestRenderTwiceGivesIdenticalBytes(t *testing.T) {
	for name, request := range selfContainmentRequests() {
		t.Run(name, func(t *testing.T) {
			// Given one payload
			payload := buildRecordsPayload(t, request)

			// When it is rendered twice
			var first, second bytes.Buffer
			if err := Render(&first, payload); err != nil {
				t.Fatal(err)
			}
			if err := Render(&second, payload); err != nil {
				t.Fatal(err)
			}

			// Then both pages have the same bytes
			if !bytes.Equal(first.Bytes(), second.Bytes()) {
				t.Fatal("page bytes differ between renders")
			}
		})
	}
}

func TestRenderedPageHasOnePayloadScriptOneNoscriptAndAContentSecurityPolicy(t *testing.T) {
	for name, request := range selfContainmentRequests() {
		t.Run(name, func(t *testing.T) {
			// Given a rendered page
			page := renderPage(t, request)

			// When its fixed elements are counted
			payloadScripts := strings.Count(page, `<script id="model-data"`)
			noscripts := strings.Count(page, "<noscript")

			// Then it has one payload script, one noscript notice, and a policy that denies every fetch by default
			if payloadScripts != 1 {
				t.Errorf("payload scripts = %d, want 1", payloadScripts)
			}
			if noscripts != 1 {
				t.Errorf("noscript elements = %d, want 1", noscripts)
			}
			if !strings.Contains(page, `http-equiv="Content-Security-Policy"`) || !strings.Contains(page, "default-src 'none'") {
				t.Error("page lacks a Content-Security-Policy meta tag with default-src 'none'")
			}
		})
	}
}

func TestRenderedPageReferencesNothingOutsideItself(t *testing.T) {
	forbidden := []string{"<link", "@import", "url(http", `src="http`, `href="http`}
	for name, request := range selfContainmentRequests() {
		t.Run(name, func(t *testing.T) {
			// Given a rendered page
			page := renderPage(t, request)

			// When the page is searched for external references
			var found []string
			for _, text := range forbidden {
				if strings.Contains(page, text) {
					found = append(found, text)
				}
			}
			remaining := strings.ReplaceAll(page, svgNamespace, "")
			for _, link := range readingLinks {
				if n := strings.Count(remaining, link); n != 1 {
					t.Errorf("page names %s %d times, want once in the guide", link, n)
				}
				remaining = strings.ReplaceAll(remaining, link, "")
			}

			// Then it has none, and the only addresses are the SVG namespace and the reading links
			if len(found) > 0 {
				t.Errorf("page has external references: %q", found)
			}
			if strings.Contains(remaining, "http://") {
				t.Error("page has http:// text other than the SVG namespace")
			}
			if strings.Contains(remaining, "https://") {
				t.Error("page has https:// text other than the reading links")
			}
		})
	}
}

func TestRenderEscapesHostileModelText(t *testing.T) {
	// Given a need statement that ends a script element and a source title with U+2028
	request := writeRecordsFixture(t, scriptHostileModel)

	// When the page is rendered
	page := renderPage(t, request)

	// Then the page closes only the script elements of its template, and the payload holds the escapes
	if got, want := strings.Count(page, "</script"), strings.Count(pageSource, "</script"); got != want {
		t.Errorf("script end tags = %d, want %d (the template's)", got, want)
	}
	if got, want := strings.Count(page, "<script"), strings.Count(pageSource, "<script"); got != want {
		t.Errorf("script start tags = %d, want %d (the template's)", got, want)
	}
	for _, want := range []string{`\u003c/script\u003e\u003cscript\u003ealert(1)`, `\u2028`} {
		if !strings.Contains(page, want) {
			t.Errorf("page lacks the escaped text %s", want)
		}
	}
	if strings.ContainsRune(page, '\u2028') {
		t.Error("page contains a raw U+2028")
	}
}
