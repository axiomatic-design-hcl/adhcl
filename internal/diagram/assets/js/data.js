/* Facts: the payload, its records by ID, and the assessed snapshot of the active context.
   Everything here is an index over what Go delivered. No design fact is computed. */
const D = JSON.parse(document.getElementById("model-data").textContent);
const FILES = Object.fromEntries(D.source_texts.map((s) => [s.file, s.text]));
const arr = (x) => x == null ? [] : Array.isArray(x) ? x : [x];
const uniq = (l) => [...new Set(l)];

/* ---------- records ---------- */
const T = {
  design: [D.design],
  source: D.sources,
  stakeholder: D.stakeholders,
  need: D.needs,
  constraint: D.constraints,
  assumption: D.assumptions,
  context: D.contexts,
  workload: D.workloads,
  state: D.states,
  fr: D.frs,
  dp: D.dps,
  pv: D.pvs,
  module: D.modules,
  flow: D.flows,
  scenario: D.scenarios,
  coupling: D.couplings,
  decision: D.decisions,
  expect: D.expects,
  cells: D.cells,
};
const R = {};
const index = (type, r) => {
  r.type = type;
  R[r.id] = r;
};
for (const [type, list] of Object.entries(T)) {
  list.forEach((r) => index(type, r));
}
for (const f of T.fr) f.criteria.forEach((c) => index("criterion", c));
for (const d of T.decision) d.candidates.forEach((c) => index("candidate", c));

const ACTIVE = new Set([...D.active_fr_ids, ...D.active_dp_ids]);
const live = (id) => ACTIVE.has(id);
const LIVE = D.active_dp_ids;
const controls = (d, f) => R[d].controls.includes(f);
const CONTROLLERS = {}, KIDS = {};
for (const d of LIVE) {
  for (const f of R[d].controls) (CONTROLLERS[f] ??= []).push(d);
}
for (const f of D.active_fr_ids) (KIDS[R[f].parent || ""] ??= []).push(f);
const dpsFor = (f) => CONTROLLERS[f] || [];
const kids = (dp) => KIDS[dp || ""] || [];
const isLeaf = (d) => !kids(d).length;

/* The way up: from a requirement to the parameter that raised it, and so on. */
const parentDp = (fr) => R[fr].parent || null;
const homeOf = (dp) => parentDp(R[dp].controls[0]);
const lineOf = (id, up) => {
  const out = [];
  for (let x = id; x && !out.includes(x); x = up(x)) out.push(x);
  return out;
};
const frLine = (id) =>
  lineOf(id, (f) => {
    const p = parentDp(f);
    return p ? R[p].controls[0] : null;
  });
const dpLine = (id) => lineOf(id, homeOf);

const pvsOf = (d) => T.pv.filter((p) => arr(p.realizes).includes(d));
const modulesOf = (d) => T.module.filter((m) => m.realizes.includes(d));
const modulesUnder = (d) =>
  uniq([
    ...modulesOf(d).map((m) => m.id),
    ...kids(d).flatMap(dpsFor).flatMap(modulesUnder),
  ]);
const needsOf = (f) =>
  R[f].direct_needs.length
    ? { list: R[f].direct_needs, from: f }
    : { list: R[f].inherited_needs, from: arr(R[f].inherited_from)[0] || f };
const frsServing = (n) =>
  top().frs.filter((f) => R[f].direct_needs.includes(n));
const decisionsFor = (d) =>
  T.decision.filter((x) => x.candidates.some((c) => c.dps.includes(d)));
const chosen = (x) => x.candidates.find((c) => c.label === x.selected);
const measured = (c) => (c.information?.basis || "unknown") !== "unknown";
const whyOf = (d) =>
  R[d].why
    ? [{ text: R[d].why }]
    : decisionsFor(d).filter((x) => x.why && arr(chosen(x)?.dps).includes(d))
      .map((x) => ({ text: x.why, from: x.id }));
const unproven = (a) =>
  ["to_validate", "invalidated"].includes(a.status || "to_validate");

/* ---------- the snapshot of the active operating context ---------- */
let SNAP,
  VERIFIED,
  CRIT,
  CODES,
  INFLUENCES,
  PAIRS,
  DEEP,
  SCOPES,
  ROOT,
  trial = null;
const rank = { dp: {}, fr: {} };

/* A record that names a context or a workload counts only where the snapshot applies it. */
const applies = (r) =>
  !r.under || r.under === SNAP.context_id || r.under === SNAP.workload_id;

