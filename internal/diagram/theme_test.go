package diagram

import (
	"math"
	"regexp"
	"strconv"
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

// tokenDeclaration matches one custom property declaration of a token set.
var tokenDeclaration = regexp.MustCompile(`--([a-z0-9-]+):\s*([^;]+);`)

// themeTokens returns the declarations of the token set whose selector is head.
func themeTokens(t *testing.T, head string) map[string]string {
	t.Helper()
	start := strings.Index(stylesheet, head)
	if start < 0 {
		t.Fatalf("the stylesheet has no %s token set", head)
	}
	block := stylesheet[start:]
	block = block[:strings.Index(block, "}")]
	tokens := map[string]string{}
	for _, match := range tokenDeclaration.FindAllStringSubmatch(block, -1) {
		tokens[match[1]] = strings.TrimSpace(match[2])
	}
	return tokens
}

func lightTokens(t *testing.T) map[string]string { return themeTokens(t, ":root {") }
func darkTokens(t *testing.T) map[string]string {
	return themeTokens(t, `:root[data-theme="dark"] {`)
}

// luminance is the WCAG relative luminance of a #RRGGBB color.
func luminance(t *testing.T, hex string) float64 {
	t.Helper()
	value, err := strconv.ParseUint(strings.TrimPrefix(hex, "#"), 16, 32)
	if err != nil || len(hex) != 7 {
		t.Fatalf("%q is not a #RRGGBB color", hex)
	}
	channel := func(shift uint) float64 {
		c := float64((value>>shift)&0xFF) / 255
		if c <= 0.03928 {
			return c / 12.92
		}
		return math.Pow((c+0.055)/1.055, 2.4)
	}
	return 0.2126*channel(16) + 0.7152*channel(8) + 0.0722*channel(0)
}

func contrast(t *testing.T, a, b string) float64 {
	la, lb := luminance(t, a), luminance(t, b)
	return (math.Max(la, lb) + 0.05) / (math.Min(la, lb) + 0.05)
}

func TestBothThemesDefineEveryColorToken(t *testing.T) {
	// Given the light and the dark token sets
	light, dark := lightTokens(t), darkTokens(t)

	// When the color tokens of each are compared
	isColor := func(value string) bool { return strings.Contains(value, "#") || strings.Contains(value, "rgba(") }

	// Then each color token of one theme is defined by the other
	for name, value := range light {
		if _, ok := dark[name]; isColor(value) && !ok {
			t.Errorf("the dark theme does not define --%s", name)
		}
	}
	for name := range dark {
		if _, ok := light[name]; !ok {
			t.Errorf("the light theme does not define --%s", name)
		}
	}
}

func TestThemeTokenPairsMeetTheirContrast(t *testing.T) {
	// Given the text and background token pairs that the page draws, with WCAG 2.2 minimums:
	// 4.5:1 for text and 3:1 for the zero-cell symbol, which is a graphic
	text := [][2]string{
		{"ink", "bg"}, {"ink", "surface"}, {"ink", "surface-subtle"}, {"ink", "surface-hover"}, {"ink", "surface-sunken"}, {"ink", "surface-well"}, {"ink", "warn-bg"},
		{"ink-secondary", "bg"}, {"ink-secondary", "surface"}, {"ink-secondary", "surface-subtle"},
		{"ink-muted", "bg"}, {"ink-muted", "surface"}, {"ink-muted", "surface-subtle"}, {"ink-muted", "surface-sunken"}, {"ink-muted", "accent-bg-soft"},
		{"ok-ink", "ok-bg"}, {"ok-ink", "ok-bg-soft"}, {"warn-ink", "warn-bg"}, {"warn-ink", "warn-bg-soft"},
		{"danger-ink", "danger-bg"}, {"danger-ink", "danger-bg-soft"}, {"accent-ink", "accent-bg"}, {"accent-ink", "accent-bg-soft"}, {"accent-ink", "surface"},
		{"purple-ink", "purple-bg"}, {"unk-ink", "unk-bg"},
		{"on-ink", "ink"}, {"on-ink", "ink-hover"}, {"on-ink-muted", "ink"}, {"on-ink-soft", "ink"},
		{"on-solid", "danger-solid"}, {"on-solid", "accent-solid"}, {"on-solid", "accent-solid-hover"},
		{"accent-ink-strong", "accent-bg"}, {"accent-ink-strong", "accent-bg-soft"},
		{"ok-ink-mid", "ok-bg-soft"}, {"ok-ink-mid", "surface"}, {"warn-ink-mid", "warn-bg-soft"}, {"warn-ink-mid", "surface"},
		{"warn-ink-strong", "warn-bg-soft"}, {"danger-ink-mid", "danger-bg-soft"}, {"danger-ink-mid", "accent-bg-soft"},
		{"indigo-ink", "indigo-bg"}, {"ink-slate", "surface"}, {"ink-slate", "accent-bg-soft"}, {"ink-tertiary", "surface"},
		{"cell-unk-ink", "cell-unk-bg"},
	}
	graphic := [][2]string{{"cell-zero-ink", "surface"}}

	// When each pair is measured in each theme
	for theme, tokens := range map[string]map[string]string{"light": lightTokens(t), "dark": darkTokens(t)} {
		check := func(pairs [][2]string, minimum float64) {
			for _, pair := range pairs {
				// Then it meets its minimum
				if ratio := contrast(t, tokens[pair[0]], tokens[pair[1]]); ratio < minimum {
					t.Errorf("%s theme: --%s on --%s is %.2f:1, want >= %.1f:1", theme, pair[0], pair[1], ratio, minimum)
				}
			}
		}
		check(text, 4.5)
		check(graphic, 3)
	}
}
