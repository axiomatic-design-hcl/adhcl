/* Axiomatic Design: the matrices between the domains, the premises, and the findings. */
Object.assign(S, {
  focus: null,
  open: new Set(),
  nall: false,
  real: "pv",
  tier: "design",
  code: null,
});
function visible() {
  const frs = [], dps = [], blocks = [];
  (function walk(p, depth) {
    const s = scope(p), a = dps.length, b = frs.length;
    const done = new Set();
    for (const d of s.dps) {
      dps.push(d);
      const mine = s.frs.filter((f) =>
        R[d].controls.includes(f) && !done.has(f)
      );
      mine.forEach((f) => {
        done.add(f);
        frs.push({ id: f, depth, dp: d });
      });
      if (kids(d).length && S.open.has(d)) walk(d, depth + 1);
    }
    s.frs.filter((f) => !done.has(f)).forEach((f) =>
      frs.push({ id: f, depth, dp: null })
    );
    if (p !== S.focus) {
      blocks.push({ p, c: [a, dps.length - 1], r: [b, frs.length - 1] });
    }
  })(S.focus, 0);
  return { frs, dps, blocks };
}
const says = {
  uncoupled:
    "Uncoupled: each parameter affects only its own outcome, so you can change them in any order.",
  decoupled:
    "Decoupled: every effect runs forward. Settle the parameters from left to right, and a later choice never undoes an earlier outcome.",
  unresolved:
    "Unresolved: some effects are unknown or not written, so no order can be read from the matrix yet.",
};
const looped = (p) => scope(p).loops.length > 0;
view("design", {
  label: "FRs to DPs",
  mark: mark,
  bring: bringMark,
  reveal: revealInMatrix,
  key: (key) => parts(S.sel) && key.startsWith("Arrow") && stepCell(key),
  hint: influenceNote,
  draw() {
    const v = visible(), n = v.dps.length, s = scope(S.focus);
    const w = $("#view").clientWidth - 52;
    const lab = innerWidth < 860 ? 190 : n > 26 ? 264 : n > 14 ? 330 : 380;
    const c = Math.max(16, Math.min(46, Math.floor((w - lab) / n)));
    const all = SCOPES.every((p) => p === null || S.open.has(p)) &&
      S.focus === null;
    const loopTxt = s.loops.map((l) =>
      l.map((d) => `${esc(R[d].alias || "")} ${esc(name(d))}`).join(" and ")
    ).join("; ");
    const deepLoop = SCOPES.filter((p) =>
      p && p !== S.focus && looped(p) &&
      (!S.focus || dpLine(p).includes(S.focus))
    );
    const head = S.focus
      ? `How ${
        esc(name(S.focus).replace(/^[A-Z](?=[a-z])/, (x) => x.toLowerCase()))
      } works inside`
      : "What each design choice affects";
    $("#view").innerHTML = `<div class="lead"><h2>${head}</h2><p>${
      S.focus ? "" : "<b>Top level.</b> "
    }${
      s.kind === "coupled"
        ? `Coupled: ${loopTxt} affect each other’s outcomes, so no order settles one before the other.`
        : says[s.kind] + (loopTxt
          ? ` One thing is known: ${loopTxt} affect each other’s outcomes.`
          : "")
    }${
      deepLoop.length
        ? ` A coupling remains deeper, inside ${
          deepLoop.map((x) =>
            `<button class="ref k-dp" data-focus="${x}"><b>${
              esc(R[x].alias || "")
            }</b> ${esc(name(x))}</button>`
          ).join(" and ")
        }.`
        : ""
    }${
      expected(S.focus).map((x) =>
        x.classification === s.kind
          ? ` <button class="ref" data-go="${x.id}">The design expects this.</button>`
          : ` <button class="ref" data-go="${x.id}"><span class="tag warn">The design expects ${
            esc(x.classification)
          }</span></button>`
      ).join("")
    }</p></div>
  <div class="scopes" role="group" aria-label="Part of the design">${
      SCOPES.map((p) =>
        `<button data-focus="${p || ""}" aria-pressed="${
          S.focus === p && !all
        }">${p ? `${esc(R[p].alias || "")} ${esc(name(p))}` : "Top level"}${
          looped(p) ? '<i title="Contains a coupling"></i>' : ""
        }</button>`
      ).join("")
    }<button data-all aria-pressed="${all}">Everything</button></div>
  ${
      trial
        ? `<div class="wif"><span>Trial: one influence is set aside. The design files are unchanged.</span><button data-reset>Put back</button></div>`
        : ""
    }
  <div class="key"><span><i class="mk ctrl"></i>controls</span><span><i class="mk material"></i>also affects</span>${
      s.loops.length || all
        ? '<span><i class="mk back"></i>runs back against the order</span>'
        : ""
    }<span><i class="mk none"></i>no effect, reason written</span><span><i class="mk unknown"></i>effect not known</span><span class="muted">empty: nothing written</span>${
      v.blocks.length
        ? '<span><i class="mk wsh"></i>effect written one level up</span>'
        : ""
    }<span><i class="deep"></i>more written deeper</span></div>
  ${all && SCOPES.length > 1 ? whole() : ""}
  <div class="mxw"><table class="mx ${
      c < 30 ? "small" : ""
    }" style="--c:${c}px;--l:${lab}px;--hf:${c < 20 ? 12 : 13.5}px;--rf:${
      c < 24 ? 13 : 14.5
    }px"><thead><tr><th class="corner">Read a row to see what can change an outcome.<br>Read a column to see what a choice moves.</th>${
      v.dps.map((d) =>
        `<th data-col="${d}"><button class="ch k-dp" data-go="${d}"><b>${
          esc(R[d].alias || "")
        }</b> ${esc(name(d))}</button></th>`
      ).join("")
    }</tr></thead><tbody>
  ${
      v.frs.map((r, i) => {
        const kid = r.dp && kids(r.dp).length;
        const op = S.open.has(r.dp);
        return `<tr data-row="${r.id}"><th><div class="rh" style="padding-left:${
          6 + r.depth * 18
        }px">${
          kid
            ? `<button class="tw" data-tw="${r.dp}" aria-expanded="${op}" aria-label="${
              op ? "Close" : "Open"
            } ${esc(name(r.dp))}">${op ? "−" : "+"}</button>`
            : '<span class="tw"></span>'
        }<button class="lab k-fr" data-go="${r.id}" title="${
          esc(R[r.id].statement)
        }"><b>${esc(R[r.id].alias || "")}</b> <span>${
          esc(n > 26 ? name(r.id) : R[r.id].statement)
        }</span></button></div></th>${
          v.dps.map((d, j) => cell(d, r.id, i, j, v)).join("")
        }</tr>`;
      }).join("")
    }</tbody></table></div>`;
    mark();
  },
});
/* What the tool says about all smallest parts taken together, across the levels. */
function whole() {
  const m = SNAP.master;
  return `<p class="sub2"><b>${
    human(m.classification)
  } as a whole.</b> adhcl also assesses the ${
    plural(m.ordered_dps.length, "smallest part")
  } together, across all levels. ${
    esc(D.guide.classifications[m.classification])
  }</p>`;
}
ACTIONS.focus = (dp) => {
  S.focus = dp || null;
  S.open.clear();
  shown = "";
  go("design", S.tab === "design" && S.sel && inMatrix(S.sel) ? S.sel : null);
};
ACTIONS.all = () => {
  S.focus = null;
  SCOPES.forEach((p) => p && S.open.add(p));
  render();
};
ACTIONS.tw = (dp) => {
  if (!S.open.delete(dp)) S.open.add(dp);
  render();
  $(`[data-tw="${dp}"]`)?.focus({ preventScroll: true });
};
/* A trial shows the assessment that Go made without one influence. */
const setTrial = (pair) => {
  trial = pair;
  rerank();
  render();
};
ACTIONS.trial = (pair) => setTrial(trial === pair ? null : pair);
ACTIONS.reset = () => setTrial(null);
/* Open the levels that hold the selection. */
function revealInMatrix(sel) {
  const ids = parts(sel) || [sel];
  const isDp = (id) => R[id].type === "dp";
  if (!ids.every((id) => ["fr", "dp"].includes(R[id]?.type))) return;
  if (inMatrix(sel)) return;
  const homes = ids.map((id) => isDp(id) ? homeOf(id) : parentDp(id));
  if (homes.every((h) => h === homes[0])) {
    S.focus = homes[0];
    S.open.clear();
    return;
  }
  S.focus = null;
  for (const h of homes) for (let x = h; x; x = homeOf(x)) S.open.add(x);
}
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
/* The notes beside a cell: the written reason of an influence, or a link of another matrix. */
function influenceNote(td) {
  const [d, f] = td.dataset.pair.split(">");
  const w = written(d, f)[0],
    u = above(d, f),
    i = w || (u && written(u.d, u.f)[0]);
  const A = R[d].alias || "", B = R[f].alias || "";
  const own = controls(d, f), eff = w ? effect(d, f) : null;
  return `<b><span class="t-dp">${esc(A)} ${esc(name(d))}</span> ${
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
}
const linkNote = (verb) => (td) => {
  const [a, b] = td.dataset.pair.split(">");
  return $(".mk", td) ? `${ref(a)} ${verb} ${ref(b)}` : "";
};
/* A matrix keeps its heads in place, so a cell must clear them on both sides. */
function bringMark() {
  const e = $(".mx .pin") || $(".mx tbody th.hot") || $(".mx thead th.hot");
  bringInto(e, $(".mx thead")?.getBoundingClientRect().height);
  if (e?.tagName !== "TD") return;
  const v = $("#view"),
    o = v.getBoundingClientRect(),
    b = e.getBoundingClientRect(),
    l = o.left + (innerWidth < 860 ? 190 : 264);
  if (b.right > o.right) v.scrollLeft += b.right - o.right + 20;
  else if (b.left < l) v.scrollLeft -= l - b.left;
}
function inMatrix(sel) {
  const v = visible();
  return (parts(sel) || [sel]).every((i) =>
    v.dps.includes(i) || v.frs.some((f) => f.id === i)
  );
}
function cell(d, f, i, j, v) {
  const e = effect(d, f), own = controls(d, f), pair = d + ">" + f;
  let k = "", c = "";
  if (trial === pair) k = "off";
  else if (own) k = e === "material" ? "ctrl" : "ctrl open";
  else if (e === "material") {
    k = backward(d, f) ? "back" : inLoop(d, f) ? "material loop" : "material";
  } else if (e) k = e;
  else {
    const u = above(d, f);
    if (u && effect(u.d, u.f) === "material") c += " wash";
  }
  for (const b of v.blocks) {
    if (i >= b.r[0] && i <= b.r[1] && j >= b.c[0] && j <= b.c[1]) {
      if (!c.includes("wash") && !c.includes(" in")) c += " in";
      if (i === b.r[0]) c += " ft";
      if (i === b.r[1]) c += " fb";
      if (j === b.c[0]) c += " fl";
      if (j === b.c[1]) c += " fr";
    }
  }
  const dn = below(d, f);
  if (
    dn.some((x) =>
      !v.dps.includes(x.from_dp) || !v.frs.some((y) => y.id === x.to_fr)
    )
  ) c += " deep";
  return `<td class="${c.trim()}" data-pair="${pair}">${
    k ? `<i class="mk ${k}"></i>` : ""
  }</td>`;
}
function mark() {
  const p = parts(S.sel), t = $("#view .mx");
  if (!t) return;
  $$(".hot,.pin", t).forEach((x) => x.classList.remove("hot", "pin"));
  if (p) {
    $(`[data-pair="${S.sel}"]`, t)?.classList.add("pin");
    $(`[data-col="${p[0]}"]`, t)?.classList.add("hot");
    $(`[data-row="${p[1]}"] th`, t)?.classList.add("hot");
    return;
  }
  if (!S.sel) return;
  const c = $(`[data-col="${S.sel}"]`, t), r = $(`[data-row="${S.sel}"]`, t);
  if (c) {
    c.classList.add("hot");
    $$(`[data-pair^="${S.sel}>"]`, t).forEach((x) => x.classList.add("hot"));
  }
  if (r) $$("th,td", r).forEach((x) => x.classList.add("hot"));
}

function grid({ rows, cols, cell, rl, cl, lab, corner }) {
  const n = cols.length,
    w = $("#view").clientWidth - 52,
    c = Math.max(18, Math.min(46, Math.floor((w - lab) / Math.max(n, 1))));
  return `<div class="mxw"><table class="mx" style="--c:${c}px;--l:${lab}px;--hf:${
    c < 20 ? 12 : 13.5
  }px;--rf:14px"><thead><tr><th class="corner">${corner}</th>${
    cols.map((x) =>
      `<th data-col="${x}"><button class="ch k-${R[x].type}" data-go="${x}">${
        cl(x)
      }</button></th>`
    ).join("")
  }</tr></thead><tbody>${
    rows.map((y) =>
      `<tr data-row="${y}"><th><div class="rh" style="padding-left:12px">${
        rl(y)
      }</div></th>${
        cols.map((x) => {
          const k = cell(x, y);
          return `<td data-pair="${x}>${y}">${
            k ? `<i class="mk ${k}"></i>` : ""
          }</td>`;
        }).join("")
      }</tr>`
    ).join("")
  }</tbody></table></div>`;
}
view("mneeds", {
  label: "Needs to FRs",
  mark: mark,
  bring: bringMark,
  hint: linkNote("answers"),
  draw() {
    const cols = S.nall
      ? byRank(
        "fr",
        D.active_fr_ids,
      )
      : top().frs;
    const lab = innerWidth < 860 ? 190 : 330;
    const empty = T.need.filter((n) =>
        !D.active_fr_ids.some((f) =>
          R[f].direct_needs.includes(n.id)
        )
      )
        .length,
      lone = top().frs.filter((f) => !arr(R[f].direct_needs).length).length;
    const cell = (f, n) =>
      arr(R[f].direct_needs).includes(n)
        ? "ctrl"
        : S.nall && needsOf(f).list.includes(n)
        ? "material"
        : "";
    const kn = T.fr.filter((f) => f.parent).length;
    const ord = T.need.slice().sort((a, b) =>
      Math.min(99, ...frsServing(a.id).map((f) => rank.fr[f] ?? 99)) -
      Math.min(99, ...frsServing(b.id).map((f) => rank.fr[f] ?? 99))
    ).map((n) => n.id);
    $("#view").innerHTML =
      `<div class="lead"><h2>Which requirements answer each need</h2><p>${
        empty
          ? `${plural(empty, "need")} ${
            empty === 1 ? "has" : "have"
          } no functional requirement yet.`
          : "Every need has at least one functional requirement."
      } ${
        lone
          ? `${plural(lone, "top-level requirement")} ${
            lone === 1 ? "names" : "name"
          } no need.`
          : "Every top-level requirement traces back to a need."
      }</p></div>
  ${
        kn
          ? chips("Level", [['data-nall=""', !S.nall, "Top level"], [
            'data-nall="1"',
            S.nall,
            "All levels",
          ]])
          : ""
      }
  <div class="key"><span><i class="mk ctrl"></i>answers this need</span>${
        S.nall
          ? '<span><i class="mk material"></i>carried down from the requirement above</span>'
          : ""
      }</div>
  ${
        grid({
          rows: ord,
          cols,
          cell,
          lab,
          corner:
            "Read a row to see what answers a need.<br>Read a column to see why a requirement exists.",
          rl: (n) =>
            `<button class="lab wrapl" data-go="${n}"><span>${
              esc(R[n].statement)
            }</span></button>`,
          cl: (f) => `<b>${esc(R[f].alias || "")}</b> ${esc(name(f))}`,
        })
      }`;
    mark();
  },
});
ACTIONS.nall = (all) => {
  S.nall = !!all;
  render();
};
view("mpv", {
  label: "DPs to PVs",
  has: () => T.pv.length || T.module.length,
  mark: mark,
  bring: bringMark,
  hint: linkNote("realizes"),
  draw() {
    const both = T.pv.length && T.module.some((m) => arr(m.realizes).length);
    const t = both ? S.real : T.pv.length ? "pv" : "module";
    const ds = rowsOf();
    const cols = T[t].filter((p) => arr(p.realizes).some((d) => ds.includes(d)))
      .map((p) => p.id).sort((a, b) =>
        Math.min(...arr(R[a].realizes).map((d) => rank.dp[d] ?? 1e6)) -
        Math.min(...arr(R[b].realizes).map((d) => rank.dp[d] ?? 1e6))
      );
    const miss = ds.filter((d) =>
        isLeaf(d) && !cols.some((p) => arr(R[p].realizes).includes(d))
      ),
      many = cols.filter((p) => arr(R[p].realizes).length > 1);
    const w = t === "pv"
      ? ["process variable", "process variables"]
      : ["module", "modules"];
    $("#view").innerHTML =
      `<div class="lead"><h2>What makes each design parameter real</h2><p>${
        miss.length
          ? `${plural(miss.length, "leaf parameter")} ${
            miss.length === 1 ? "has" : "have"
          } no ${w[0]}: ${miss.map((d) => ref(d)).join(", ")}.`
          : `Every leaf parameter has a ${w[0]}.`
      } ${
        many.length
          ? `${plural(many.length, ...w)} ${
            many.length === 1 ? "realizes" : "realize"
          } more than one parameter, so a change there can touch several.`
          : ""
      } The spec records which ${
        w[0]
      } realizes a parameter, not side effects between them, so this matrix gets no independence class.</p></div>
  ${
        both
          ? chips("Columns", [[
            'data-real="pv"',
            t === "pv",
            `Process variables (${T.pv.length})`,
          ], [
            'data-real="module"',
            t === "module",
            `Modules (${
              T.module.filter((m) => arr(m.realizes).length).length
            })`,
          ]])
          : ""
      }${branchChips()}
  <div class="key"><span><i class="mk ctrl"></i>realizes</span><span class="muted">A row in grey is made real through its parts.</span></div>
  ${
        grid({
          rows: ds,
          cols,
          cell: (p, d) => arr(R[p].realizes).includes(d) ? "ctrl" : "",
          lab: innerWidth < 860 ? 190 : 290,
          corner:
            "Read a row to see where a parameter is built.<br>Read a column to see what one place holds.",
          rl: (d) =>
            `<button class="lab k-dp ${
              isLeaf(d) ? "" : "muted"
            }" data-go="${d}" style="padding-left:${
              (dpLine(d).length - 1) * 14
            }px"><b>${esc(R[d].alias || "")}</b> <span>${
              esc(name(d))
            }</span></button>`,
          cl: (p) => esc(name(p)),
        })
      }`;
    mark();
  },
});
ACTIONS.real = (kind) => {
  S.real = kind;
  render();
};
view("premises", {
  label: "Premises",
  has: () => T.assumption.length + T.constraint.length + T.state.length,
  draw() {
    const order = { invalidated: 0, to_validate: 1, assumed: 2, validated: 3 };
    const use = (a) => [
      ...LIVE.filter((d) => arr(R[d].holds_if).includes(a.id)),
      ...D.influences.filter((i) => arr(i.holds_if).includes(a.id)).map((i) =>
        i.to_fr
      ),
    ];
    const as = T.assumption.slice().sort((a, b) =>
      order[a.status || "to_validate"] - order[b.status || "to_validate"] ||
      use(b).length - use(a).length
    );
    const tv = as.filter((a) => order[a.status || "to_validate"] < 2).length;
    $("#view").innerHTML =
      `<div class="lead"><h2>What must stay true for the design to hold</h2><p>${tv} of ${as.length} premises are still to validate. A number counts the design parameters and influences in that branch that rest on the premise.</p></div>
  <table class="tb"><thead><tr><th>Assumption</th><th></th>${heads()}${
        T.context.map((c, i) =>
          `<th class="v ${i ? "" : "gap"}"><button data-go="${c.id}">${
            esc(name(c.id))
          }</button></th>`
        ).join("")
      }</tr></thead><tbody>${
        as.map((a) =>
          row(
            a,
            esc(a.statement),
            `<td>${stat(a.status)}</td>${strip(use(a), "f")}${
              T.context.map((c, i) =>
                `<td class="n ${i ? "" : "gap"}">${
                  arr(c.assumes).includes(a.id) ? "●" : ""
                }</td>`
              ).join("")
            }`,
          )
        ).join("")
      }</tbody></table>
  <h2 class="sec">Limits on every solution</h2><p class="sub">A number counts the outcomes and parameters in that branch that must stay within the limit.</p>
  <table class="tb"><thead><tr><th>Constraint</th><th>Kind</th>${heads()}</tr></thead><tbody>${
        T.constraint.map((c) =>
          row(
            c,
            esc(c.statement),
            `<td>${esc(c.kind || "")}</td>${
              strip(
                [...T.fr, ...T.dp].filter((x) =>
                  live(x.id) && arr(x.bounded_by).includes(c.id)
                )
                  .map((x) => x.id),
                "w",
              )
            }`,
          )
        ).join("")
      }</tbody></table>
  ${
        T.state.length
          ? `<h2 class="sec">State the design keeps</h2><p class="sub">One owner each. Everyone else only reads.</p><table class="tb"><thead><tr><th>State</th><th>Owner</th><th>Readers</th></tr></thead><tbody>${
            T.state.map((s) =>
              row(
                s,
                `<b>${esc(name(s.id))}</b><small>${esc(s.description)}</small>`,
                `<td>${
                  T.dp.filter((d) => arr(d.owns_state).includes(s.id)).map((
                    d,
                  ) =>
                    ref(d.id)
                  ).join(", ") ||
                  '<span class="muted">Not written</span>'
                }</td><td>${
                  T.dp.filter((d) =>
                    arr(d.reads_state).includes(s.id) &&
                    !arr(d.owns_state).includes(s.id)
                  ).map((d) => ref(d.id)).join(", ") ||
                  '<span class="muted">None</span>'
                }</td>`,
              )
            ).join("")
          }</tbody></table>`
          : ""
      }`;
  },
});

/* ---------- findings ---------- */
const TIERS = [["design", "Gaps in the design"], [
  "evidence",
  "Claims without evidence",
], ["", "All"]];
const MOST = 120;
function findings() {
  const gaps = SNAP.support_gap_inf.map((n) => {
    const i = D.influences[n];
    return {
      code: "support_gap",
      tier: "evidence",
      pair: pairOf(i),
      message: "The claimed influence has no reviewed support.",
      loc: i.loc,
    };
  });
  return [...SNAP.findings, ...gaps];
}
view("findings", {
  label: "Findings",
  draw() {
    const all = findings(),
      inTier = all.filter((x) => !S.tier || x.tier === S.tier);
    const codes = uniq(inTier.map((x) => x.code));
    if (!codes.includes(S.code)) S.code = null;
    const list = inTier.filter((x) => !S.code || x.code === S.code);
    const count = (code) => inTier.filter((x) => x.code === code).length;
    const g = S.code && D.guide.codes[S.code];
    const subject = (x) => {
      const pair = x.pair && x.pair.split(">");
      if (pair) {
        return link(
          `data-go="${x.pair}"`,
          `<b>${esc(R[pair[0]].alias || "")}</b> ${esc(name(pair[0]))} on <b>${
            esc(R[pair[1]].alias || "")
          }</b> ${esc(name(pair[1]))}`,
        );
      }
      if (x.subject === "master") return "The whole design";
      return R[x.subject] ? ref(x.subject) : `<code>${esc(x.subject)}</code>`;
    };
    $("#view").innerHTML =
      `<div class="lead"><h2>What adhcl still reports</h2><p>${
        plural(SNAP.error_count, "error")
      } and ${
        plural(SNAP.warning_count, "warning")
      }, from the same checks as <code>adhcl validate</code>. A gap in the design asks for a change to the spec. A claim without evidence asks for a review or a measurement.</p></div>${
        chips(
          "Kind of finding",
          TIERS.map(([k, t]) => [
            `data-tier="${k}"`,
            S.tier === k,
            `${t} (${
              k ? findingsIn(k) : findingsIn("design") + findingsIn("evidence")
            })`,
          ]),
        )
      }${
        codes.length > 1
          ? chips("Finding", [
            ['data-code=""', !S.code, "Every finding"],
            ...codes.map((
              c,
            ) => [
              `data-code="${esc(c)}"`,
              S.code === c,
              `${esc(human(c))} (${count(c)})`,
            ]),
          ])
          : ""
      }${
        g ? `<p class="sub2"><b>${esc(g.meaning)}</b> ${esc(g.action)}</p>` : ""
      }${
        list.length
          ? `<table class="tb fd"><thead><tr><th>Finding</th><th>About</th><th>Where</th></tr></thead><tbody>${
            list.slice(0, MOST).map((x) =>
              `<tr><td><span class="tag ${
                x.severity === "error" ? "bad" : ""
              }">${esc(human(x.code))}</span><p>${prose(x.message)}</p>${
                g
                  ? ""
                  : `<p class="muted">${
                    esc(D.guide.codes[x.code]?.action || "")
                  }</p>`
              }</td><td>${subject(x)}</td><td class="muted">${
                esc(x.loc)
              }</td></tr>`
            ).join("")
          }</tbody></table>${
            list.length > MOST
              ? `<p class="muted">The first ${MOST} of ${list.length} are shown. Choose one finding to see fewer.</p>`
              : ""
          }`
          : gapCard("adhcl reports nothing here.")
      }`;
  },
});
ACTIONS.tier = (tier) => {
  S.tier = tier;
  S.code = null;
  render();
};
ACTIONS.code = (code) => {
  S.code = code || null;
  render();
};