function useContext(key) {
  SNAP = D.snapshots[key];
  trial = null;
  VERIFIED = new Set(SNAP.verified_criteria);
  CRIT = D.active_fr_ids.flatMap((f) => R[f].criteria).filter(applies);
  CODES = {};
  for (const m of [SNAP.master, ...Object.values(SNAP.matrices)]) {
    m.ordered_frs.forEach((f, i) =>
      m.ordered_dps.forEach((d, j) => CODES[d + ">" + f] = m.grid[i][j])
    );
  }
  INFLUENCES = [...D.influences, ...D.inactive_influences];
  PAIRS = {};
  for (const i of INFLUENCES) (PAIRS[i.from_dp + ">" + i.to_fr] ??= []).push(i);
  addDefaults();
  DEEP = D.influences.filter((i) =>
    i.effect === "material" && applies(i) &&
    homeOf(i.from_dp) !== parentDp(i.to_fr)
  );
  SCOPES = SNAP.matrix_order.map((id) => id === D.design.id ? null : id);
  ROOT = top().dps;
  rerank();
}

/* A cells block states one effect for every pair of its level that no influence lists.
   Each such pair gets a line that points to the block, so that the reader finds the reason. */
function addDefaults() {
  for (const c of T.cells) {
    const m = SNAP.matrices[c.scope];
    if (!m) continue;
    for (const d of m.ordered_dps) {
      for (const f of m.ordered_frs) {
        if (controls(d, f) || written(d, f).some(applies)) continue;
        const i = {
          from_dp: d,
          to_fr: f,
          effect: c.unlisted,
          because: c.because,
          file: c.file,
          line: c.line,
          end_line: c.end_line,
          byDefault: c.id,
        };
        INFLUENCES.push(i);
        (PAIRS[d + ">" + f] ??= []).unshift(i);
      }
    }
  }
}

const NO_SCOPE = {
  classification: "unresolved",
  cycles: [],
  ordered_dps: [],
  ordered_frs: [],
  stages: [],
};
const matrixOf = (parent) => SNAP.matrices[parent || D.design.id] || NO_SCOPE;
/* One level of the design. While a trial runs, its level shows the trial's assessment. */
function scope(parent) {
  const m = matrixOf(parent);
  const t = trial && trialsOf(parent).find((x) => pairOf(x) === trial);
  const shown = t || m;
  return {
    parent,
    dps: shown.ordered_dps,
    frs: shown.ordered_frs,
    loops: shown.cycles,
    kind: shown.classification,
    stages: m.stages,
  };
}
const top = () => scope(null);
const pairOf = (i) => i.from_dp + ">" + i.to_fr;
const trialsOf = (parent) => arr(matrixOf(parent).trials);
const hasTrial = (d, f) =>
  homeOf(d) === parentDp(f) &&
  trialsOf(homeOf(d)).some((t) => t.from_dp === d && t.to_fr === f);

const written = (d, f) => PAIRS[d + ">" + f] || [];
/* material, none, unknown, or null when the spec writes nothing about the pair */
function effect(d, f) {
  const code = CODES[d + ">" + f], w = written(d, f);
  if (code === "0") return "none";
  if (code && code !== "?") return "material";
  if (code || !w.some(applies)) return w.length ? "unknown" : null;
  const said = w.filter(applies).map((i) => i.effect);
  return ["material", "unknown", "none"].find((e) => said.includes(e));
}
const expected = (p) =>
  T.expect.filter((e) => e.scope === (p || D.design.id) && applies(e));
const inLoop = (d, f) => {
  const p = parentDp(f);
  if (!live(d) || homeOf(d) !== p || controls(d, f)) return false;
  return scope(p).loops.some((l) =>
    l.includes(d) && dpsFor(f).some((o) => l.includes(o))
  );
};

/* Reading position of every requirement and parameter, level inside level. */
function rerank() {
  let i = 0, j = 0;
  rank.dp = {};
  rank.fr = {};
  (function walk(p) {
    const s = scope(p);
    for (const d of s.dps) {
      rank.dp[d] = i++;
      for (const f of s.frs) {
        if (controls(d, f)) rank.fr[f] ??= j++;
      }
      if (!isLeaf(d)) walk(d);
    }
    for (const f of s.frs) rank.fr[f] ??= j++;
  })(null);
}
const byRank = (t, l) =>
  l.slice().sort((a, b) => (rank[t][a] ?? 1e6) - (rank[t][b] ?? 1e6));
const backward = (d, f) => {
  if (effect(d, f) !== "material" || controls(d, f)) return false;
  if (homeOf(d) !== parentDp(f) && related(d, f)) return false;
  const o = dpsFor(f)[0];
  return o != null && rank.dp[d] > rank.dp[o];
};
/* true when one of the two sits inside the other's branch */
const related = (d, f) =>
  frLine(f).some((x) => controls(d, x)) ||
  dpLine(d).some((x) => controls(x, f));

