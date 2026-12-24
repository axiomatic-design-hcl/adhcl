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

/* ---------- state ---------- */
const S = {
  ctx: D.nav.default_context,
  tab: "overview",
  sel: null,
  depth: 0,
  src: false,
  file: null,
  who: null,
  br: null,
  nall: false,
  real: "pv",
  focus: null,
  open: new Set(),
  zz: new Set(SCOPES.filter((p) => p && (SCOPES.length <= 4 || !homeOf(p)))),
  start: null,
  hover: null,
  req: null,
  one: null,
  down: false,
  unchecked: false,
  tier: "design",
  code: null,
};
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
function go(tab, sel, push = true) {
  if (!hasTab(tab)) tab = "overview";
  const address = addressOf(tab, sel);
  if (push && location.hash !== address) {
    S.depth++;
    history.pushState({ n: S.depth, start: S.start }, "", address);
  }
  S.tab = tab;
  S.sel = sel || null;
  if (tab === "whatif") {
    const t = R[sel]?.type;
    if ((t === "dp" && live(sel)) || t === "assumption") S.start = sel;
    history.replaceState({ n: S.depth, start: S.start }, "");
  }
  reveal(sel);
  render();
}
addEventListener("popstate", () => {
  S.depth = history.state?.n || 0;
  S.start = history.state?.start || S.start;
  readAddress();
});
function readAddress() {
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
  go(tab, R[sel] || (p && R[p[0]] && R[p[1]]) ? sel : null, false);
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
function reveal(sel) {
  if (!sel) return;
  if (S.tab === "zigzag") {
    const x = R[sel];
    if (x?.type === "fr" || x?.type === "dp") {
      for (
        let h = x.type === "dp" ? homeOf(sel) : parentDp(sel);
        h;
        h = homeOf(h)
      ) S.zz.add(h);
    }
    return;
  }
  if (S.tab !== "design") return;
  const p = parts(sel);
  const ids = p || [sel];
  const t = ids.map((i) => R[i]?.type);
  if (!t.every((x) => x === "fr" || x === "dp")) return;
  const v = visible(),
    ok = (i) =>
      R[i].type === "dp" ? v.dps.includes(i) : v.frs.some((x) => x.id === i);
  if (ids.every(ok)) return;
  const homes = ids.map((i) => R[i].type === "dp" ? homeOf(i) : parentDp(i));
  if (homes.every((h) => h === homes[0])) {
    S.focus = homes[0];
    S.open.clear();
    return;
  }
  S.focus = null;
  for (const h of homes) for (let x = h; x; x = homeOf(x)) S.open.add(x);
}
function pick(sel) { // select a record; stay on this tab unless the record is a matrix pair
  let t = S.tab;
  const p = parts(sel);
  if (p) t = { dp: "design", fr: "mneeds" }[R[p[0]].type] || "mpv";
  else if (R[sel]?.type === "flow" && hasTab("modules")) t = "modules";
  go(t, sel === S.sel ? null : sel);
}

/* ---------- drawing ---------- */
let shown = "", stay = false, seen = null;
/* What the drawn view depends on, apart from the selection. */
const drawnFrom = () =>
  [
    S.ctx,
    S.tab,
    S.start,
    S.focus,
    S.who,
    S.nall,
    S.real,
    S.br,
    S.req,
    S.one,
    S.down,
    S.unchecked,
    S.tier,
    S.code,
    VIEWS[S.tab].mark === markCanvas ? "" : S.src,
    ...S.open,
    "/",
    ...S.zz,
    "/",
    trial,
  ].join();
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
  const mx = !!$("#view .mx");
  const e = mx
    ? $(".mx .pin") || $(".mx tbody th.hot") || $(".mx thead th.hot")
    : $("#view .sel");
  if (!e) return;
  const v = $("#view"),
    o = v.getBoundingClientRect(),
    b = e.getBoundingClientRect(),
    hd = $(".mx thead")?.getBoundingClientRect().height || 0;
  if (e.closest("thead")) return;
  if (b.top < o.top + hd) v.scrollTop -= o.top + hd - b.top + 20;
  else if (b.bottom > o.bottom) v.scrollTop += b.bottom - o.bottom + 24;
  if (mx && e.tagName === "TD") {
    const l = o.left + (innerWidth < 860 ? 190 : 264);
    if (b.right > o.right) v.scrollLeft += b.right - o.right + 20;
    else if (b.left < l) v.scrollLeft -= l - b.left;
  }
}

/* ---------- the note beside the pointer ---------- */
const tip = $("#tip");
$("#view").addEventListener("mouseover", (e) => {
  const td = e.target.closest("td[data-pair]");
  $$(".mx th.near").forEach((x) => x.classList.remove("near"));
  if (!td) {
    tip.hidden = true;
    return;
  }
  const [d, f] = td.dataset.pair.split(">");
  if (S.tab !== "design") {
    const t = $(".mk", td);
    if (!t) {
      tip.hidden = true;
      return;
    }
    tip.innerHTML = `${ref(d)} ${S.tab === "mpv" ? "realizes" : "answers"} ${
      ref(f)
    }`;
    tip.hidden = false;
    return place(td);
  }
  const w = written(d, f)[0],
    u = above(d, f),
    i = w || (u && written(u.d, u.f)[0]);
  const A = R[d].alias || "", B = R[f].alias || "";
  const own = controls(d, f), eff = w ? effect(d, f) : null;
  tip.innerHTML = `<b><span class="t-dp">${esc(A)} ${esc(name(d))}</span> ${
    own
      ? "controls"
      : trial === td.dataset.pair
      ? "is set aside from"
      : eff === "material"
      ? "affects"
      : eff === "none"
      ? "does not affect"
      : eff
      ? "may affect"
      : "and"
  } <span class="t-fr">${esc(B)} ${esc(name(f))}</span></b><p>${
    w
      ? esc(w.mechanism || w.because || "")
      : u
      ? `Written one level up, for ${esc(R[u.d].alias || name(u.d))} and ${
        esc(R[u.f].alias || name(u.f))
      }: ${esc(i.mechanism || i.because)}`
      : "Nothing is written about this pair."
  }</p>`;
  tip.hidden = false;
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
/* Arrow keys walk the matrix from the selected cell. */
function stepCell(key) {
  const v = visible(), [d, f] = parts(S.sel);
  const i = v.dps.indexOf(d) + (key === "ArrowRight") - (key === "ArrowLeft");
  const j = v.frs.findIndex((x) => x.id === f) + (key === "ArrowDown") -
    (key === "ArrowUp");
  if (!v.dps[i] || !v.frs[j]) return false;
  S.sel = v.dps[i] + ">" + v.frs[j].id;
  history.replaceState(history.state, "", addressOf("design", S.sel));
  render();
  return true;
}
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
  else if (S.tab === "design" && parts(S.sel) && e.key.startsWith("Arrow")) {
    if (stepCell(e.key)) e.preventDefault();
  }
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
