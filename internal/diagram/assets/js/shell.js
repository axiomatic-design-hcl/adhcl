/* The shell: sections and tabs, routing by address, selection, search, keys, and drawing. */

/* ---------- sections and tabs ---------- */
const SECTIONS = [
  ["overview", "Overview", ["overview"]],
  ["product", "Product", ["needs", "gets", "decisions"]],
  ["eng", "Engineering", [
    "build",
    "modules",
    "trace",
    "whatif",
    "scenarios",
    "requirements",
    "measures",
  ]],
  ["ad", "Axiomatic Design", [
    "zigzag",
    "mneeds",
    "design",
    "mpv",
    "junctions",
    "premises",
    "findings",
  ]],
];
const hasTab = (t) => !!VIEWS[t] && (!VIEWS[t].has || !!VIEWS[t].has());
const tabsOf = (section) =>
  SECTIONS.find(([key]) => key === section)[2].filter(hasTab);
const secOf = (t) => SECTIONS.find(([, , tabs]) => tabs.includes(t))[0];
const lastTab = {};
const openSection = (section) =>
  go(lastTab[section] || tabsOf(section)[0], null);

/* The tabs that show a kind of record best. */
const HOMES = {
  fr: ["zigzag", "design", "requirements"],
  dp: ["zigzag", "design"],
  need: ["needs", "mneeds"],
  stakeholder: ["gets"],
  module: ["modules"],
  flow: ["modules"],
  pv: ["mpv"],
  assumption: ["premises"],
  constraint: ["premises"],
  state: ["premises"],
  context: ["premises"],
  scenario: ["scenarios"],
  criterion: ["scenarios", "measures"],
  decision: ["decisions"],
  candidate: ["decisions"],
};
const homesOf = (type) => (HOMES[type] || []).filter(hasTab);

/* ---------- routing: #tab/selection?context ---------- */
const parts = (sel) => sel && sel.includes(">") ? sel.split(">") : null;
const addressOf = (tab, sel) =>
  "#" + tab + (sel ? "/" + sel : "") +
  (S.ctx === D.nav.default_context ? "" : "?" + S.ctx);
function go(tab, sel, push = true, kept = null) {
  if (!hasTab(tab)) tab = "overview";
  const address = addressOf(tab, sel);
  if (push && location.hash !== address) {
    S.depth++;
    history.pushState({ n: S.depth }, "", address);
  }
  S.tab = tab;
  S.sel = sel || null;
  const keep = VIEWS[tab].enter?.(S.sel, kept);
  if (keep) history.replaceState({ n: S.depth, kept: keep }, "");
  if (S.sel) VIEWS[tab].reveal?.(S.sel);
  render();
}
addEventListener("popstate", () => {
  S.depth = history.state?.n || 0;
  readAddress(history.state?.kept);
});
function readAddress(kept) {
  let address = location.hash.slice(1);
  try {
    address = decodeURIComponent(address);
  } catch {
    address = "";
  }
  const [place, context] = address.split("?");
  const [tab, ...rest] = place.split("/");
  const sel = rest.join("/"), p = parts(sel);
  setContext(D.snapshots[context] ? context : D.nav.default_context);
  go(tab, R[sel] || (p && R[p[0]] && R[p[1]]) ? sel : null, false, kept);
}
function setContext(key) {
  if (key === S.ctx) return;
  S.ctx = key;
  useContext(key);
}
CHANGES.ctx = ACTIONS.ctx = (key) => {
  setContext(key);
  history.replaceState(history.state, "", addressOf(S.tab, S.sel));
  redrawInPlace();
};
function pick(sel) { // select a record; stay on this tab unless the record is a matrix pair
  let t = S.tab;
  const p = parts(sel);
  if (p) t = { dp: "design", fr: "mneeds" }[R[p[0]].type] || "mpv";
  else if (R[sel]?.type === "flow" && hasTab("modules")) t = "modules";
  go(t, sel === S.sel ? null : sel);
}

