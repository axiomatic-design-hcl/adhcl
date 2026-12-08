package diagram

import (
	"regexp"
	"strings"
	"testing"
)

// colorLiteral matches a color that is written out instead of read from a theme token.
var colorLiteral = regexp.MustCompile(`#[0-9A-Fa-f]{3,8}\b|\b(?:rgba?|hsla?)\(|(?:^|[^-\w])(?:white|black)(?:[^-\w]|$)`)

// tokenSetHead matches the selector of a theme token set in the stylesheet.
var tokenSetHead = regexp.MustCompile(`(?m)^\s*:root(?:\[data-theme="[a-z]+"\])?\s*\{`)

// withoutTokenSets returns the stylesheet without the blocks that define the theme tokens.
func withoutTokenSets(t *testing.T, css string) string {
	t.Helper()
	var rest strings.Builder
	for {
		head := tokenSetHead.FindStringIndex(css)
		if head == nil {
			rest.WriteString(css)
			return rest.String()
		}
		end := strings.Index(css[head[1]:], "}")
		if end < 0 {
			t.Fatal("a token set has no closing brace")
		}
		rest.WriteString(css[:head[0]])
		css = css[head[1]+end+1:]
	}
}

func TestNoColorIsWrittenOutsideTheThemeTokens(t *testing.T) {
	// Given the stylesheet without its token sets, the app script, and the page template
	sources := map[string]string{
		"workbench.css":       withoutTokenSets(t, stylesheet),
		"workbench.js":        appScript,
		"workbench.html.tmpl": pageSource,
	}

	// When each is searched for written-out colors
	for name, text := range sources {
		for _, line := range strings.Split(text, "\n") {
			// Then none is found: every color comes from a token, so both themes cover the whole page
			if match := colorLiteral.FindString(line); match != "" {
				t.Errorf("%s: color %q outside the theme tokens: %s", name, strings.TrimSpace(match), strings.TrimSpace(line))
			}
		}
	}
}
