/* Engineering: build order, what if, and scenarios. */
S.start = null;
view("build", {
  label: "Build order",
  has: () => LIVE.length,
  mark: markSel,
  draw() {
    const s = scope(S.focus), rows = s.stages;
    const pre = Object.fromEntries(s.dps.map((d) => [
      d,
      s.dps.filter((x) =>
        x !== d &&
        R[d].controls.some((f) =>
          !controls(x, f) && effect(x, f) === "material"
        )
      ),
    ]));
    const code = (d) =>
      uniq(
        (function u(x) {
          return [...pvsOf(x), ...kids(x).flatMap(dpsFor).flatMap(u)];
        })(d).map((p) => p.address).filter(Boolean),
      );
    const card = (d) => {
      const f = R[d].controls,
        cs = uniq(f.flatMap(critIn)),
        ms = modulesUnder(d),
        k = kids(d).length,
        c = code(d),
        l = s.loops.find((l) => l.includes(d));
      return `<div class="card step ${
        l ? "loop" : ""
      }"><button class="stt" data-go="${d}"><span class="t-dp"><b>${
        esc(R[d].alias || "")
      }</b></span> ${esc(name(d))}</button><p>${
        f.map((x) => esc(R[x].statement)).join(" ")
      }</p>
    <dl>${
        ms.length
          ? `<dt>Module${ms.length > 1 ? "s" : ""}</dt><dd>${
            ms.slice(0, 4).map((m) => ref(m)).join(", ")
          }${ms.length > 4 ? ` and ${ms.length - 4} more` : ""}</dd>`
          : ""
      }${
        c.length
          ? `<dt>Code</dt><dd>${
            c.slice(0, 3).map((x) => `<code>${esc(x)}</code>`).join(", ")
          }${c.length > 3 ? ` and ${c.length - 3} more` : ""}</dd>`
          : ""
      }${
        cs.length
          ? `<dt>Done when</dt><dd>${
            plural(cs.length, "criterion", "criteria")
          }${
            checked(cs) < cs.length
              ? `, <span class="t-prem">${
                cs.length - checked(cs)
              } without a check</span>`
              : ", all with a check"
          }</dd>`
          : ""
      }${
        pre[d].length
          ? `<dt>After</dt><dd>${
            pre[d].map((x) =>
              `<button class="ref" data-go="${x}">${
                esc(R[x].alias || name(x))
              }</button>`
            ).join(", ")
          }</dd>`
          : ""
      }</dl>${
        l
          ? `<p class="lp">Settle together with ${
            l.filter((x) => x !== d).map((x) =>
              ref(x)
            ).join(" and ")
          }. They affect each other.</p>`
          : ""
      }${
        k
          ? `<button class="act" data-bfocus="${d}">Open its ${
            plural(k, "part")
          }</button>`
          : ""
      }</div>`;
    };
    $("#view").innerHTML = `<div class="lead"><h2>${
      !rows.length
        ? "The build order is not known yet"
        : S.focus
        ? `Build ${esc(low(S.focus))} in ${plural(rows.length, "stage")}`
        : `Build it in ${plural(rows.length, "stage")}`
    }</h2><p>Choices in the same stage do not affect each other, so different people can work on them at the same time. A choice can change the results of later stages. This is the order in which to settle the design, not the order in which the program runs.${
      s.kind === "unresolved"
        ? ' <span class="tag warn">Some effects are not known or not written, so this order can change.</span>'
        : ""
    }</p>${otherChecks(CRIT.map((c) => c.id))}</div>
  ${
      SCOPES.length > 1
        ? chips(
          "Part of the design",
          SCOPES.map(
            (p) => [
              `data-bfocus="${p || ""}"`,
              S.focus === p,
              p ? `${esc(R[p].alias || "")} ${esc(name(p))}` : "Top level",
            ],
          ),
        )
        : ""
    }
  <ol class="stages">${
      rows.map((r, i) =>
        `<li class="${r.length === 1 ? "one" : ""}"><div class="sn"><b>Stage ${
          i + 1
        }</b><span class="muted">${
          r.length > 1 && r.some((d) => !s.loops.some((l) => l.includes(d)))
            ? `${r.length} in parallel`
            : r.length > 1
            ? "one joint step"
            : "one step"
        }</span></div><div class="sc">${r.map(card).join("")}</div></li>`
      ).join("")
    }</ol>${
      rows.length
        ? ""
        : `<p>${
          s.dps.length
            ? "The requirements and the parameters of this level do not pair one to one, so adhcl derives no order. The parameters are:"
            : "No design parameter is written at this level."
        }</p>${refs(s.dps)}`
    }`;
    markSel();
  },
});
ACTIONS.bfocus = (dp) => {
  S.focus = dp || null;
  S.open.clear();
  go("build", null);
};

