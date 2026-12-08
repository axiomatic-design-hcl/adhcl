package diagram

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"html"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/axiomatic-design-hcl/adhcl/internal/validate"
)

// viewHashes are the routes of the workbench views. The probe opens each one through the
// page's own hash routing.
var viewHashes = []string{
	"#overview", "#board", "#tree", "#matrix",
	"#se/junction", "#se/measures", "#se/modstruct", "#se/rtm", "#se/fdecomp", "#se/reqdiag",
	"#decisions", "#risks",
}

// collectorScript runs first in the head. It records script errors, console.error calls, and
// content-security-policy violations, so that boot errors are seen too.
const collectorScript = `<script>(()=>{const p=window.__probe={errors:[],violations:[]};
window.onerror=(message,source,line,column)=>{p.errors.push("onerror: "+message+" at "+line+":"+column);};
window.addEventListener("unhandledrejection",(e)=>p.errors.push("unhandled rejection: "+e.reason));
const original=console.error;
console.error=(...args)=>{p.errors.push("console.error: "+args.map(String).join(" "));original.apply(console,args);};
document.addEventListener("securitypolicyviolation",(e)=>p.violations.push(e.violatedDirective+" "+e.blockedURI));
})();</script>`

// probeScript runs after the app has booted. It drives the page the way a reader does and
// posts what it saw. Every step sits in one try block, so a failure still reports the rest.
const probeScript = `<script>(()=>{
const p=window.__probe;
const out={errors:p.errors,violations:p.violations,views:[],inspect:{found:false,opened:false,closed:false},
 source:{found:false,opened:false,text:false,highlight:false,closedFirst:false,focusBack:false,inspectorClosed:false,topOpened:false,files:0,wantFiles:0},
 theme:{initial:"",toggled:false,saved:false,recolored:false,restored:false},
 contexts:[],disabledContexts:0,palette:{opened:false,results:0,closed:false},resources:[]};
const hashes=%s;
const root=()=>document.getElementById("view-root");
const activeContext=()=>{const b=document.querySelector('#ctx-seg [aria-pressed="true"]');return b?b.dataset.setCtx:"";};
const click=(el)=>el.dispatchEvent(new MouseEvent("click",{bubbles:true,cancelable:true}));
const press=(key,extra)=>document.dispatchEvent(new KeyboardEvent("keydown",Object.assign({key,bubbles:true,cancelable:true},extra||{})));
const open=(hash)=>{history.replaceState(null,"",hash);window.dispatchEvent(new HashChangeEvent("hashchange"));};
const clipped=(el)=>{for(let a=el.parentElement;a&&a!==document.body;a=a.parentElement){if(getComputedStyle(a).overflowX!=="visible")return true;}return false;};
const widest=()=>{let best="",right=window.innerWidth;for(const el of document.querySelectorAll("body *")){const r=el.getBoundingClientRect();
 if(r.right>right&&!el.closest("#drawer,#src-panel,.modal-backdrop")&&!clipped(el)){right=r.right;best=el.tagName.toLowerCase()+(el.id?"#"+el.id:"")+"."+String(el.getAttribute("class")||"").split(" ").join(".")+" ends at "+Math.round(r.right);}}
 return best;};
const visit=(hash)=>{open(hash);const r=root();const width=document.documentElement.scrollWidth;
 out.views.push({context:activeContext(),hash,filled:r.children.length>0&&r.textContent.trim().length>0,width,limit:window.innerWidth,widest:width>window.innerWidth?widest():""});};
try{
 for(const h of hashes)visit(h);
 for(const h of hashes){open(h);const target=root().querySelector("[data-inspect]");if(!target)continue;
  out.inspect.found=true;click(target);
  const drawer=document.getElementById("drawer");
  out.inspect.opened=drawer.classList.contains("open")&&drawer.getAttribute("aria-hidden")==="false";
  press("Escape");
  out.inspect.closed=!drawer.classList.contains("open")&&drawer.getAttribute("aria-hidden")==="true";
  break;}
 const model=JSON.parse(document.getElementById("model-data").textContent);
 const drawer=document.getElementById("drawer"),panel=document.getElementById("src-panel");
 const lines=()=>[...panel.querySelectorAll(".src-line")];
 outer:for(const h of hashes){open(h);
  for(const target of root().querySelectorAll("[data-inspect]")){click(target);
   const link=drawer.querySelector("[data-src-file]");
   if(!link){press("Escape");continue;}
   out.source.found=true;link.focus();click(link);
   out.source.opened=panel.classList.contains("open")&&!panel.inert;
   const want=model.source_texts.find((s)=>s.file===link.dataset.srcFile);
   out.source.text=!!want&&lines().map((l)=>l.textContent).join("\n")===want.text.replace(/\n$/,"");
   const hl=lines().map((l,i)=>l.classList.contains("hl")?i+1:0).filter(Boolean);
   out.source.highlight=hl.length>0&&hl[0]===Number(link.dataset.srcLine)&&hl[hl.length-1]===Number(link.dataset.srcEnd)&&hl.length===hl[hl.length-1]-hl[0]+1;
   press("Escape");
   out.source.closedFirst=!panel.classList.contains("open")&&drawer.classList.contains("open");
   out.source.focusBack=document.activeElement===link;
   press("Escape");
   out.source.inspectorClosed=!drawer.classList.contains("open");
   break outer;}}
 click(document.getElementById("open-source-top"));
 out.source.topOpened=panel.classList.contains("open");
 out.source.files=document.querySelectorAll("#src-file option").length;
 out.source.wantFiles=model.source_texts.length;
 press("Escape");
 const html=document.documentElement,toggle=document.getElementById("theme-toggle");
 const bodyBg=()=>getComputedStyle(document.body).backgroundColor;
 const svgFills=()=>{open("#se/fdecomp");return [...root().querySelectorAll("svg [fill]")].map((n)=>n.getAttribute("fill")).join(" ");};
 out.theme.initial=html.dataset.theme||"";
 const firstBg=bodyBg(),firstFills=svgFills();
 click(toggle);
 out.theme.toggled=html.dataset.theme!==out.theme.initial&&toggle.getAttribute("aria-pressed")===String(html.dataset.theme==="dark");
 out.theme.saved=(()=>{try{return localStorage.getItem("adhcl.workbench.theme")===html.dataset.theme;}catch(e){return false;}})();
 out.theme.recolored=firstFills!==""&&bodyBg()!==firstBg&&svgFills()!==firstFills;
 for(const h of hashes)visit(h);
 click(toggle);
 out.theme.restored=html.dataset.theme===out.theme.initial;
 out.disabledContexts=document.querySelectorAll("#ctx-seg [data-set-ctx]:disabled").length;
 const keys=[...new Set([...document.querySelectorAll("[data-set-ctx]")].filter((b)=>!b.disabled).map((b)=>b.dataset.setCtx))];
 for(const k of keys){const b=document.querySelector('[data-set-ctx="'+k+'"]:not(:disabled)');click(b);
  out.contexts.push({key:k,active:activeContext()===k});
  for(const h of hashes)visit(h);}
 press("k",{ctrlKey:true});
 const modal=document.getElementById("cmd-modal");
 out.palette.opened=!modal.hidden;
 const input=document.getElementById("cmd-input");
 input.value=model.frs.length?model.frs[0].id:"a";
 input.dispatchEvent(new Event("input",{bubbles:true}));
 out.palette.results=document.querySelectorAll("#cmd-results [data-cmd-pick]").length;
 press("Escape");
 out.palette.closed=modal.hidden;
}catch(e){p.errors.push("probe failed: "+e+" "+(e&&e.stack));}
out.resources=performance.getEntriesByType("resource").map((e)=>e.name).filter((n)=>n!==location.href);
parent.postMessage(JSON.stringify(out),"*");})();</script>`

