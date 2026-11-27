(()=>{"use strict";
// The script only adds and removes classes and attributes, and copies prepared text.
// It computes no design value: every value comes from the page.
const nav=document.querySelector(".tabs"),links=[...nav.querySelectorAll("a")],panels=links.map(a=>document.getElementById(a.hash.slice(1)));
nav.setAttribute("role","tablist");
const visited=new Set();let current=null;
// After the first visit of a tab, its "About this diagram" blocks start closed.
function enter(panel){if(panel===current)return;if(visited.has(panel))panel.querySelectorAll("details.about[open]").forEach(d=>d.removeAttribute("open"));visited.add(panel);current=panel;}
function show(panel){enter(panel);links.forEach((a,i)=>{const on=panels[i]===panel;a.setAttribute("aria-selected",String(on));a.tabIndex=on?0:-1;if(on)a.scrollIntoView({block:"nearest",inline:"nearest"});panels[i].hidden=!on;});}
function route(){const id=decodeURIComponent(location.hash.slice(1)),el=id&&document.getElementById(id),panel=(el&&el.closest(".panel"))||panels[0];show(panel);const view=el&&el.closest(".alt-view");if(view)showAlt(view);if(el)el.querySelectorAll(":scope>details").forEach(d=>{d.open=true;});if(el&&el!==panel){el.scrollIntoView({block:"center"});}else{window.scrollTo(0,0);}}
function open(a){if(location.hash!==a.hash)history.pushState(null,"",a.hash);route();a.focus();}
links.forEach((a,i)=>a.addEventListener("keydown",e=>{const k={ArrowRight:i+1,ArrowLeft:i-1,Home:0,End:links.length-1}[e.key];if(k===undefined)return;e.preventDefault();open(links[(k+links.length)%links.length]);}));
links.forEach(a=>a.addEventListener("click",e=>{if(e.button||e.metaKey||e.ctrlKey||e.shiftKey||e.altKey)return;e.preventDefault();open(a);}));
// Two views of one section: without the script both show, one after the other.
function showAlt(view){const group=view.closest("[data-alt]");group.querySelectorAll(":scope>.alt-view").forEach(v=>{v.hidden=v!==view;});group.querySelectorAll(":scope>.alt-switch button").forEach(b=>b.setAttribute("aria-pressed",String(b.textContent===view.dataset.label)));}
document.querySelectorAll("[data-alt]").forEach(group=>{const views=[...group.querySelectorAll(":scope>.alt-view")],bar=document.createElement("div");bar.className="alt-switch";
 views.forEach(v=>{const b=document.createElement("button");b.type="button";b.textContent=v.dataset.label;b.addEventListener("click",()=>showAlt(v));bar.append(b);});group.prepend(bar);showAlt(views[0]);});
// On a narrow screen a list table becomes stacked cards. Each cell gets its column name.
document.querySelectorAll("table.list").forEach(table=>{const heads=[...table.querySelectorAll("thead th")].map(th=>th.textContent);if(!heads.length)return;table.querySelectorAll("tbody tr").forEach(tr=>[...tr.children].forEach((td,i)=>td.dataset.label=heads[i]||""));table.classList.add("stack");});
window.addEventListener("hashchange",route);window.addEventListener("popstate",route);route();
const map=document.getElementById("map");if(!map)return;
const data=JSON.parse(document.getElementById("impact-data").textContent),impacts=data.impacts||[],nodes=map.querySelectorAll(".node"),edges=map.querySelectorAll(".edge,.map-label.q"),details=document.querySelectorAll("#detail .impact-detail"),hint=document.querySelector("#detail .hint");
function select(id){const impact=impacts.find(x=>x.DP===id);if(!impact)return;
 const ids=new Set([id,...(impact.Affected||[]),...(impact.Possible||[]),...(impact.Needs||[]),...(impact.Scenarios||[]),...(impact.Modules||[]),...(impact.PVs||[])]);
 map.classList.add("active");
 nodes.forEach(n=>{n.classList.toggle("hit",ids.has(n.dataset.id));n.classList.toggle("sel",n.dataset.id===id);if(n.hasAttribute("aria-pressed"))n.setAttribute("aria-pressed",String(n.dataset.id===id));});
 edges.forEach(e=>{const influence=e.classList.contains("influence")||e.classList.contains("q");e.classList.toggle("shown",influence&&e.dataset.from===id);e.classList.toggle("hit",ids.has(e.dataset.from)&&ids.has(e.dataset.to)&&(!influence||e.dataset.from===id));});
 details.forEach(d=>{d.hidden=d.dataset.dp!==id;});if(hint)hint.hidden=true;}
nodes.forEach(n=>{if(!n.hasAttribute("aria-pressed"))return;n.addEventListener("click",()=>select(n.dataset.id));n.addEventListener("keydown",e=>{if(e.key==="Enter"||e.key===" "){e.preventDefault();select(n.dataset.id);}});});
if(data.initial)select(data.initial);
})();
