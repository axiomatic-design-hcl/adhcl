package diagram

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"html"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/axiomatic-design-hcl/adhcl/internal/validate"
)

// probeScript opens each tab through the page's own routing and records whether the
// document is wider than the viewport. It then records the text colors of map boxes
// outside the selected impact, which must stay readable on the dark band.
const probeScript = `<script>(()=>{const out={wide:[],errors:[],mapText:[]};
for(const a of document.querySelectorAll(".tabs a")){history.replaceState(null,"",a.hash);window.dispatchEvent(new HashChangeEvent("hashchange"));
 const w=document.documentElement.scrollWidth;if(w>window.innerWidth)out.wide.push(a.hash+" "+w+">"+window.innerWidth);}
history.replaceState(null,"","#trace");window.dispatchEvent(new HashChangeEvent("hashchange"));
const map=document.getElementById("map");
if(map&&map.classList.contains("active")){for(const t of map.querySelectorAll(".node:not(.hit) text")){const s=getComputedStyle(t),g=getComputedStyle(t.closest(".node"));out.mapText.push({fill:s.fill,opacity:Number(s.opacity)*Number(g.opacity)});}}
parent.postMessage(JSON.stringify(out),"*");})();</script>`

// probeFrame loads the page in an iframe of the tested width, because a headless
// window cannot be narrower than 500 px. The page posts its result to this frame.
const probeFrame = `<!doctype html><body style="margin:0"><iframe src="page.html" width="%d" height="900" style="border:0"></iframe>
<script>addEventListener("message",e=>{const pre=document.createElement("pre");pre.id="probe";pre.textContent=e.data;document.body.append(pre);});</script></body>`

var probeOutput = regexp.MustCompile(`(?s)<pre id="probe">(.*?)</pre>`)

type probeResult struct {
	Wide    []string
	MapText []struct {
		Fill    string
		Opacity float64
	}
}

func chromiumPath() string {
	for _, name := range []string{"chromium", "chromium-browser", "google-chrome", "google-chrome-stable"} {
		if path, err := exec.LookPath(name); err == nil {
			return path
		}
	}
	return ""
}

// TestPageFitsViewportAndMapTextIsReadable runs a headless browser on the rendered page.
// It needs Chromium; without one the test is skipped and says so.
func TestPageFitsViewportAndMapTextIsReadable(t *testing.T) {
	browser := chromiumPath()
	if browser == "" {
		t.Skip("no Chromium on PATH: the layout and contrast checks did not run")
	}
	root := filepath.Join("..", "..")
	for _, request := range []validate.Request{
		{Path: filepath.Join(root, "examples", "architecture.ad.hcl"), Profile: "source"},
		{Path: filepath.Join(root, "testdata", "spec", "examples", "requirements_hcl.ad.hcl"), Profile: "source", Candidate: "decision.assessment_contracts.candidate.go_hcl_target", Context: "context.semantic_changes"},
		{Path: filepath.Join("testdata", "systems.ad.hcl"), Profile: "source"},
	} {
		for _, width := range []int{390, 1280} {
			t.Run(fmt.Sprintf("%s@%d", filepath.Base(request.Path), width), func(t *testing.T) {
				// Given a rendered page with the probe appended
				dir := withProbe(t, buildFixture(t, request))
				// When a browser loads it at the viewport width
				result := runProbe(t, browser, dir, width)
				// Then no tab is wider than the viewport, and dimmed map text keeps 4.5:1
				for _, wide := range result.Wide {
					t.Errorf("tab wider than the viewport: %s", wide)
				}
				if len(result.MapText) == 0 {
					t.Error("the probe measured no dimmed map text")
				}
				for _, text := range result.MapText {
					if ratio := contrastOnInk(t, text.Fill); text.Opacity < 1 || ratio < 4.5 {
						t.Errorf("map text %s at opacity %.2f has contrast %.2f", text.Fill, text.Opacity, ratio)
					}
				}
			})
		}
	}
}

func withProbe(t *testing.T, page Page) string {
	t.Helper()
	var out bytes.Buffer
	if err := Render(&out, page); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	content := strings.Replace(out.String(), "</body>", probeScript+"</body>", 1)
	if err := os.WriteFile(filepath.Join(dir, "page.html"), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func runProbe(t *testing.T, browser, dir string, width int) probeResult {
	t.Helper()
	file := filepath.Join(dir, "frame.html")
	if err := os.WriteFile(file, []byte(fmt.Sprintf(probeFrame, width)), 0o600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	profile := t.TempDir()
	command := exec.CommandContext(ctx, browser, "--headless=new", "--disable-gpu", "--no-sandbox", "--user-data-dir="+profile, "--window-size=1400,1000", "--virtual-time-budget=3000", "--dump-dom", "file://"+file)
	dom, err := command.Output()
	if err != nil {
		t.Fatalf("browser failed: %v", err)
	}
	match := probeOutput.FindSubmatch(dom)
	if match == nil {
		t.Fatal("the probe did not run")
	}
	var result probeResult
	if err := json.Unmarshal([]byte(html.UnescapeString(string(match[1]))), &result); err != nil {
		t.Fatal(err)
	}
	return result
}

var rgbColor = regexp.MustCompile(`rgb\((\d+), (\d+), (\d+)\)`)

// contrastOnInk gives the WCAG contrast ratio of a CSS rgb() color on --ink (#141413).
func contrastOnInk(t *testing.T, color string) float64 {
	t.Helper()
	match := rgbColor.FindStringSubmatch(color)
	if match == nil {
		t.Fatalf("unexpected color %q", color)
	}
	var channels [3]float64
	for i := range channels {
		fmt.Sscan(match[i+1], &channels[i])
	}
	text := luminance(channels[0], channels[1], channels[2])
	ink := luminance(0x14, 0x14, 0x13)
	return (text + 0.05) / (ink + 0.05)
}

func luminance(r, g, b float64) float64 {
	linear := func(c float64) float64 {
		c /= 255
		if c <= 0.03928 {
			return c / 12.92
		}
		return math.Pow((c+0.055)/1.055, 2.4)
	}
	return 0.2126*linear(r) + 0.7152*linear(g) + 0.0722*linear(b)
}