// probeFrame loads the page in an iframe of the tested width, because a headless
// window cannot be narrower than 500 px. The page posts its result to this frame.
const probeFrame = `<!doctype html><body style="margin:0"><iframe src="page.html" width="%d" height="900" style="border:0"></iframe>
<script>addEventListener("message",e=>{const pre=document.createElement("pre");pre.id="probe";pre.textContent=e.data;document.body.append(pre);});</script></body>`

var probeOutput = regexp.MustCompile(`(?s)<pre id="probe">(.*?)</pre>`)

type probeView struct {
	Context string
	Hash    string
	Filled  bool
	Width   int
	Limit   int
	Widest  string
}

type probeResult struct {
	Errors     []string
	Violations []string
	Views      []probeView
	Inspect    struct{ Found, Opened, Closed bool }
	Source     sourceProbe
	Theme      struct {
		Initial                             string
		Toggled, Saved, Recolored, Restored bool
	}
	Contexts []struct {
		Key    string
		Active bool
	}
	DisabledContexts int
	Palette          struct {
		Opened  bool
		Results int
		Closed  bool
	}
	Resources []string
}

// sourceProbe is what the probe saw of the source panel.
type sourceProbe struct {
	Found, Opened, Text, Highlight, ClosedFirst, FocusBack, InspectorClosed, TopOpened bool
	Files, WantFiles                                                                   int
}

