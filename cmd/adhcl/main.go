package main

import (
	"io"
	"os"
	"runtime/debug"

	"github.com/axiomatic-design-hcl/adhcl/internal/cli"
	"github.com/axiomatic-design-hcl/adhcl/internal/report"
	"github.com/axiomatic-design-hcl/adhcl/internal/validate"
)

// buildVersion is set by release builds with -ldflags '-X main.buildVersion=<tag>'.
var buildVersion string

func main() {
	info, _ := debug.ReadBuildInfo()
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr, resolveVersion(buildVersion, info), runValidation, runDiagram))
}

// resolveVersion prefers the linker-injected version, then the main module
// version that the Go toolchain embeds (go install module@version, or a VCS
// stamped build), and otherwise reports dev.
func resolveVersion(injected string, info *debug.BuildInfo) string {
	if injected != "" {
		return injected
	}
	if info != nil && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return "dev"
}

func runValidation(request cli.Request, w io.Writer) (int, error) {
	res := validate.Run(validationRequest(request))
	res.Stages = append(res.Stages, validate.Stage{Name: "text_rendering", Status: "complete"})
	if err := report.Render(w, res); err != nil {
		return 1, err
	}
	return report.ExitCode(res), nil
}

func validationRequest(request cli.Request) validate.Request {
	return validate.Request{
		Path: request.Path, Profile: request.Profile, Candidate: request.Candidate,
		Context: request.Context, Version: request.Version,
	}
}