/* A pair with no record of its own can be covered by the pair one level up, or hold pairs below. */
function above(d, f) {
  if (written(d, f).length || related(d, f)) return null;
  let best = null;
  dpLine(d).forEach((a, i) =>
    frLine(f).forEach((b, j) => {
      if (
        written(a, b).length && !controls(a, b) && (!best || i + j < best.s)
      ) best = { d: a, f: b, s: i + j };
    })
  );
  return best;
}
const below = (d, f) =>
  controls(d, f)
    ? []
    : DEEP.filter((i) =>
      !(i.from_dp === d && i.to_fr === f) && dpLine(i.from_dp).includes(d) &&
      frLine(i.to_fr).includes(f)
    );

/* ---------- checks ---------- */
const checksOf = (s) => arr(s.steps).length > 0 && applies(s);
const verifiedBy = (c) =>
  VERIFIED.has(c)
    ? T.scenario.filter((s) => s.verifies.includes(c) && checksOf(s))
    : [];
const checked = (l) => l.filter((c) => VERIFIED.has(c)).length;
/* Other contexts whose snapshot checks criteria of the list that this one leaves unchecked. */
const checkedElsewhere = (l) => {
  const open = l.filter((c) => !VERIFIED.has(c));
  return Object.entries(D.snapshots).map(([key, snapshot]) => ({
    key,
    count: open.filter((c) => snapshot.verified_criteria.includes(c)).length,
  })).filter((x) => x.count);
};
const criteriaOf = (f) => R[f].criteria.filter(applies).map((c) => c.id);
const critIn = (f) => [
  ...criteriaOf(f),
  ...dpsFor(f).flatMap(kids).flatMap(critIn),
];
const branch = (id) => {
  const r = R[id];
  if (r?.type === "criterion") return branch(r.fr);
  if (r?.type === "fr") return dpsFor(frLine(id).at(-1))[0];
  if (r?.type === "dp") return dpLine(id).at(-1);
  return null;
};

/* Requirements that a written influence of the parameter moves, at any level. The impact list
   of the snapshot holds the smallest requirements only. */
const affects = (d) =>
  D.influences.filter((i) =>
    i.from_dp === d && effect(d, i.to_fr) === "material" &&
    !controls(d, i.to_fr)
  ).map((i) => i.to_fr);

/* ---------- what a change to a parameter, or a false premise, reaches ---------- */
function ripple(id) {
  const r = R[id], hits = new Map(), maybe = new Map();
  const hit = (f, h) => hits.has(f) ? hits.get(f).push(h) : hits.set(f, [h]);
  const said = (d, f) =>
    written(d, f).find((i) => i.effect === "material" && applies(i));
  let open = [], needs = [], scenarios = [];
  if (r.type === "dp") {
    const impact = SNAP.impacts[id];
    r.controls.forEach((f) =>
      hit(f, { own: true, d: id, text: said(id, f)?.mechanism })
    );
    uniq([
      ...impact.affected_frs,
      ...affects(id),
    ]).filter((f) => !hits.has(f)).forEach((f) =>
      hit(f, {
        d: id,
        text: said(id, f)?.mechanism,
        under: said(id, f)?.under,
      })
    );
    for (const a of dpLine(id).slice(1)) {
      D.influences.filter((i) =>
        i.from_dp === a && effect(a, i.to_fr) === "material" &&
        !hits.has(i.to_fr) && !controls(a, i.to_fr)
      ).forEach((i) => maybe.set(i.to_fr, { d: a, text: i.mechanism }));
    }
    /* A pair that the spec settles for a larger requirement is not open for its parts. */
    open = impact.possible_frs.filter((f) =>
      !maybe.has(f) && !above(id, f) && !frLine(f).some((x) => hits.has(x))
    );
    needs = impact.needs;
    scenarios = impact.scenarios;
  } else {
    LIVE.filter((d) => arr(R[d].holds_if).includes(id)).forEach((d) =>
      R[d].controls.forEach((f) => hit(f, { d, rests: true }))
    );
    D.influences.filter((i) => arr(i.holds_if).includes(id)).forEach((i) =>
      hit(i.to_fr, { d: i.from_dp, text: i.mechanism, claim: true })
    );
  }
  const frs = byRank("fr", [...hits.keys()]), crit = frs.flatMap(criteriaOf);
  return {
    hits,
    frs,
    maybe,
    open,
    needs: uniq([...needs, ...frs.flatMap((f) => needsOf(f).list)]),
    scenarios: uniq([
      ...scenarios,
      ...crit.flatMap(verifiedBy).map((s) => s.id),
    ]),
    gaps: crit.filter((c) => !VERIFIED.has(c)),
  };
}

useContext(D.nav.default_context);
