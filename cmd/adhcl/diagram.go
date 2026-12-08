package main

import (
	"bytes"
	"io"

	"github.com/axiomatic-design-hcl/adhcl/internal/cli"
	"github.com/axiomatic-design-hcl/adhcl/internal/diagram"
	"github.com/axiomatic-design-hcl/adhcl/internal/report"
	"github.com/axiomatic-design-hcl/adhcl/internal/validate"
)

// unconditionalKey names the snapshot that has no operating context.
const unconditionalKey = "unconditional"

func runDiagram(request cli.Request, stdout, stderr io.Writer) (int, error) {
	activeKey := snapshotKey(request.Context)
	active := validate.Run(validationRequest(request))
	if active.Snapshot == nil {
		if err := report.Render(stderr, active); err != nil {
			return 1, err
		}
		return 1, nil
	}
	runs := append([]diagram.Run{{Key: activeKey, Result: active}}, otherRuns(request, active, activeKey)...)
	page, err := diagram.Build(runs, activeKey)
	if err != nil {
		return 1, err
	}
	var buf bytes.Buffer
	if err = diagram.Render(&buf, page); err != nil {
		return 1, err
	}
	if err = deliverDiagram(stdout, request.Output, buf.Bytes()); err != nil {
		return 1, err
	}
	return 0, nil
}

// otherRuns assesses the unconditional snapshot and every declared context except the active one.
// A blocked assessment is kept: the page lists that context as unavailable.
func otherRuns(request cli.Request, active validate.Result, activeKey string) []diagram.Run {
	contexts := []string{""}
	for _, c := range active.Snapshot.Graph.Core.Contexts {
		contexts = append(contexts, string(c.ID))
	}
	var runs []diagram.Run
	for _, context := range contexts {
		key := snapshotKey(context)
		if key == activeKey {
			continue
		}
		contextual := request
		contextual.Context = context
		runs = append(runs, diagram.Run{Key: key, Result: validate.Run(validationRequest(contextual))})
	}
	return runs
}

// snapshotKey returns the key of the snapshot for a context ID, where an empty ID means none.
func snapshotKey(context string) string {
	if context == "" {
		return unconditionalKey
	}
	return context
}