view("whatif", {
  label: "What if",
  has: () => LIVE.length,
  mark: () => drawRipple(),
  enter(sel, kept) {
    const type = R[sel]?.type;
    if ((type === "dp" && live(sel)) || type === "assumption") S.start = sel;
    else if (kept) S.start = kept;
    return S.start;
  },
  asks: (id) => S.start === id,
  draw() {
    const load = (a) => {
        const x = ripple(a);
        return x.frs.length;
      },
      alive = byRank("dp", LIVE);
    S.start = S.start || alive.slice().sort((a, b) => load(b) - load(a))[0];
    const id = S.start, r = R[id], x = ripple(id), dp = r.type === "dp";
    const card = (f) => {
      const h = x.hits.get(f),
        loop = dp && inLoop(id, f),
        ms = [...new Set(dpsFor(f).flatMap(modulesUnder))];
      return `<button class="card k-fr ${h.some((y) => y.own) ? "own" : ""} ${
        loop ? "loop" : ""
      }" data-go="${f}"><b>${esc(R[f].alias || "")}</b> ${esc(R[f].statement)}${
        h.map((y) =>
          y.rests
            ? `<small>Controlled by ${esc(R[y.d].alias || "")} ${
              esc(name(y.d))
            }, which holds only if this is true.</small>`
            : y.claim
            ? `<small>The effect of ${esc(R[y.d].alias || "")} ${
              esc(name(y.d))
            } on it holds only if this is true.</small>`
            : `<small>${y.own ? "Its own outcome. " : ""}${
              esc(y.text || "")
            }</small>`
        ).join("")
      }${
        loop
          ? '<small class="lp">This outcome’s parameter affects the change back.</small>'
          : ""
      }${
        ms.length
          ? `<small class="inner">Built in ${
            ms.map((m) => esc(name(m))).join(", ")
          }</small>`
          : ""
      }</button>`;
    };
    const opt = (i) =>
      `<option value="${i}" ${i === id ? "selected" : ""}>${
        esc(R[i].type === "dp" ? `${R[i].alias || ""} ${name(i)}` : name(i))
      }</option>`;
    const quick = [
      ...alive.slice().sort((a, b) => load(b) - load(a)).slice(0, 3),
      ...T.assumption.map((a) => a.id).sort((a, b) => load(b) - load(a)).slice(
        0,
        2,
      ),
    ];
    const vary = dp ? T.scenario.filter((z) => arr(z.vary).includes(id)) : [];
    const up = (f) => {
      if (x.maybe.has(f)) return true;
      const u = above(id, f);
      return !!u && effect(u.d, u.f) === "material";
    };
    const check = (z) =>
      [
        ...arr(z.expect_affected).map((f) =>
          `<li>${ref(f)}<p>Expected to move. ${
            x.hits.has(f)
              ? "The influences agree."
              : up(f)
              ? '<span class="tag warn">The influences say so only one level up.</span>'
              : '<span class="tag warn">No influence from this parameter says so.</span>'
          }</p></li>`
        ),
        ...arr(z.expect_unaffected).map((f) =>
          `<li>${ref(f)}<p>Expected to stay. ${
            x.hits.has(f)
              ? '<span class="tag bad">An influence says it moves.</span>'
              : up(f)
              ? '<span class="tag warn">One level up, an influence says it can move.</span>'
              : "The influences agree."
          }</p></li>`
        ),
      ].join("");
    $("#view").innerHTML = `<div class="lead"><h2>${
      dp
        ? `If ${esc(R[id].alias || "")} ${esc(name(id))} changes, ${
          plural(x.frs.length, "outcome")
        } can move`
        : `If this premise is false, ${plural(x.frs.length, "outcome")} ${
          x.frs.length === 1 ? "is" : "are"
        } in doubt`
    }</h2><p>${
      dp
        ? "Follow a change from the parameter to the outcomes, then to the needs they serve and the scenarios to run again."
        : "Follow a false premise to the outcomes that rest on it, then to the needs they serve and the scenarios to run again."
    }</p></div>
  <div class="pickr"><label for="start">Start from</label><select id="start"><optgroup label="Change a design parameter">${
      byRank("dp", LIVE).map(opt).join("")
    }</optgroup>${
      T.assumption.length
        ? `<optgroup label="Drop a premise">${
          T.assumption.map((a) => opt(a.id)).join("")
        }</optgroup>`
        : ""
    }</select><span class="muted">Widest reach:</span>${
      quick.map((i) =>
        `<button class="ref" data-whatif="${i}">${
          R[i].alias ? `<b class="t-dp">${esc(R[i].alias)}</b> ` : ""
        }${esc(name(i))}</button>`
      ).join("")
    }</div>
  <div class="chain rip"><div class="hd">${
      dp ? "You change" : "You drop"
    }</div><div class="hd t-fr">These outcomes ${
      dp ? "can move" : "are in doubt"
    }<small>and the written reason</small></div><div class="hd">So look again at<small>needs and scenarios</small></div>
  <div class="colA"><button class="card start k-dp" data-go="${id}">${
      dp
        ? `<b>${esc(R[id].alias || "")}</b> ${esc(name(id))}<small>${
          esc(r.responsibility)
        }</small>${
          modulesUnder(id).length
            ? `<small class="inner">You edit ${
              modulesUnder(id).map((m) => esc(name(m))).join(", ")
            }</small>`
            : ""
        }`
        : `${esc(r.statement)}<small>${stat(r.status)}</small>`
    }</button></div>
  <div class="colB">${
      x.frs.map(card).join("") ||
      '<p class="muted">Nothing in the design is written to rest on this.</p>'
    }</div>
  <div class="colC">${
      x.needs.length
        ? `<h3>Needs at stake</h3>${
          x.needs.map((n) =>
            `<button class="card" data-go="${n}">${
              esc(R[n].statement)
            }<small class="who">${
              esc(R[n].stakeholder ? name(R[n].stakeholder) : "")
            }</small></button>`
          ).join("")
        }`
        : ""
    }
  ${
      x.scenarios.length
        ? `<h3>Scenarios to run again</h3>${
          x.scenarios.map((n) =>
            `<button class="card" data-go="${n}">${esc(name(n))}<small>${
              esc(R[n].kind)
            }${
              R[n].under ? ", " + esc(name(R[n].under).toLowerCase()) : ""
            }</small></button>`
          ).join("")
        }`
        : ""
    }
  ${
      x.gaps.length
        ? `<h3>No scenario would notice</h3>${otherChecks(x.gaps)}${
          x.gaps.map((c) =>
            `<button class="card gap" data-go="${c}"><b class="t-fr">${
              esc(R[R[c].fr].alias || "")
            }</b> ${esc(critText(R[c]))}</button>`
          ).join("")
        }`
        : ""
    }</div><svg aria-hidden="true"></svg></div>
  ${
      x.maybe.size
        ? `<h2 class="sec">May also move</h2><p class="sub">The design writes these effects one level up, for ${
          dpLine(id).slice(1).map((a) => ref(a)).join(" and ")
        }. It does not say whether this part causes them.</p><ul class="gaps">${
          [...x.maybe].map(([f, m]) =>
            `<li>${ref(f)}<br><span class="muted">${
              esc(m.text || "")
            }</span></li>`
          ).join("")
        }</ul>`
        : ""
    }
  ${
      x.open.length
        ? `<details class="more2"><summary>The spec does not say whether ${
          plural(x.open.length, "other outcome")
        } can move</summary>${refs(x.open)}</details>`
        : ""
    }
  ${
      vary.map((z) =>
        `<h2 class="sec chk">Does this match the change scenario?</h2><p class="sub">${
          ref(z.id)
        }: ${esc(z.description || "")}</p><ul class="gaps">${check(z)}</ul>`
      ).join("")
    }`;
    drawRipple();
  },
});
RESIZE.whatif = () => drawRipple();
ACTIONS.whatif = (id) => go("whatif", id);
CHANGES.start = ACTIONS.whatif;
function drawRipple(hover) {
  const c = $(".rip");
  if (!c) return;
  const o = c.getBoundingClientRect(),
    id = S.start,
    x = ripple(id),
    links = x.frs.map((f) => [id, f]);
  for (const f of x.frs) {
    for (const n of needsOf(f).list) links.push([f, n]);
    for (const c of frLine(f).flatMap(criteriaOf)) {
      verifiedBy(c).forEach((z) => links.push([f, z.id]));
    }
    for (const c of criteriaOf(f)) if (!VERIFIED.has(c)) links.push([f, c]);
  }
  const at = hover || (S.sel !== id ? S.sel : null);
  const on = new Set();
  if (at && links.some((l) => l.includes(at))) {
    on.add(at);
    links.forEach(([a, b]) => {
      if (a === at || b === at) {
        on.add(a);
        on.add(b);
      }
    });
    on.add(id);
  }
  const el = (i) => $(`[data-go="${i}"]`, c);
  const seenL = new Set();
  $("svg", c).innerHTML = links.map(([a, b]) => {
    const k = a + b;
    if (seenL.has(k)) return "";
    seenL.add(k);
    const A = el(a), B = el(b);
    if (!A || !B) return "";
    const p = A.getBoundingClientRect(),
      q = B.getBoundingClientRect(),
      x1 = p.right - o.left,
      y1 = (a === id ? Math.min(p.height / 2, 60) : p.height / 2) + p.top -
        o.top,
      x2 = q.left - o.left,
      y2 = q.top + q.height / 2 - o.top,
      m = (x1 + x2) / 2;
    const l = on.size && on.has(a) && on.has(b) &&
      (a === id ? x.frs.includes(b) && on.has(b) : a === at || b === at);
    return `<path class="${
      l ? "on" : on.size ? "dim" : ""
    }" d="M${x1} ${y1}C${m} ${y1} ${m} ${y2} ${x2} ${y2}"/>`;
  }).join("");
  $$(".card", c).forEach((k) => {
    k.classList.toggle("dim", !!on.size && !on.has(k.dataset.go));
    k.classList.toggle("sel", !hover && k.dataset.go === S.sel && S.sel !== id);
  });
}