func chromiumPath() string {
	for _, name := range []string{"chromium", "chromium-browser", "google-chrome", "google-chrome-stable"} {
		if path, err := exec.LookPath(name); err == nil {
			return path
		}
	}
	return ""
}

// browserCase is one design with its operating contexts. Contexts are assessed; Blocked
// contexts have no assessment, so the page lists them as unavailable.
type browserCase struct {
	request validate.Request
	assess  []string
	blocked []string
}

func browserCases() []browserCase {
	root := filepath.Join("..", "..")
	return []browserCase{
		{request: validate.Request{Path: filepath.Join(root, "examples", "architecture.ad.hcl"), Profile: "source"}},
		{request: validate.Request{Path: filepath.Join(root, "examples", "minimal.ad.hcl"), Profile: "source"}},
		{
			request: validate.Request{Path: filepath.Join(root, "testdata", "spec", "examples", "requirements_hcl.ad.hcl"), Profile: "source"},
			assess:  []string{"context.semantic_changes"},
			blocked: []string{"context.process_failure"},
		},
	}
}

func (c browserCase) runs() []Run {
	runs := []Run{{Key: unconditionalKey, Result: validate.Run(c.request)}}
	for _, key := range c.assess {
		request := c.request
		request.Context = key
		runs = append(runs, Run{Key: key, Result: validate.Run(request)})
	}
	for _, key := range c.blocked {
		runs = append(runs, Run{Key: key, Result: validate.Result{}})
	}
	return runs
}

// TestBrowserWorkbenchSmoke runs a headless browser on the rendered page. It needs Chromium;
// without one the test is skipped and says so.
func TestBrowserWorkbenchSmoke(t *testing.T) {
	browser := chromiumPath()
	if browser == "" {
		t.Skip("no Chromium on PATH: the browser smoke test did not run")
	}
	for _, c := range browserCases() {
		for _, width := range []int{390, 1280} {
			t.Run(fmt.Sprintf("%s@%d", filepath.Base(c.request.Path), width), func(t *testing.T) {
				// Given a rendered page with the probe appended
				payload, err := Build(c.runs(), unconditionalKey)
				if err != nil {
					t.Fatal(err)
				}
				dir := withProbe(t, payload)

				// When a browser loads it at the viewport width and the probe drives it
				result := runProbe(t, browser, dir, width)

				// Then the page ran without errors, rendered every view in every context and theme, and stayed offline
				assertProbe(t, c, result)
				if result.Theme.Initial != "light" {
					t.Errorf("opened in the %q theme under a light system scheme", result.Theme.Initial)
				}
			})
		}
	}
}

// TestBrowserOpensInTheSystemColorScheme loads a page in a browser whose system scheme is dark.
func TestBrowserOpensInTheSystemColorScheme(t *testing.T) {
	browser := chromiumPath()
	if browser == "" {
		t.Skip("no Chromium on PATH: the browser theme test did not run")
	}
	// Given a rendered page and no saved theme choice
	c := browserCases()[1]
	payload, err := Build(c.runs(), unconditionalKey)
	if err != nil {
		t.Fatal(err)
	}
	dir := withProbe(t, payload)

	// When a browser with a dark system scheme loads it
	result := runProbe(t, browser, dir, 1280, "--blink-settings=preferredColorScheme=0")

	// Then the page opens in the dark theme, and the switch still works
	if result.Theme.Initial != "dark" {
		t.Errorf("opened in the %q theme under a dark system scheme", result.Theme.Initial)
	}
	assertProbe(t, c, result)
}

