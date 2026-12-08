package diagram

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"html/template"
	"io"
)

//go:embed assets/workbench.html.tmpl
var pageSource string

//go:embed assets/workbench.css
var stylesheet string

//go:embed assets/workbench.js
var appScript string

var pageTemplate = template.Must(template.New("workbench.html.tmpl").Parse(pageSource))

// pageData is the data of the page template. The stylesheet and the script are embedded
// constants, so they are trusted. Model text reaches the page only through Payload.
type pageData struct {
	Title   string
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
	data := pageData{Title: payload.Nav.Title, CSS: template.CSS(stylesheet), Payload: template.JS(encoded), Script: template.JS(appScript)}
	if err := pageTemplate.Execute(&page, data); err != nil {
		return err
	}
	_, err = w.Write(page.Bytes())
	return err
}