/* ---------- drawing ---------- */
let shown = "", stay = false, seen = null;
/* What the drawn view depends on: all that the page keeps, apart from the selection. */
function drawnFrom() {
  const { sel, depth, src, ...kept } = S;
  return JSON.stringify(
    [kept, trial, VIEWS[S.tab].fixed || src],
    (_, value) => value instanceof Set ? [...value] : value,
  );
}
function render() {
  const v = $("#view"), body = document.body.classList;
  body.toggle("empty", !S.sel);
  body.toggle("src", S.src);
  body.toggle("solo", S.tab === "overview" && !S.sel && !S.src);
  const key = drawnFrom(), x = v.scrollLeft, y = v.scrollTop;
  const focused = document.activeElement?.closest?.("#view") &&
    document.activeElement.dataset.go;
  if (key === shown && VIEWS[S.tab].mark) VIEWS[S.tab].mark();
  else VIEWS[S.tab].draw();
  if (key === shown || stay) {
    v.scrollLeft = x;
    v.scrollTop = y;
    if (focused && !document.activeElement?.closest?.("#view")) {
      $(`#view [data-go="${focused}"]`)?.focus({ preventScroll: true });
    }
  } else v.scrollTop = 0;
  shown = key;
  stay = false;
  drawTabs();
  $("#ctx").value = S.ctx;
  $("#spec").setAttribute("aria-pressed", String(S.src));
  panel();
  $("#tip").hidden = true;
  if (S.sel && S.sel !== seen) bring();
  seen = S.sel;
}
function redrawInPlace() {
  stay = true;
  render();
}
function redraw() {
  shown = "";
  redrawInPlace();
}
function drawTabs() {
  const section = secOf(S.tab), tabs = tabsOf(section);
  lastTab[section] = S.tab;
  $$("nav button").forEach((b) =>
    b.setAttribute("aria-current", String(b.dataset.sec === section))
  );
  $("#sub").hidden = tabs.length < 2;
  $("#sub").innerHTML = tabs.map((t) =>
    `<button role="tab" data-tab="${t}" aria-selected="${t === S.tab}">${
      VIEWS[t].label
    }</button>`
  ).join("");
  $('#sub [aria-selected="true"]')?.scrollIntoView({
    block: "nearest",
    inline: "nearest",
  });
}
/* Bring a new selection into sight. */
function bring() {
  if (VIEWS[S.tab].bring) VIEWS[S.tab].bring();
  else bringInto($("#view .sel"));
}
/* head is the height of a heading that covers the top of the view. */
function bringInto(e, head = 0) {
  if (!e || e.closest("thead")) return;
  const v = $("#view"),
    o = v.getBoundingClientRect(),
    b = e.getBoundingClientRect();
  if (b.top < o.top + head) v.scrollTop -= o.top + head - b.top + 20;
  else if (b.bottom > o.bottom) v.scrollTop += b.bottom - o.bottom + 24;
}

/* ---------- the note beside the pointer ---------- */
const tip = $("#tip");
$("#view").addEventListener("mouseover", (e) => {
  const td = e.target.closest("td[data-pair]");
  const note = td && VIEWS[S.tab].hint?.(td);
  tip.hidden = !note;
  if (!note) return;
  tip.innerHTML = note;
  place(td);
});
function place(td) {
  const r = td.getBoundingClientRect(), t = tip.getBoundingClientRect();
  let x = r.right + 12, y = r.bottom + 8;
  if (x + t.width > innerWidth - 8) x = Math.max(8, r.left - t.width - 12);
  if (y + t.height > innerHeight - 8) y = Math.max(8, r.top - t.height - 8);
  tip.style.left = x + "px";
  tip.style.top = y + "px";
}
$("#view").addEventListener("mouseleave", () => tip.hidden = true);
$("#view").addEventListener("scroll", () => tip.hidden = true, true);

/* ---------- clicks and selects ---------- */
Object.assign(ACTIONS, {
  pair: pick,
  sec: openSection,
  tab: (t) => go(t, null),
  show: (t) => go(t, S.sel),
  back: () => history.back(),
  print: () => print(),
  json: () =>
    saveText(
      D.design.label + "-assessment.json",
      "application/json",
      JSON.stringify(D, (key, value) => key === "type" ? undefined : value, 2),
    ),
  goClear: () => go(S.tab, null),
  go(id, from) {
    if (from.closest("#hits")) {
      hits.hidden = true;
      q.value = "";
      go(homesOf(R[id].type)[0] || S.tab, id);
    } else if (!from.closest("#panel") || id !== S.sel) pick(id);
  },
});
document.addEventListener("click", (e) => {
  const from = e.target.closest("button,td[data-pair],g[data-go]");
  const action = from && Object.keys(from.dataset).find((k) => ACTIONS[k]);
  if (action) ACTIONS[action](from.dataset[action], from);
});
document.addEventListener(
  "change",
  (e) => CHANGES[e.target.id]?.(e.target.value),
);