func assertProbe(t *testing.T, c browserCase, result probeResult) {
	t.Helper()
	for _, message := range result.Errors {
		t.Errorf("page error: %s", message)
	}
	for _, violation := range result.Violations {
		t.Errorf("content security policy violation: %s", violation)
	}
	for _, resource := range result.Resources {
		t.Errorf("page requested a resource: %s", resource)
	}
	assertViews(t, c, result.Views)
	if !result.Inspect.Found || !result.Inspect.Opened || !result.Inspect.Closed {
		t.Errorf("inspector: %+v, want found, opened by click, and closed by Escape", result.Inspect)
	}
	if s := result.Source; !s.Found || !s.Opened || !s.Text || !s.Highlight || !s.ClosedFirst || !s.FocusBack || !s.InspectorClosed {
		t.Errorf("source panel from the inspector: %+v, want found, opened with the file text and exactly the record's lines highlighted, closed by the first Escape with focus back on its control, and the inspector closed by the second", s)
	}
	if s := result.Source; !s.TopOpened || s.WantFiles == 0 || s.Files != s.WantFiles {
		t.Errorf("source panel from the top bar: %+v, want opened with one file choice per source text", s)
	}
	if th := result.Theme; !th.Toggled || !th.Saved || !th.Recolored || !th.Restored {
		t.Errorf("theme switch: %+v, want toggled with aria-pressed, saved, page and SVG colors changed, and switched back", th)
	}
	assertContexts(t, c, result)
	if palette := result.Palette; !palette.Opened || palette.Results == 0 || !palette.Closed {
		t.Errorf("palette: %+v, want opened by Ctrl+K, results for a query, and closed by Escape", palette)
	}
}

// assertViews requires that every view hash was visited in every context, with content and
// without horizontal page overflow.
func assertViews(t *testing.T, c browserCase, views []probeView) {
	t.Helper()
	for _, view := range views {
		if !view.Filled {
			t.Errorf("%s in %q has an empty view root", view.Hash, view.Context)
		}
		if view.Width > view.Limit {
			t.Errorf("%s in %q is wider than the viewport: %d > %d (widest element: %s)", view.Hash, view.Context, view.Width, view.Limit, view.Widest)
		}
	}
	// One pass runs before any switch, one in the other color theme, then one follows each enabled context button.
	wantVisits := len(viewHashes) * (3 + len(c.assess))
	if len(views) != wantVisits {
		t.Errorf("visited %d views, want %d", len(views), wantVisits)
	}
	for _, hash := range viewHashes {
		if !slices.ContainsFunc(views, func(v probeView) bool { return v.Hash == hash }) {
			t.Errorf("view %s was never visited", hash)
		}
	}
}

func assertContexts(t *testing.T, c browserCase, result probeResult) {
	t.Helper()
	if want := 1 + len(c.assess); len(result.Contexts) != want {
		t.Errorf("clicked %d enabled contexts, want %d: %+v", len(result.Contexts), want, result.Contexts)
	}
	for _, clicked := range result.Contexts {
		if !clicked.Active {
			t.Errorf("clicking %s did not make it the active context", clicked.Key)
		}
	}
	if result.DisabledContexts != len(c.blocked) {
		t.Errorf("%d disabled context buttons, want %d", result.DisabledContexts, len(c.blocked))
	}
}

func withProbe(t *testing.T, payload Payload) string {
	t.Helper()
	var out bytes.Buffer
	if err := Render(&out, payload); err != nil {
		t.Fatal(err)
	}
	hashes, err := json.Marshal(viewHashes)
	if err != nil {
		t.Fatal(err)
	}
	content := out.String()
	for _, edit := range [][2]string{
		{"<head>", "<head>" + collectorScript},
		{"</body>", fmt.Sprintf(probeScript, hashes) + "</body>"},
	} {
		if !strings.Contains(content, edit[0]) {
			t.Fatalf("the page has no %s to attach the probe to", edit[0])
		}
		content = strings.Replace(content, edit[0], edit[1], 1)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "page.html"), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func runProbe(t *testing.T, browser, dir string, width int, flags ...string) probeResult {
	t.Helper()
	file := filepath.Join(dir, "frame.html")
	if err := os.WriteFile(file, []byte(fmt.Sprintf(probeFrame, width)), 0o600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	profile := t.TempDir()
	args := append([]string{"--headless=new", "--disable-gpu", "--no-sandbox", "--user-data-dir=" + profile, "--window-size=1400,1000", "--virtual-time-budget=5000", "--dump-dom"}, flags...)
	command := exec.CommandContext(ctx, browser, append(args, "file://"+file)...)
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
