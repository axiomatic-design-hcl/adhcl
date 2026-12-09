package main

import (
	"bytes"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"testing"
)

func TestResolveVersion(t *testing.T) {
	moduleBuild := func(version string) *debug.BuildInfo {
		return &debug.BuildInfo{Main: debug.Module{Path: "github.com/axiomatic-design-hcl/adhcl", Version: version}}
	}
	tests := []struct {
		name     string
		injected string
		info     *debug.BuildInfo
		want     string
	}{
		{name: "injected version wins over module version", injected: "v0.1.0", info: moduleBuild("v0.3.0"), want: "v0.1.0"},
		{name: "go install module version", info: moduleBuild("v0.3.0"), want: "v0.3.0"},
		{name: "vcs stamped local build", info: moduleBuild("v0.3.1-0.20261208211450-29c037cf97b1+dirty"), want: "v0.3.1-0.20261208211450-29c037cf97b1+dirty"},
		{name: "devel module version", info: moduleBuild("(devel)"), want: "dev"},
		{name: "empty module version", info: moduleBuild(""), want: "dev"},
		{name: "no build information", want: "dev"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// Given
			injected, info := test.injected, test.info

			// When
			got := resolveVersion(injected, info)

			// Then
			if got != test.want {
				t.Fatalf("resolveVersion(%q, %v) = %q, want %q", injected, info, got, test.want)
			}
		})
	}
}

func TestVersionUsesDevelopmentVersionByDefault(t *testing.T) {
	// Given
	binary := buildExecutable(t, "")

	// When
	output, err := exec.Command(binary, "version").CombinedOutput()

	// Then
	if err != nil {
		t.Fatalf("run version command: %v\noutput: %s", err, output)
	}
	if want := []byte("adhcl dev\n"); !bytes.Equal(output, want) {
		t.Fatalf("version output = %q, want %q", output, want)
	}
}

func TestVersionUsesLinkerInjectedVersion(t *testing.T) {
	// Given
	binary := buildExecutable(t, "-X main.buildVersion=v0.1.0")

	// When
	output, err := exec.Command(binary, "version").CombinedOutput()

	// Then
	if err != nil {
		t.Fatalf("run version command: %v\noutput: %s", err, output)
	}
	if want := []byte("adhcl v0.1.0\n"); !bytes.Equal(output, want) {
		t.Fatalf("version output = %q, want %q", output, want)
	}
}

func buildExecutable(t *testing.T, ldflags string) string {
	t.Helper()

	_, sourceFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("locate test source file")
	}
	absoluteSourceFile, err := filepath.Abs(sourceFile)
	if err != nil {
		t.Fatalf("resolve test source path: %v", err)
	}
	repositoryRoot := filepath.Dir(filepath.Dir(filepath.Dir(absoluteSourceFile)))
	binary := filepath.Join(t.TempDir(), "adhcl")

	// -buildvcs=false keeps the embedded module version at (devel), so the
	// result does not depend on the state of the working tree.
	arguments := []string{"build", "-buildvcs=false", "-o", binary}
	if ldflags != "" {
		arguments = append(arguments, "-ldflags", ldflags)
	}
	arguments = append(arguments, "./cmd/adhcl")
	command := exec.Command("go", arguments...)
	command.Dir = repositoryRoot
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("build executable: %v\noutput: %s", err, output)
	}
	return binary
}