const heads = (cls = "") =>
  ROOT.map((d, i) =>
    `<th class="v ${i ? "" : "gap"}"><button data-go="${d}"><b class="t-dp">${
      esc(R[d].alias || "")
    }</b> ${esc(name(d))}</button></th>`
  ).join("");
const strip = (ids, cls, tot) =>
  ROOT.map((d, i) => {
    const n = ids.filter((x) => branch(x) === d).length;
    return `<td class="n ${i ? "" : "gap"} ${n ? cls : ""}">${n || ""}</td>`;
  }).join("");
const row = (r, main, cells) =>
  `<tr class="${
    r.id === S.sel ? "sel" : ""
  }"><td><button class="nm" data-go="${r.id}">${main}</button></td>${cells}</tr>`;
view("scenarios", {
  label: "Scenarios",
  has: () => T.scenario.length || CRIT.length,
  draw() {
    const gap = CRIT.filter((c) => !verifiedBy(c.id).length);
    const ks = ["change", "failure", "operational"];
    $("#view").innerHTML =
      `<div class="lead"><h2>How you would know the design works</h2><p>Scenarios check ${
        CRIT.length - gap.length
      } of ${CRIT.length} acceptance criteria. They describe checks. The design files do not say whether anyone ran them.</p>${
        otherChecks(CRIT.map((c) => c.id))
      }</div>
  <table class="tb"><thead><tr><th>Scenario</th><th>Kind</th>${heads()}</tr></thead><tbody>
  ${
        T.scenario.slice().sort((a, b) =>
          ks.indexOf(a.kind) - ks.indexOf(b.kind)
        )
          .map((s) =>
            row(
              s,
              `<b>${esc(name(s.id))}</b><small>${
                esc(s.description || "")
              }</small>`,
              `<td>${esc(s.kind)}</td>${strip(arr(s.verifies), "f")}`,
            )
          ).join("")
      }
  <tr><td><b>Criteria that no scenario checks</b></td><td></td>${
        strip(gap.map((c) => c.id), "z")
      }</tr></tbody></table>
  ${
        gap.length
          ? `<h2 class="sec">Not checked by any scenario</h2><p class="sub">Each of these is a promise with no described way to test it.</p><ul class="gaps">${
            gap.map((c) =>
              `<li>${ref(c.id)}<br><span class="muted">for</span> ${
                ref(c.fr)
              }</li>`
            ).join("")
          }</ul>`
          : ""
      }`;
  },
});

let hovered = null;
$("#view").addEventListener("mouseover", (e) => {
  if (S.tab !== "whatif") return;
  const at = e.target.closest(".rip .card")?.dataset.go;
  if (at === hovered) return;
  hovered = at;
  drawRipple(at && at !== S.start ? at : null);
});
