package diagram

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/axiomatic-design-hcl/adhcl/internal/validate"
)

// viewTabs are the views of the page. The probe opens each one through the page's own routing.
var viewTabs = []string{
	"overview",
	"needs", "gets", "decisions",
	"build", "modules", "trace", "whatif", "scenarios", "requirements", "measures",
	"zigzag", "mneeds", "design", "mpv", "junctions", "premises", "findings",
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
const probeScript = `<script>(async()=>{
const p=window.__probe;
const out={errors:p.errors,violations:p.violations,views:[],
 inspect:{found:false,opened:false,addressed:false,closed:false,backRestores:false},
 source:{found:false,opened:false,text:false,highlight:false,closedFirst:false,focusBack:false,inspectorClosed:false,files:0,wantFiles:0,picked:false},
 theme:{initial:"",toggled:false,saved:false,recolored:false,restored:false},
 contexts:[],disabledContexts:0,contextShown:false,search:{opened:false,results:0,closed:false},
 sections:[],guide:{opened:false,links:[],closed:false},
 canvases:[],bare:{want:0,got:0},saved:{},trial:{offered:false,applied:false,reset:false},otherChecks:{want:false,offered:false,switched:false},panels:{opened:0,broken:[]},whatIf:{asked:0,missing:[]},resources:[]};
const tabs=%s;
const model=JSON.parse(document.getElementById("model-data").textContent);
const $=(s,r)=>(r||document).querySelector(s),$$=(s,r)=>[...(r||document).querySelectorAll(s)];
const view=$("#view"),ctx=$("#ctx"),body=document.body.classList;
const click=(el)=>el.dispatchEvent(new MouseEvent("click",{bubbles:true,cancelable:true}));
const press=(key,extra)=>(document.activeElement||document.body).dispatchEvent(new KeyboardEvent("keydown",Object.assign({key,bubbles:true,cancelable:true},extra||{})));
const open=(address)=>{history.replaceState(null,"",address);window.dispatchEvent(new PopStateEvent("popstate"));};
// A browser ignores address changes after about 200 of them, so only the routing steps use
// the address. The others click a control of the page, as a reader does.
const control=document.createElement("button");
const act=(kind,id)=>{for(const a of [...control.attributes])control.removeAttribute(a.name);control.setAttribute(kind,id);if(!control.isConnected)view.after(control);click(control);};
const show=(tab)=>act("data-tab",tab);
const until=(test)=>new Promise((done)=>{let n=0;const t=setInterval(()=>{if(test()||n++>40){clearInterval(t);done();}},20);});
const change=(el,value)=>{el.value=value;el.dispatchEvent(new Event("change",{bubbles:true}));};
const clipped=(el)=>{for(let a=el.parentElement;a&&a!==document.body;a=a.parentElement){if(getComputedStyle(a).overflowX!=="visible")return true;}return false;};
const widest=()=>{let best="",right=window.innerWidth+1;for(const el of $$("body *")){const r=el.getBoundingClientRect();
 if(r.right>right&&!el.closest("#tip,#hits,dialog")&&!clipped(el)){right=r.right;best=el.tagName.toLowerCase()+(el.id?"#"+el.id:"")+"."+String(el.getAttribute("class")||"").split(" ").join(".")+" ends at "+Math.round(r.right);}}
 return best;};
const drawn=()=>{const t=$('#sub [aria-selected="true"]');return t?t.dataset.tab:"overview";};
const visit=(tab)=>{show(tab);out.views.push({context:ctx.value,tab,drawn:drawn(),filled:view.children.length>0&&view.textContent.trim().length>0,
 broken:/\bundefined\b|\bNaN\b|\[object Object\]/.test(view.innerText)?(view.innerText.match(/.{0,40}(\bundefined\b|\bNaN\b|\[object Object\]).{0,40}/)||[""])[0]:"",widest:widest()});};
const saves=[];
HTMLAnchorElement.prototype.click=function(){saves.push({file:this.download,href:this.href});};
const blobs=new Map(),makeURL=URL.createObjectURL;
URL.createObjectURL=(blob)=>{const url=makeURL.call(URL,blob);blobs.set(url,blob);return url;};
const savedText=async(selector)=>{click($(selector));const last=saves.at(-1);return last&&blobs.has(last.href)?await blobs.get(last.href).text():"";};
try{
 for(const t of tabs)visit(t);
 for(const t of tabs.slice(1)){open("#"+t);const target=$("[data-go]",view);if(!target)continue;
  out.inspect.found=true;const before=location.hash;click(target);
  out.inspect.opened=!body.contains("empty")&&!!$("#panel h2");
  out.inspect.addressed=location.hash!==before&&location.hash.includes("/");
  history.back();await until(()=>location.hash===before);
  out.inspect.backRestores=location.hash===before&&body.contains("empty")&&drawn()===t;
  click($("[data-go]",view));press("Escape");
  out.inspect.closed=body.contains("empty")&&drawn()===t;break;}
 const dp=model.dps.find((d)=>model.active_dp_ids.includes(d.id));
 open("#zigzag/"+dp.id);
 const lines=()=>$$("#panel .ln"),toggle=$("#spec");
 out.source.found=true;click(toggle);
 out.source.opened=body.contains("src")&&toggle.getAttribute("aria-pressed")==="true";
 out.source.text=lines().map((l)=>$("code",l).textContent).join("\n")===model.source_texts.find((s)=>s.file===dp.file).text.replace(/\n$/,"");
 const lit=lines().map((l,i)=>l.classList.contains("cur")?i+1:0).filter(Boolean);
 out.source.highlight=lit[0]===dp.line&&lit.at(-1)===dp.end_line&&lit.length===dp.end_line-dp.line+1;
 out.source.files=$$("#file option").length;out.source.wantFiles=model.source_texts.length;
 press("Escape");
 out.source.closedFirst=!body.contains("src")&&!body.contains("empty");
 out.source.focusBack=document.activeElement===toggle;
 press("Escape");out.source.inspectorClosed=body.contains("empty");
 click(toggle);const lastFile=model.source_texts.at(-1);change($("#file"),lastFile.file);
 out.source.picked=lines().map((l)=>$("code",l).textContent).join("\n")===lastFile.text.replace(/\n$/,"");
 press("Escape");
 const html=document.documentElement,theme=$("#theme-toggle");
 const bg=()=>getComputedStyle(document.body).backgroundColor;
 const fills=()=>{show("junctions");return $$("svg [fill]",view).map((n)=>n.getAttribute("fill")).join(" ");};
 out.theme.initial=html.dataset.theme||"";
 const firstBg=bg(),firstFills=fills();
 click(theme);
 out.theme.toggled=html.dataset.theme!==out.theme.initial&&theme.getAttribute("aria-pressed")===String(html.dataset.theme==="dark");
 out.theme.saved=(()=>{try{return localStorage.getItem("adhcl.workbench.theme")===html.dataset.theme;}catch(e){return false;}})();
 out.theme.recolored=firstFills!==""&&bg()!==firstBg&&fills()!==firstFills;
 for(const t of tabs)visit(t);
 click(theme);out.theme.restored=html.dataset.theme===out.theme.initial;
 out.contextShown=!ctx.hidden;
 out.disabledContexts=$$("option:disabled",ctx).length;
 for(const o of $$("option:not(:disabled)",ctx)){change(ctx,o.value);
  out.contexts.push({key:o.value,active:ctx.value===o.value&&(o.value===model.nav.default_context||location.hash.endsWith("?"+o.value))});
  for(const t of tabs)visit(t);}
 change(ctx,model.nav.default_context);
 const panelOf=(kind,id)=>{$("#panel").textContent="";act(kind,id);out.panels.opened++;
  const h=$("#panel h2");if(!h||!h.textContent.trim()||h.textContent==="Questions to think about"||/\bundefined\b|\bNaN\b|\[object Object\]/.test($("#panel").innerText))out.panels.broken.push(id);};
 for(const list of Object.values(model))if(Array.isArray(list))for(const r of list)if(r&&r.id){panelOf("data-go",r.id);for(const c of [...(r.criteria||[]),...(r.candidates||[])])panelOf("data-go",c.id);}
 for(const i of [...model.influences,...model.inactive_influences])panelOf("data-pair",i.from_dp+">"+i.to_fr);
 for(const f of model.frs)for(const n of f.direct_needs)panelOf("data-pair",f.id+">"+n);
 for(const v of [...model.pvs,...model.modules])for(const d of v.realizes||[])panelOf("data-pair",v.id+">"+d);
 show("overview");
 press("k",{ctrlKey:true});
 const q=$("#q");out.search.opened=document.activeElement===q;
 q.value=model.frs[0].alias||model.frs[0].label;q.dispatchEvent(new Event("input",{bubbles:true}));
 out.search.results=$$("#hits [data-go]").length;
 press("Escape");out.search.closed=$("#hits").hidden&&document.activeElement!==q;
 for(const n of ["1","2","3","4"]){press(n);out.sections.push($('nav [aria-current="true"]').dataset.sec);}
 press("?");const guide=$("#guide");out.guide.opened=guide.open;
 out.guide.links=$$("a[href]",guide).map((a)=>a.getAttribute("href"));
 click($("[data-gclose]",guide));out.guide.closed=!guide.open;
 for(const t of ["requirements","measures","junctions"]){show(t);
  const rects=$$("#cv-g rect").map((r)=>["x","y","width","height"].map((a)=>Number(r.getAttribute(a))));
  let overlaps=0;rects.forEach((a,i)=>rects.slice(i+1).forEach((b)=>{if(a[0]<b[0]+b[2]&&b[0]<a[0]+a[2]&&a[1]<b[1]+b[3]&&b[1]<a[1]+a[3])overlaps++;}));
  const at=()=>$("#cv-g").getAttribute("transform"),start=rects.length?at():"";
  let zoomed=false,png=false;
  if(rects.length){click($('[data-cv="in"]'));zoomed=at()!==start;click($('[data-cv="fit"]'));
   const n=saves.length;click($('[data-cv="png"]'));await until(()=>saves.length>n);png=saves.length>n&&saves.at(-1).href.startsWith("data:image/png");}
  out.canvases.push({tab:t,boxes:rects.length,overlaps,zoomed,png});}
 show("requirements");
 for(const key of $$("[data-req]",view).map((b)=>b.dataset.req)){act("data-req",key);
  const drawnIDs=$$("#cv-g [data-go]").map((n)=>n.dataset.go);
  out.bare.want+=model.frs.filter((f)=>drawnIDs.includes(f.id)&&!f.criteria.length).length;
  out.bare.got+=$$("#cv-g title").filter((n)=>n.textContent==="No acceptance criterion").length;}
 show("trace");const csv=await savedText("[data-csv]");
 out.saved.csvRows=csv.trim().split("\r\n").length-1;
 out.saved.wantRows=model.frs.filter((f)=>model.active_fr_ids.includes(f.id)).reduce((n,f)=>n+Math.max(1,f.criteria.filter((c)=>!c.under||[model.snapshots[ctx.value].context_id,model.snapshots[ctx.value].workload_id].includes(c.under)).length),0);
 show("overview");out.saved.json=JSON.stringify(JSON.parse(await savedText("[data-json]")))===JSON.stringify(model);
 const snap=model.snapshots[ctx.value];
 for(const id of model.active_dp_ids){show("overview");act("data-whatif",id);out.whatIf.asked++;
  const listed=new Set($$(".rip [data-go]",view).map((c)=>c.dataset.go));
  const want=[...snap.impacts[id].affected_frs,...model.influences.filter((i)=>i.from_dp===id&&i.effect==="material"&&!i.under).map((i)=>i.to_fr)];
  for(const f of new Set(want))if(!listed.has(f))out.whatIf.missing.push(id+" to "+f);}
 show("overview");
 const other=Object.keys(model.snapshots).find((k)=>model.snapshots[k].verified_criteria.some((c)=>!snap.verified_criteria.includes(c)));
 if(other){out.otherChecks.want=true;const offer=$('[data-ctx="'+other+'"]',view);out.otherChecks.offered=!!offer;
  if(offer){click(offer);out.otherChecks.switched=ctx.value===other;change(ctx,model.nav.default_context);}}
 for(const m of Object.values(snap.matrices)){const t=(m.trials||[])[0];if(!t)continue;
  out.trial.offered=true;act("data-pair",t.from_dp+">"+t.to_fr);click($("[data-trial]"));
  out.trial.applied=!!$(".wif",view)&&$("#panel .reason b").textContent===t.classification;
  click($("[data-reset]",view));out.trial.reset=!$(".wif",view);break;}
}catch(e){p.errors.push("probe failed: "+e+" "+(e&&e.stack));}
out.resources=performance.getEntriesByType("resource").map((e)=>e.name).filter((n)=>n!==location.href&&!/^(blob|data):/.test(n));
parent.postMessage(JSON.stringify(out),"*");})();</script>`

// probeFrame loads the page in an iframe of the tested width, because a headless
// window cannot be narrower than 500 px. The page posts its result to this frame, and the
// frame hands it to the test server, because the policy of the page allows no request.
const probeFrame = `<!doctype html><body style="margin:0"><iframe src="page.html" width="%d" height="900" style="border:0"></iframe>
<script>addEventListener("message",(e)=>fetch("result",{method:"POST",body:e.data}));</script></body>`

type probeView struct {
	Context, Tab, Drawn, Broken, Widest string
	Filled                              bool
}

type probeCanvas struct {
	Tab             string
	Boxes, Overlaps int
	Zoomed, PNG     bool
}

type probeResult struct {
	Errors     []string
	Violations []string
	Views      []probeView
	Inspect    struct{ Found, Opened, Addressed, Closed, BackRestores bool }
	Source     sourceProbe
	Theme      struct {
		Initial                             string
		Toggled, Saved, Recolored, Restored bool
	}
	Contexts []struct {
		Key    string
		Active bool
	}
	ContextShown     bool
	DisabledContexts int
	Search           struct {
		Opened  bool
		Results int
		Closed  bool
	}
	Sections []string
	Guide    struct {
		Opened, Closed bool
		Links          []string
	}
	Canvases []probeCanvas
	Bare     struct{ Want, Got int }
	Saved    struct {
		CSVRows, WantRows int
		JSON              bool
	}
	Trial       struct{ Offered, Applied, Reset bool }
	OtherChecks struct{ Want, Offered, Switched bool }
	WhatIf      struct {
		Asked   int
		Missing []string
	}
	Panels struct {
		Opened int
		Broken []string
	}
	Resources []string
}

// sourceProbe is what the probe saw of the source panel.
type sourceProbe struct {
	Found, Opened, Text, Highlight, ClosedFirst, FocusBack, InspectorClosed, Picked bool
	Files, WantFiles                                                                int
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
// contexts have no assessment, so the page lists them as unavailable. Absent views have no
// records in the design, so the page does not offer them.
type browserCase struct {
	request validate.Request
	assess  []string
	blocked []string
	absent  []string
}

func browserCases() []browserCase {
	root := filepath.Join("..", "..")
	return []browserCase{
		{
			request: fixtureRequest("reader.ad.hcl"),
			assess:  []string{"context.busy"},
		},
		{
			request: validate.Request{Path: filepath.Join(root, "examples", "architecture.ad.hcl"), Profile: "source"},
			absent:  []string{"decisions"},
		},
		{
			request: validate.Request{Path: filepath.Join(root, "examples", "minimal.ad.hcl"), Profile: "source"},
			absent:  []string{"decisions", "modules", "mpv", "premises"},
		},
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
				t.Parallel()
				// Given a rendered page with the probe appended
				payload, err := Build(c.runs(), unconditionalKey)
				if err != nil {
					t.Fatal(err)
				}
				page := withProbe(t, payload)

				// When a browser loads it at the viewport width and the probe drives it
				result := runProbe(t, browser, page, width)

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
	c := browserCases()[2]
	payload, err := Build(c.runs(), unconditionalKey)
	if err != nil {
		t.Fatal(err)
	}
	page := withProbe(t, payload)

	// When a browser with a dark system scheme loads it
	result := runProbe(t, browser, page, 1280, "--blink-settings=preferredColorScheme=0")

	// Then the page opens in the dark theme, and the switch still works
	if result.Theme.Initial != "dark" {
		t.Errorf("opened in the %q theme under a dark system scheme", result.Theme.Initial)
	}
	assertProbe(t, c, result)
}

// shellScripts are the scripts that the page keeps when every view is replaced.
var shellScripts = []string{"data.js", "parts.js", "theme.js", "panel.js", "guide.js", "source.js"}

// substituteViews are two views that share nothing with the views of the page but the contract
// of the registry. They record what the shell hands to their hooks.
const substituteViews = `
const heard=window.__heard={reveal:"",key:"",hint:false};
view("overview",{label:"First",draw(){$("#view").innerHTML="<p>first</p>";}});
view("design",{label:"Second",
 draw(){$("#view").innerHTML='<table><tbody><tr><td data-pair="'+S.sel+'">cell</td></tr></tbody></table>';},
 reveal(sel){heard.reveal=sel;},
 key(key){heard.key=key;return true;},
 hint(){heard.hint=true;return "a note";}});
`

// shellProbe drives the page that holds the substitute views and posts what it saw.
const shellProbe = `<script>(async()=>{
const p=window.__probe,out={errors:p.errors};
const $=(s)=>document.querySelector(s),press=(key)=>{const e=new KeyboardEvent("keydown",{key,bubbles:true,cancelable:true});document.body.dispatchEvent(e);return e.defaultPrevented;};
try{
 const model=JSON.parse($("#model-data").textContent),i=model.influences[0];
 out.pair=i.from_dp+">"+i.to_fr;
 out.first=$("#view").textContent;
 const control=document.createElement("button");control.dataset.pair=out.pair;$("#view").after(control);control.click();
 out.address=decodeURIComponent(location.hash);out.panel=!!$("#panel h2");
 out.taken=press("ArrowRight");
 $("td[data-pair]").dispatchEvent(new MouseEvent("mouseover",{bubbles:true}));
 out.note=$("#tip").hidden?"":$("#tip").textContent;
 $("#spec").click();out.source=document.body.classList.contains("src")&&!!$("#panel .cur");
 press("Escape");out.closed=!document.body.classList.contains("src");
 history.back();await new Promise((done)=>addEventListener("popstate",()=>setTimeout(done),{once:true}));
 out.back=$("#view").textContent;
 out.heard=window.__heard;
}catch(e){p.errors.push("probe failed: "+e+" "+(e&&e.stack));}
parent.postMessage(JSON.stringify(out),"*");})();</script>`

type shellResult struct {
	Errors                           []string
	Pair, First, Address, Note, Back string
	Panel, Taken, Source, Closed     bool
	Heard                            struct {
		Reveal, Key string
		Hint        bool
	}
}

// TestBrowserShellWorksWithOtherViews replaces every view of the page. The design states that
// the views do not affect the shell, so the shell must reach them only through the registry.
func TestBrowserShellWorksWithOtherViews(t *testing.T) {
	browser := chromiumPath()
	if browser == "" {
		t.Skip("no Chromium on PATH: the browser shell test did not run")
	}
	// Given a page that joins the shell with two substitute views
	payload, err := Build(browserCases()[0].runs(), unconditionalKey)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := Render(&out, payload); err != nil {
		t.Fatal(err)
	}
	page := attach(t, out.String(), pageScript, joinWithSubstitutes(t))
	page = attach(t, page, "<head>", "<head>"+collectorScript)
	page = attach(t, page, "</body>", shellProbe+"</body>")

	// When a browser selects a matrix pair, presses an arrow key, points at a cell, opens and closes the source panel, and goes back
	var result shellResult
	if err := json.Unmarshal(probeBody(t, browser, page, 1280), &result); err != nil {
		t.Fatal(err)
	}

	// Then the shell works, and each event reaches the hook of the substitute view
	for _, message := range result.Errors {
		t.Errorf("page error: %s", message)
	}
	if want := "#design/" + result.Pair; result.Address != want || !result.Panel {
		t.Errorf("selecting a pair: address %q, reading panel %t, want %q and the panel", result.Address, result.Panel, want)
	}
	if h := result.Heard; h.Reveal != result.Pair || h.Key != "ArrowRight" || !h.Hint || !result.Taken || result.Note != "a note" {
		t.Errorf("hooks heard %+v, key taken %t, note %q, want the pair, the arrow key, and the note of the view", h, result.Taken, result.Note)
	}
	if !result.Source || !result.Closed {
		t.Errorf("source panel opened on the selection = %t, closed by Escape = %t", result.Source, result.Closed)
	}
	if result.First != "first" || result.Back != "first" {
		t.Errorf("first view = %q, after Back = %q, want the first substitute view", result.First, result.Back)
	}
}

// joinWithSubstitutes joins the shell scripts with the substitute views in one function scope.
func joinWithSubstitutes(t *testing.T) string {
	t.Helper()
	var joined strings.Builder
	joined.WriteString("(() => {\n\"use strict\";\n")
	for _, name := range append(slices.Clone(shellScripts), "", "shell.js") {
		if name == "" {
			joined.WriteString(substituteViews)
			continue
		}
		text, err := scriptFiles.ReadFile("assets/js/" + name)
		if err != nil {
			t.Fatal(err)
		}
		joined.Write(text)
	}
	joined.WriteString("})();\n")
	return joined.String()
}

func assertProbe(t *testing.T, c browserCase, result probeResult) {
	t.Helper()
	slices.Sort(result.Errors)
	for _, message := range slices.Compact(result.Errors) {
		t.Errorf("page error: %s", message)
	}
	for _, violation := range result.Violations {
		t.Errorf("content security policy violation: %s", violation)
	}
	for _, resource := range result.Resources {
		t.Errorf("page requested a resource: %s", resource)
	}
	assertViews(t, c, result.Views)
	if i := result.Inspect; !i.Found || !i.Opened || !i.Addressed || !i.BackRestores || !i.Closed {
		t.Errorf("reading panel: %+v, want found, opened by click, named in the address, undone by Back, and closed by Escape", i)
	}
	if s := result.Source; !s.Found || !s.Opened || !s.Text || !s.Highlight || !s.ClosedFirst || !s.FocusBack || !s.InspectorClosed || !s.Picked {
		t.Errorf("source panel: %+v, want opened with the file text and exactly the record's lines highlighted, closed by the first Escape with focus back on its control, the selection cleared by the second, and another file shown when picked", s)
	}
	if s := result.Source; s.WantFiles == 0 || s.Files != s.WantFiles {
		t.Errorf("source panel offers %d files, want %d", s.Files, s.WantFiles)
	}
	if th := result.Theme; !th.Toggled || !th.Saved || !th.Recolored || !th.Restored {
		t.Errorf("theme switch: %+v, want toggled with aria-pressed, saved, page and SVG colors changed, and switched back", th)
	}
	if p := result.Panels; p.Opened == 0 || len(p.Broken) > 0 {
		t.Errorf("reading panel: opened %d records and pairs, and these have no text of their own: %q", p.Opened, p.Broken)
	}
	assertContexts(t, c, result)
	if s := result.Search; !s.Opened || s.Results == 0 || !s.Closed {
		t.Errorf("search: %+v, want focused by Ctrl+K, results for a query, and closed by Escape", s)
	}
	if want := []string{"overview", "product", "eng", "ad"}; !slices.Equal(result.Sections, want) {
		t.Errorf("keys 1 to 4 opened %q, want %q", result.Sections, want)
	}
	if g := result.Guide; !g.Opened || !g.Closed || !slices.Equal(g.Links, readingLinks) {
		t.Errorf("guide: %+v, want opened by ?, closed by its button, and only the links %q", g, readingLinks)
	}
	assertTools(t, c, result)
}

// assertTools requires that the drawings, the exports, and the what-if trial work.
func assertTools(t *testing.T, c browserCase, result probeResult) {
	t.Helper()
	for _, canvas := range result.Canvases {
		if slices.Contains(c.absent, canvas.Tab) {
			continue
		}
		if canvas.Boxes == 0 || canvas.Overlaps > 0 || !canvas.Zoomed || !canvas.PNG {
			t.Errorf("drawing %+v, want boxes that do not overlap, zoom, and a PNG export", canvas)
		}
	}
	if bare := result.Bare; bare.Got != bare.Want {
		t.Errorf("requirement diagram marks %d requirements without a criterion, want %d", bare.Got, bare.Want)
	}
	if saved := result.Saved; saved.CSVRows != saved.WantRows || saved.WantRows == 0 || !saved.JSON {
		t.Errorf("exports: %+v, want one CSV row for each criterion or requirement without one, and the payload as JSON", saved)
	}
	if trial := result.Trial; trial.Offered && (!trial.Applied || !trial.Reset) {
		t.Errorf("trial: %+v, want the delivered classification shown, then reset", trial)
	}
	if w := result.WhatIf; w.Asked == 0 || len(w.Missing) > 0 {
		t.Errorf("what if: asked about %d parameters, and these written effects are not listed: %q", w.Asked, w.Missing)
	}
	if other := result.OtherChecks; other.Want && (!other.Offered || !other.Switched) {
		t.Errorf("checks in another context: %+v, want the overview to name that context and to switch to it", other)
	}
}

// assertViews requires that every view was visited in every context, with content, without
// broken text, and without horizontal page overflow, and that only absent views are not offered.
func assertViews(t *testing.T, c browserCase, views []probeView) {
	t.Helper()
	for _, view := range views {
		want := view.Tab
		if slices.Contains(c.absent, view.Tab) {
			want = "overview"
		}
		if view.Drawn != want {
			t.Errorf("%s in %q shows %s, want %s", view.Tab, view.Context, view.Drawn, want)
		}
		if !view.Filled {
			t.Errorf("%s in %q is empty", view.Tab, view.Context)
		}
		if view.Broken != "" {
			t.Errorf("%s in %q has broken text: %q", view.Tab, view.Context, view.Broken)
		}
		if view.Widest != "" {
			t.Errorf("%s in %q is wider than the viewport: %s", view.Tab, view.Context, view.Widest)
		}
	}
	// One pass runs before any switch, one in the other color theme, then one follows each enabled context.
	if want := len(viewTabs) * (3 + len(c.assess)); len(views) != want {
		t.Errorf("visited %d views, want %d", len(views), want)
	}
}

func assertContexts(t *testing.T, c browserCase, result probeResult) {
	t.Helper()
	if want := 1 + len(c.assess); len(result.Contexts) != want {
		t.Errorf("chose %d available contexts, want %d: %+v", len(result.Contexts), want, result.Contexts)
	}
	for _, chosen := range result.Contexts {
		if !chosen.Active {
			t.Errorf("choosing %s did not make it the active context", chosen.Key)
		}
	}
	if result.DisabledContexts != len(c.blocked) {
		t.Errorf("%d disabled contexts, want %d", result.DisabledContexts, len(c.blocked))
	}
	if want := len(c.assess)+len(c.blocked) > 0; result.ContextShown != want {
		t.Errorf("context switch shown = %t, want %t", result.ContextShown, want)
	}
}

// withProbe renders the payload as a page that has the probe attached.
func withProbe(t *testing.T, payload Payload) string {
	t.Helper()
	var out bytes.Buffer
	if err := Render(&out, payload); err != nil {
		t.Fatal(err)
	}
	tabs, err := json.Marshal(viewTabs)
	if err != nil {
		t.Fatal(err)
	}
	page := attach(t, out.String(), "<head>", "<head>"+collectorScript)
	return attach(t, page, "</body>", fmt.Sprintf(probeScript, tabs)+"</body>")
}

// attach replaces the first occurrence of a part of the page.
func attach(t *testing.T, page, part, with string) string {
	t.Helper()
	if !strings.Contains(page, part) {
		t.Fatalf("the page has no %.40q to replace", part)
	}
	return strings.Replace(page, part, with, 1)
}

// serveProbe serves the page in a frame of the given width. The probe's result arrives on
// the returned channel.
func serveProbe(t *testing.T, page string, width int) (string, <-chan []byte) {
	t.Helper()
	results := make(chan []byte, 1)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /frame.html", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprintf(w, probeFrame, width)
	})
	mux.HandleFunc("GET /page.html", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, page)
	})
	mux.HandleFunc("POST /result", func(_ http.ResponseWriter, r *http.Request) {
		if body, err := io.ReadAll(r.Body); err == nil {
			results <- body
		}
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return server.URL + "/frame.html", results
}

// runProbe opens the page in a headless browser and reads the probe's result.
func runProbe(t *testing.T, browser, page string, width int, flags ...string) probeResult {
	t.Helper()
	var result probeResult
	if err := json.Unmarshal(probeBody(t, browser, page, width, flags...), &result); err != nil {
		t.Fatal(err)
	}
	return result
}

// probeBody opens the page in a headless browser and waits for what its probe posts.
func probeBody(t *testing.T, browser, page string, width int, flags ...string) []byte {
	t.Helper()
	url, results := serveProbe(t, page, width)
	ctx, stop := context.WithTimeout(context.Background(), 90*time.Second)
	args := append([]string{"--headless=new", "--disable-gpu", "--no-sandbox", "--no-first-run", "--remote-debugging-port=0", "--user-data-dir=" + t.TempDir(), "--window-size=1400,1000"}, flags...)
	command := exec.CommandContext(ctx, browser, append(args, url)...)
	// An interrupt lets the browser close its own processes before its profile is removed.
	command.Cancel = func() error { return command.Process.Signal(os.Interrupt) }
	command.WaitDelay = 10 * time.Second
	if err := command.Start(); err != nil {
		t.Fatalf("browser did not start: %v", err)
	}
	exited := make(chan error, 1)
	go func() { exited <- command.Wait() }()
	select {
	case body := <-results:
		stop()
		<-exited
		return body
	case err := <-exited:
		stop()
		t.Fatalf("the browser ended before the probe reported: %v", err)
		return nil
	}
}
