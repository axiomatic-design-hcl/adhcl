/* Product: needs, what each need gets, and the decisions. */
S.who = null;
const whoChips = () => {
  const l = T.stakeholder.filter((s) =>
    T.need.some((n) => n.stakeholder === s.id)
  );
  return l.length > 1
    ? chips("Whose needs", [
      ['data-who=""', !S.who, "Everyone"],
      ...l.map((s) => [`data-who="${s.id}"`, S.who === s.id, esc(name(s.id))]),
    ])
    : "";
};

view("needs", {
  label: "Need map",
  mark: drawChain,
  draw() {
    const frs = top().frs.filter((f) =>
      !S.who || arr(R[f].direct_needs).some((n) => R[n].stakeholder === S.who)
    );
    const pos = (n) => {
      const x = frs.map((f, i) =>
        arr(R[f].direct_needs).includes(n.id) ? i : -1
      )
        .filter(
          (i) => i >= 0,
        );
      return x.length ? x.reduce((a, b) => a + b) / x.length : 99;
    };
    const ns = T.need.filter((n) => !S.who || n.stakeholder === S.who).sort((
      a,
      b,
    ) => pos(a) - pos(b));
    const g = D.design;
    $("#view").innerHTML = `<div class="lead"><h2>What ${
      esc(name(g.id))
    } is for, and what answers each need</h2><p>Follow a line from a need to the requirements that answer it and the design parameters behind them.</p></div>${whoChips()}
  <div class="chain"><div class="hd">People need<small>and why</small></div><div class="hd t-fr">So the design must<small>functional requirements</small></div><div class="hd t-dp">Which it controls with<small>design parameters</small></div>
  <div class="colN">${
      ns.map((n) =>
        `<button class="card" data-go="${n.id}"><small class="who">${
          esc(n.stakeholder ? name(n.stakeholder) : "")
        }</small>${esc(n.statement)}<small>${esc(n.why || "")}</small></button>`
      ).join("")
    }</div>
  <div class="frdp">${
      frs.map((f) => {
        const d = dpsFor(f)[0], k = d ? kids(d).length : 0;
        return `<button class="card k-fr" data-go="${f}"><b>${
          esc(R[f].alias || "")
        }</b> ${esc(R[f].statement)}</button>${
          d
            ? `<button class="card k-dp" data-go="${d}"><b>${
              esc(R[d].alias || "")
            }</b> ${esc(name(d))}<small>${esc(R[d].responsibility)}</small>${
              k
                ? `<small class="inner">Opens into ${
                  plural(k, "smaller outcome")
                }</small>`
                : ""
            }</button>`
            : "<span></span>"
        }`;
      }).join("")
    }</div><svg aria-hidden="true"></svg></div>`;
    drawChain();
  },
});
RESIZE.needs = drawChain;
function drawChain() {
  const c = $(".chain");
  if (!c) return;
  const o = c.getBoundingClientRect(),
    svg = $("svg", c),
    el = (id) => $(`[data-go="${id}"]`, c);
  const sel = S.sel && R[S.sel];
  const lit = new Set();
  if (sel) {
    const add = (n) => {
      lit.add(n);
    };
    if (sel.type === "need") lit.add(sel.id);
    else if (sel.type === "stakeholder") {
      T.need.filter((n) => n.stakeholder === sel.id).forEach((n) => add(n.id));
    } else if (sel.type === "fr" || sel.type === "dp") {
      const f = sel.type === "fr"
        ? frLine(sel.id).at(-1)
        : frLine(sel.controls[0]).at(-1);
      lit.add(f);
    } else if (sel.type === "constraint") {
      top().frs.filter((f) => arr(R[f].bounded_by).includes(sel.id))
        .forEach(add);
    }
  }
  let s = "";
  const on = new Set(lit);
  const links = [];
  for (const f of top().frs) {
    for (const n of arr(R[f].direct_needs)) links.push([n, f]);
    for (const d of dpsFor(f)) links.push([f, d]);
  }
  if (lit.size) {
    const byNeed = [...lit].some((x) => R[x].type === "need");
    for (const [a, b] of links) {
      if (R[a].type === "need" && (byNeed ? lit.has(a) : lit.has(b))) {
        on.add(a);
        on.add(b);
      }
    }
    for (const [a, b] of links) if (R[a].type === "fr" && on.has(a)) on.add(b);
  }
  links.sort((x, y) => on.has(x[0]) && on.has(x[1]) ? 1 : -1);
  for (const [a, b] of links) {
    const A = el(a), B = el(b);
    if (!A || !B) continue;
    const x = A.getBoundingClientRect(), y = B.getBoundingClientRect();
    const x1 = x.right - o.left,
      y1 = x.top + x.height / 2 - o.top,
      x2 = y.left - o.left,
      y2 = y.top + y.height / 2 - o.top,
      m = (x1 + x2) / 2;
    const lit2 = on.has(a) && on.has(b);
    s += `<path class="${lit2 ? "on" : ""} ${
      lit.size && !lit2 ? "dim" : ""
    }" d="M${x1} ${y1}C${m} ${y1} ${m} ${y2} ${x2} ${y2}"/>`;
  }
  svg.innerHTML = s;
  $$(".card", c).forEach((k) => {
    k.classList.toggle("dim", !!lit.size && !on.has(k.dataset.go));
    k.classList.toggle("sel", k.dataset.go === S.sel);
  });
}

