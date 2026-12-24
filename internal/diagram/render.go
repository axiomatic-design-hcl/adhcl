package diagram

import (
	"bytes"
	"embed"
	"encoding/json"
	"html/template"
	"io"
	"path"
	"strings"
)

//go:embed assets/workbench.html.tmpl
var pageSource string

//go:embed assets/workbench.css
var stylesheet string

//go:embed assets/js/*.js
var scriptFiles embed.FS

// scriptOrder is the order in which the page joins its scripts. A script may use what an
// earlier one declares while it loads, and what any script declares once the page runs.
var scriptOrder = []string{
	"data.js", "parts.js", "theme.js", "panel.js", "guide.js", "source.js",
	"canvas.js", "sediagrams.js", "zigzag.js", "trace.js", "modules.js",
	"overview.js", "product.js", "engineering.js", "axiomatic.js",
	"shell.js",
}

var pageScript = joinScripts()

// joinScripts puts every script into one function scope, so that the page adds no globals.
// The files are embedded, so a missing one is a build mistake.
func joinScripts() string {
	var joined strings.Builder
	joined.WriteString("(() => {\n\"use strict\";\n")
	for _, name := range scriptOrder {
		text, err := scriptFiles.ReadFile(path.Join("assets/js", name))
		if err != nil {
			panic(err)
		}
		joined.Write(text)
	}
	joined.WriteString("})();\n")
	return joined.String()
}

var pageTemplate = template.Must(template.New("workbench.html.tmpl").Parse(pageSource))

// pageData is the data of the page template. The stylesheet and the scripts are embedded
// files, so they are trusted. Model text reaches the page only through Payload.
type pageData struct {
	Title   string
	Version string
	CSS     template.CSS
	Payload template.JS
	Script  template.JS
}

// Render writes one self-contained page. The payload is JSON that json.Marshal has escaped:
// it writes <, >, &, U+2028, and U+2029 as \u escapes, so the payload cannot end the script
// element or break the JavaScript parser. The page is written once, after it is complete.
func Render(w io.Writer, payload Payload) error {
	encoded, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	var page bytes.Buffer
	data := pageData{Title: payload.Nav.Title, Version: payload.Nav.ToolVersion, CSS: template.CSS(stylesheet), Payload: template.JS(encoded), Script: template.JS(pageScript)}
	if err := pageTemplate.Execute(&page, data); err != nil {
		return err
	}
	_, err = w.Write(page.Bytes())
	return err
}
