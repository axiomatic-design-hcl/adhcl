/* Text parts that every view uses: names, links, lists, tags, and the view registry. */
const $ = (s, r = document) => r.querySelector(s),
  $$ = (s, r = document) => [...r.querySelectorAll(s)];
const esc = (s) =>
  String(s ?? "").replace(
    /[&<>"]/g,
    (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;" }[c]),
  );
const plural = (n, w, p) => `${n} ${n === 1 ? w : p || w + "s"}`;

const KIND = {
  design: "Design",
  source: "Source",
  stakeholder: "Stakeholder",
  need: "Need",
  constraint: "Constraint",
  assumption: "Assumption",
  context: "Context",
  workload: "Workload",
  state: "State",
  fr: "Functional requirement",
  dp: "Design parameter",
  pv: "Process variable",
  module: "Module",
  flow: "Flow",
  scenario: "Scenario",
  coupling: "Coupling",
  criterion: "Criterion",
  decision: "Decision",
  candidate: "Candidate",
  expect: "Expectation",
  cells: "Default effect",
};
const WORD = {
  html: "HTML",
  hcl: "HCL",
  json: "JSON",
  pkg: "package",
  wasm: "WASM",
  csv: "CSV",
  xml: "XML",
  svg: "SVG",
  pdf: "PDF",
  url: "URL",
  api: "API",
  cli: "CLI",
  sql: "SQL",
  http: "HTTP",
  https: "HTTPS",
  ui: "UI",
  id: "ID",
};
const name = (id) => {
  const r = R[id];
  if (!r) return id;
  if (r.type === "design" && !r.label.includes("_")) return r.label;
  const s = r.label.split("_").map((w) => WORD[w] || w).join(" ");
  return s[0].toUpperCase() + s.slice(1);
};
const TEXT = {
  fr: "statement",
  dp: "responsibility",
  need: "statement",
  constraint: "statement",
  assumption: "statement",
  criterion: "statement",
  stakeholder: "role",
  context: "description",
  workload: "description",
  state: "description",
  scenario: "description",
  pv: "note",
  coupling: "reason",
  source: "title",
  design: "boundary",
  decision: "why",
  cells: "because",
};
const text = (r) => r[TEXT[r.type]] || "";
const critText = (c) => c.statement || c.predicate || name(c.id);
const ref = (id, label) => {
  const r = R[id];
  if (!r) return esc(id);
  const a = r.alias && (r.type === "fr" || r.type === "dp")
    ? `<b>${esc(r.alias)}</b> `
    : "";
  const n = r.type === "fr"
    ? esc(r.statement)
    : r.type === "criterion"
    ? esc(critText(r))
    : r.type === "need" || r.type === "constraint" || r.type === "assumption"
    ? esc(text(r))
    : r.type === "source"
    ? esc(r.title)
    : r.type === "expect"
    ? `Expected to be ${esc(r.classification)}`
    : esc(name(id));
  return `<button class="ref k-${r.type}" data-go="${id}">${a}${
    label ? esc(label) : n
  }</button>`;
};
const prose = (s) =>
  esc(s).replace(
    /\b(?:FR|DP)\d+(?:\.\w+)?\b/g,
    (m) =>
      byAlias[m]
        ? `<button class="ref k-${R[byAlias[m]].type}" data-go="${
          byAlias[m]
        }" title="${esc(name(byAlias[m]))}"><b>${m}</b></button>`
        : m,
  );
const ul = (items, c = "") =>
  items.length
    ? `<ul class="${c}">${items.map((x) => `<li>${x}</li>`).join("")}</ul>`
    : "";
const sec = (h, body, note = "") =>
  body ? `<h3>${h}${note ? ` <span>${note}</span>` : ""}</h3>${body}` : "";
const refs = (ids, c = "tight") => ul(arr(ids).map((i) => ref(i)), c);
const STAT = {
  to_validate: ["to validate", "warn"],
  invalidated: ["invalidated", "bad"],
  assumed: ["assumed", ""],
  validated: ["validated", ""],
};
const stat = (s) => {
  const [t, c] = STAT[s || "to_validate"];
  return `<span class="tag ${c}">${t}</span>`;
};
const origin = (r) => {
  const o = {
    user: "Given by the user",
    source: "Stated by a source",
    proposed: "Proposed by the author",
    inferred: "Inferred by the author",
  }[r.origin];
  const c = arr(r.cites);
  return o || c.length
    ? sec(
      "Where this comes from",
      `<p>${o || "Origin not written"}${
        c.length ? ": " + c.map((x) => ref(x)).join(", ") : ""
      }.</p>`,
    )
    : "";
};

const noEvidence = () =>
  T.decision.every((x) => x.candidates.every((c) => !measured(c)));
const provisional = () => {
  const n = T.decision.length,
    p = T.decision.filter((d) => d.provisional).length;
  return p === n
    ? (n === 1 ? "The one decision is" : `All ${n} decisions are`)
    : `${p} of ${n} decisions ${p === 1 ? "is" : "are"}`;
};

const byAlias = {};
for (const r of [...T.fr, ...T.dp]) if (r.alias) byAlias[r.alias] = r.id;
const cap = (s) => s ? s[0].toUpperCase() + s.slice(1) : s;
const human = (s) => cap(String(s || "").replace(/_/g, " "));
const low = (id) => name(id).replace(/^[A-Z](?=[a-z])/, (c) => c.toLowerCase());
const chips = (label, list) =>
  `<div class="scopes" role="group" aria-label="${label}">${
    list.map(([attr, on, t]) =>
      `<button ${attr} aria-pressed="${!!on}">${t}</button>`
    ).join("")
  }</div>`;
const gapCard = (t) => `<p class="gapcard">${t}</p>`;

/* What the page keeps while it is open. Each view adds its own part. */
const S = {
  ctx: D.nav.default_context,
  tab: "overview",
  sel: null,
  depth: 0,
  src: false,
  br: null,
};

/* The branch filter, which every table with one row for each parameter shares. */
const branchChips = () => {
  const l = ROOT.filter((d) => !isLeaf(d));
  return l.length
    ? chips("Part of the design", [
      ['data-br=""', !S.br, "Everything"],
      ...l.map(
        (d) => [
          `data-br="${d}"`,
          S.br === d,
          `${esc(R[d].alias || "")} ${esc(name(d))}`,
        ],
      ),
    ])
    : "";
};
const rowsOf = () =>
  byRank("dp", LIVE).filter((d) =>
    rank.dp[d] != null && (!S.br || dpLine(d).includes(S.br))
  );
const link = (attr, t) => `<button class="ref" ${attr}>${t}</button>`;
const tabLink = (t, label) =>
  hasTab(t) ? link(`data-tab="${t}"`, label) : label;

/* Select inside a view that is already drawn. */
const markSel = () =>
  $$("#view [data-go]").forEach((b) =>
    b.classList.toggle(
      "sel",
      b.dataset.go === S.sel && !b.classList.contains("ref"),
    )
  );

function save(file, href) {
  const a = document.createElement("a");
  a.download = file;
  a.href = href;
  a.click();
}
function saveText(file, type, content) {
  const url = URL.createObjectURL(new Blob([content], { type }));
  save(file, url);
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}

/* The registry. A view has a label, draw(), and, when it can show a new selection without
   being drawn again, mark(). has() tells whether the design has something to show in it.
   The shell knows nothing else about a view, except for these optional members:
     fixed             the drawing does not depend on the width that the spec panel leaves
     enter(sel, kept)  the view opens; it returns what this step of the history must keep
     reveal(sel)       opens what hides the selection
     bring()           scrolls the selection into sight
     key(key)          answers a key and tells whether it did
     hint(td)          the note beside a matrix cell
     asks(id)          tells whether the view already asks about the record
   ACTIONS answer a click on a control by its data attribute, CHANGES answer a select or an
   input by its ID, and RESIZE redraws the lines of a view. */
const VIEWS = {}, ACTIONS = {}, CHANGES = {}, RESIZE = {};
const view = (id, spec) => VIEWS[id] = spec;
ACTIONS.br = (dp) => {
  S.br = dp || null;
  render();
};

/* A scenario counts only in its own context. When another context has more checks, say so. */
const contextName = (key) =>
  key === "unconditional" ? "No specific context" : name(key);
const otherChecks = (criteria, tag = "p") => {
  const more = checkedElsewhere(criteria);
  return more.length
    ? ` <${tag} class="muted">Checked in another context: ${
      more.map(({ key, count }) =>
        `${count} more in ${
          link(`data-ctx="${esc(key)}"`, esc(contextName(key)))
        }`
      ).join(", ")
    }.</${tag}> `
    : "";
};