/* ---------- what each need gets ---------- */
view("gets", {
  label: "What each need gets",
  mark: markSel,
  draw() {
    const ns = T.need.filter((n) => !S.who || n.stakeholder === S.who);
    const crit = (c) => {
      const v = verifiedBy(c.id);
      return `<li class="${
        v.length ? "ok" : "no"
      }"><button class="ref" data-go="${c.id}">${
        esc(critText(c))
      }</button> <span class="muted">${
        v.length
          ? `checked by ${
            v.map((s) => esc(name(s.id).toLowerCase())).join(", ")
          }`
          : "no check described"
      }</span></li>`;
    };
    const item = (f) => {
      const k = uniq(dpsFor(f).flatMap(kids)),
        all = critIn(f),
        c = R[f].criteria.filter(applies);
      return `<details class="req"><summary><span>${
        esc(R[f].statement)
      }</span><em class="${checked(all) < all.length ? "short" : ""}">${
        all.length ? `${checked(all)} of ${all.length} checked` : "no criteria"
      }</em></summary><div>${
        dpsFor(f).map((d) =>
          `<p class="by"><b>How:</b> ${ref(d)}. ${
            prose(R[d].responsibility)
          }</p>`
        ).join("") ||
        '<p class="by muted">No design choice is written for this yet.</p>'
      }${
        c.length
          ? `<p class="by"><b>Done when:</b></p><ul class="dod">${
            c.map(crit).join("")
          }</ul>`
          : ""
      }${
        k.length
          ? `<p class="by"><b>Breaks down into:</b></p>${k.map(item).join("")}`
          : ""
      }<p class="by">${ref(f, "More about this requirement")}</p>${
        otherChecks(CRIT.map((c) => c.id))
      }</div></details>`;
    };
    $("#view").innerHTML =
      `<div class="lead"><h2>What each need gets</h2><p>Each need, the requirements that answer it, and how you can tell when it is met. Open a requirement to see its acceptance criteria.</p></div>${whoChips()}
  ${
        ns.map((n) => {
          const fs = frsServing(n.id), cs = uniq(fs.flatMap(critIn));
          const under = (
            f,
          ) => [...dpsFor(f), ...dpsFor(f).flatMap(kids).flatMap(under)];
          const ds = uniq(fs.flatMap(under)),
            pr = uniq(ds.flatMap((d) => arr(R[d].holds_if))).filter((a) =>
              unproven(R[a])
            ),
            de = uniq(ds.flatMap(decisionsFor)).filter((d) => d.provisional);
          return `<article class="need"><div class="nh"><p class="who2">${
            n.stakeholder ? esc(name(n.stakeholder)) : ""
          }</p><button class="nt" data-go="${n.id}">${
            esc(n.statement)
          }</button>${n.why ? `<p>${esc(n.why)}</p>` : ""}
    <ul class="risk"><li>${
            cs.length
              ? `${checked(cs)} of ${
                plural(cs.length, "acceptance criterion", "acceptance criteria")
              } have a check`
              : "No acceptance criteria"
          }</li>${
            pr.length
              ? `<li><details><summary>Rests on ${
                plural(pr.length, "unproven premise")
              }</summary>${refs(pr)}</details></li>`
              : ""
          }${
            de.length
              ? `<li><details><summary>${
                plural(de.length, "choice")
              } still provisional</summary>${
                refs(de.map((d) => d.id))
              }</details></li>`
              : ""
          }</ul></div>
    <div class="nb">${
            fs.map(item).join("") ||
            '<p class="tag bad">No requirement answers this need yet</p>'
          }</div></article>`;
        }).join("")
      }`;
    markSel();
  },
});