/* ---------- search ---------- */
const q = $("#q"), hits = $("#hits");
const MATCHES = 30;
/* Smaller is better: an alias, then the start of a name, then a name, then the text. */
function matchOf(r, s) {
  const a = (r.alias || "").toLowerCase(), n = name(r.id).toLowerCase();
  if (a === s) return 0;
  if (a.startsWith(s)) return 1;
  if (n.startsWith(s)) return 2;
  if (n.includes(s) || r.id.includes(s)) return 3;
  return text(r).toLowerCase().includes(s) ? 4 : 9;
}
function search() {
  const s = q.value.trim().toLowerCase();
  hits.hidden = !s;
  if (!s) return;
  const found = Object.values(R).filter((r) => P[r.type]).map((r) => [
    matchOf(r, s),
    r,
  ]).filter(([m]) => m < 9).sort((a, b) => a[0] - b[0]).slice(0, MATCHES);
  hits.innerHTML =
    found.map(([, r], i) =>
      `<button data-go="${r.id}" class="${i ? "" : "on"} k-${r.type}"><b>${
        esc(r.alias || "")
      }</b> ${esc(name(r.id))} <span class="muted">${
        KIND[r.type].toLowerCase()
      }</span><small>${esc(text(r))}</small></button>`
    ).join("") ||
    '<p class="muted nohit">No match. Try a shorter word, or an alias such as DP5.</p>';
}
q.addEventListener("input", search);
q.addEventListener("keydown", (e) => {
  const list = $$("button", hits);
  const at = list.findIndex((b) => b.classList.contains("on"));
  if (e.key === "Enter") {
    list[at]?.click();
    q.blur();
  } else if (e.key === "ArrowDown" || e.key === "ArrowUp") {
    e.preventDefault();
    const step = e.key === "ArrowDown" ? 1 : -1;
    const next = Math.max(0, Math.min(list.length - 1, at + step));
    list[at]?.classList.remove("on");
    list[next]?.classList.add("on");
    list[next]?.scrollIntoView({ block: "nearest" });
  } else if (e.key === "Escape") {
    hits.hidden = true;
    q.value = "";
    q.blur();
  }
});
q.addEventListener("blur", () => setTimeout(() => hits.hidden = true, 150));

/* ---------- keys ---------- */
addEventListener("keydown", (e) => {
  if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === "k") {
    e.preventDefault();
    $("#guide").close();
    q.focus();
    return;
  }
  const typing = /^(SELECT|INPUT)$/.test(e.target.tagName);
  if (typing || e.ctrlKey || e.metaKey || e.altKey) return;
  if ($("#guide").open || e.defaultPrevented) return;
  if (e.key === "/") {
    e.preventDefault();
    q.focus();
  } else if (e.key === "?") openGuide();
  else if (/^[1-4]$/.test(e.key)) openSection(SECTIONS[e.key - 1][0]);
  else if (e.key === "Escape" && S.src) toggleSource(false);
  else if (e.key === "Escape" && S.sel) go(S.tab, null);
  else if (VIEWS[S.tab].key?.(e.key)) e.preventDefault();
});

/* ---------- size ---------- */
new ResizeObserver(() => RESIZE[S.tab]?.()).observe($("#view"));
let resizing;
addEventListener("resize", () => {
  clearTimeout(resizing);
  resizing = setTimeout(redraw, 120);
});

/* ---------- start ---------- */
$("header h1").textContent = name(D.design.id);
$("nav").innerHTML = SECTIONS.map(([key, label]) =>
  `<button data-sec="${key}">${label}</button>`
).join("");
$("#ctx").hidden = D.nav.contexts.length < 2;
$("#ctx").innerHTML = D.nav.contexts.map((c) =>
  `<option value="${esc(c.key)}" ${c.available ? "" : "disabled"}>${
    esc(contextName(c.key))
  }${c.available ? "" : " (not assessed)"}</option>`
).join("");
readAddress();
