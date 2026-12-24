package diagram

import (
	"path"
	"slices"
	"strings"
	"testing"
)

func TestPageScriptJoinsEveryScriptOnceInOneFunctionScope(t *testing.T) {
	// Given the embedded script files and the order in which the page joins them
	entries, err := scriptFiles.ReadDir("assets/js")
	if err != nil {
		t.Fatal(err)
	}
	var embedded []string
	for _, entry := range entries {
		embedded = append(embedded, entry.Name())
	}

	// When the order is compared with the files, and the joined script is searched for each file
	ordered := slices.Sorted(slices.Values(scriptOrder))

	// Then every file is joined exactly once, inside one strict function scope
	if !slices.Equal(ordered, embedded) {
		t.Fatalf("joined scripts = %q, want the embedded files %q", ordered, embedded)
	}
	for _, name := range scriptOrder {
		text, err := scriptFiles.ReadFile(path.Join("assets/js", name))
		if err != nil {
			t.Fatal(err)
		}
		if n := strings.Count(pageScript, string(text)); n != 1 {
			t.Errorf("%s occurs %d times in the page script, want 1", name, n)
		}
	}
	if !strings.HasPrefix(pageScript, "(() => {\n\"use strict\";\n") || !strings.HasSuffix(pageScript, "})();\n") {
		t.Error("the page script is not one strict function scope")
	}
}