view("decisions", {
  label: "Decisions",
  has: () => T.decision.length || T.coupling.length,
  draw() {
    const n = T.decision.length;
    $("#view").innerHTML =
      `<div class="lead"><h2>What was chosen, what was rejected, and why</h2><p>${
        n
          ? `${provisional()} provisional.${
            noEvidence() ? " No candidate has measured evidence yet." : ""
          }`
          : "This design records no decisions. Each parameter stands without its alternatives."
      }</p></div>
  ${
        T.decision.map((d) => {
          const c = chosen(d);
          return `<section class="dec"><div class="q">${
            arr(d.addresses).map((f) =>
              `<button class="card k-fr" data-go="${f}"><b>${
                esc(R[f].alias || "")
              }</b> ${esc(R[f].statement)}</button>`
            ).join("")
          }<button class="ref" data-go="${d.id}">${
            esc(name(d.id))
          }</button></div>
  <div class="opts">${
            d.candidates.slice().sort((a, b) => (b === c) - (a === c)).map(
              (k) => {
                const y = k === c,
                  why = y
                    ? d.why
                    : arr(k.dps).map((z) => R[z].why).filter(Boolean).join(" ");
                return `<div class="opt ${y ? "yes" : ""}"><div class="st">${
                  y ? "Selected" : c ? "Rejected" : "Open"
                }</div>${
                  arr(k.dps).map((z) =>
                    `<p>${ref(z)}</p><p class="what">${
                      prose(R[z].responsibility)
                    }</p>`
                  ).join("")
                }<p class="because"><b>${
                  y ? "Because" : "Not chosen because"
                }</b> ${
                  why
                    ? prose(why)
                    : '<span class="muted">no reason is written.</span>'
                }</p>${
                  !measured(k)
                    ? '<p class="muted">No measured evidence</p>'
                    : `<p class="muted">Measured evidence: ${
                      arr(k.information.evidence).map(esc).join(", ")
                    }</p>`
                }${
                  k.feasibility
                    ? `<p class="muted">Feasibility: ${
                      esc(human(k.feasibility).toLowerCase())
                    }</p>`
                    : ""
                }</div>`;
              },
            ).join("")
          }</div></section>`;
        }).join("")
      }
  ${
        T.coupling.length
          ? `<h2 class="sec">Couplings that remain</h2><p class="sub">Effects that run both ways, and what the design decides about them.</p><ul class="gaps">${
            T.coupling.map((c) =>
              `<li>${ref(c.id)}<br>${
                prose(c.decision || "No decision is written.")
              }</li>`
            ).join("")
          }</ul>`
          : ""
      }`;
  },
});

ACTIONS.who = (who) => {
  S.who = who || null;
  render();
};
