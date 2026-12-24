/* The zigzag: needs, requirements, parameters, and process variables, level by level. */
S.zz = new Set(SCOPES.filter((p) => p && (SCOPES.length <= 4 || !homeOf(p))));
function zzRows() {
  const o = [];
  (function walk(p, depth) {
    const s = scope(p), done = new Set();
    let first = true;
    const push = (r) => {
      o.push({ ...r, depth, p, first });
      first = false;
    };
    for (const d of s.dps) {
      const mine = s.frs.filter((f) => controls(d, f) && !done.has(f));
      mine.forEach((f) => done.add(f));
      push({ d, f: mine });
      if (!isLeaf(d) && S.zz.has(d)) walk(d, depth + 1);
    }
    s.frs.filter((f) => !done.has(f)).forEach((f) => push({ d: null, f: [f] }));
  })(null, 0);
  return o;
}
/* The walk from a need down to one part: need, FR, DP, FR, DP, and so on */
function walkOf(sel) {
  const r = R[sel];
  let d = null, f = null;
  if (r?.type === "dp" && live(sel)) {
    d = sel;
    f = r.controls[0];
  } else if (r?.type === "fr") {
    f = sel;
    d = dpsFor(f)[0] || null;
  } else if (r?.type === "module" || r?.type === "pv") {
    d = arr(r.realizes).find(live) || null;
    f = d && R[d].controls[0];
  }
  if (!f) {
    d = byRank("dp", LIVE).reduce(
      (a, b) => a && dpLine(a).length >= dpLine(b).length ? a : b,
      null,
    );
    if (!d) return null;
    f = R[d].controls[0];
  }
  const fs = frLine(f).reverse(),
    steps = fs.map((x, i) => [x, i < fs.length - 1 ? R[fs[i + 1]].parent : d]);
  return { given: !!r && (r.type === "fr" || r.type === "dp"), steps, d, f };
}
view("zigzag", {
  label: "Zigzag",
  mark: drawZig,
  reveal(sel) {
    const type = R[sel]?.type;
    if (type !== "fr" && type !== "dp") return;
    let h = type === "dp" ? homeOf(sel) : parentDp(sel);
    for (; h; h = homeOf(h)) S.zz.add(h);
  },
  draw() {
    const rows = zzRows(), w = walkOf(S.sel);
    const PVS = T.pv.length || T.module.length;
    const real = (d) => [
      ...pvsOf(d).map((p) => p.id),
      ...(T.pv.length ? [] : modulesOf(d).map((m) => m.id)),
    ];
    const par = SCOPES.filter(Boolean);
    $("#view").innerHTML =
      `<div class="lead"><h2>From what to how, level by level</h2><p>Each requirement gets a design parameter. That choice then raises smaller requirements, and the walk goes back to the left. This back and forth is the zigzag.</p>${
        about("zigzag")
      }</div>
  <div id="story"></div>
  ${
        par.length
          ? `<div class="scopes"><button data-zall="1" aria-pressed="${
            par.every((p) => S.zz.has(p))
          }">Open all levels</button><button data-zall="" aria-pressed="${!S.zz
            .size}">Top level only</button></div>`
          : ""
      }
  <div class="zz ${
        PVS ? "" : "nopv"
      }"><div class="zh"><b>Needs</b><small>customer domain</small></div><div class="zh t-fr"><b>Functional requirements</b><small>functional domain: what</small></div><div class="zh t-dp"><b>Design parameters</b><small>physical domain: how</small></div>${
        PVS
          ? `<div class="zh"><b>${
            T.pv.length ? "Process variables" : "Modules"
          }</b><small>process domain</small></div>`
          : ""
      }
  ${
        rows.map((r) => {
          const ns = uniq(r.f.flatMap((f) => arr(R[f].direct_needs)));
          return `<div class="zn ${r.first && r.depth ? "zf" : ""}">${
            ns.map((n) =>
              `<button class="zc" data-go="${n}" title="${
                esc(R[n].statement)
              }">${esc(name(n))}</button>`
            ).join("")
          }</div>
   <div class="zfr ${r.first && r.depth ? "zf" : ""}" style="padding-left:${
            r.depth * 20
          }px">${
            r.f.map((f) =>
              `<button class="card k-fr" data-go="${f}"><b>${
                esc(R[f].alias || "")
              }</b> ${esc(R[f].statement)}</button>`
            ).join("")
          }</div>
   <div class="zdp ${r.first && r.depth ? "zf" : ""}" style="padding-left:${
            r.depth * 20
          }px">${
            r.d
              ? `<div class="zd"><button class="card k-dp" data-go="${r.d}"><b>${
                esc(R[r.d].alias || "")
              }</b> ${esc(name(r.d))}</button>${
                isLeaf(r.d)
                  ? ""
                  : `<button class="zt" data-zt="${r.d}" aria-expanded="${
                    S.zz.has(r.d)
                  }">${S.zz.has(r.d) ? "−" : "+"} ${
                    plural(kids(r.d).length, "requirement")
                  } inside</button>`
              }</div>`
              : '<p class="tag warn">No design parameter yet</p>'
          }</div>
   ${
            PVS
              ? `<div class="zp ${r.first && r.depth ? "zf" : ""}">${
                r.d
                  ? real(r.d).map((p) =>
                    `<button class="zc" data-go="${p}" title="${
                      esc(R[p].address || R[p].note || "")
                    }">${esc(name(p))}</button>`
                  ).join("")
                  : ""
              }</div>`
              : ""
          }`;
        }).join("")
      }<svg aria-hidden="true"></svg></div>`;
    drawZig();
  },
});
RESIZE.zigzag = drawZig;
ACTIONS.zall = (all) => {
  S.zz.clear();
  if (all) SCOPES.forEach((p) => p && S.zz.add(p));
  render();
};
ACTIONS.zt = (dp) => {
  if (!S.zz.delete(dp)) S.zz.add(dp);
  redrawInPlace();
  $(`[data-zt="${dp}"]`)?.focus({ preventScroll: true });
};
function drawZig() {
  const c = $(".zz");
  if (!c) return;
  const w = walkOf(S.sel), st = $("#story");
  if (st && w) {
    const ns = needsOf(w.f).list,
      end = w.d && [...pvsOf(w.d), ...(T.pv.length ? [] : modulesOf(w.d))][0];
    const s = (k, t, b) => `<li class="${k}"><small>${t}</small>${b}</li>`;
    st.innerHTML = `<p class="stl">${
      w.given
        ? "The walk to your selection"
        : "An example walk. Select any part to see its own."
    }</p><ol>${
      ns.length
        ? s(
          "n",
          "People need",
          ref(ns[0]) + (ns.length > 1
            ? ` <span class="muted">and ${ns.length - 1} more</span>`
            : ""),
        )
        : ""
    }${
      w.steps.map(([f, d], i) =>
        s("f", i ? "which must" : "so the design must", ref(f)) +
        (d ? s("d", "it does this with", ref(d)) : "")
      ).join("")
    }${end ? s("p", "made real in", ref(end.id)) : ""}</ol>`;
  }
  const o = c.getBoundingClientRect(),
    el = (id) => $(`.card[data-go="${id}"]`, c),
    zig = [],
    zag = [];
  const path = w && w.given ? w.steps : [];
  const onF = new Set(path.map((x) => x[0])),
    onD = new Set(path.map((x) => x[1]));
  const box = (e) => {
    const b = e.getBoundingClientRect();
    return {
      l: b.left - o.left,
      r: b.right - o.left,
      t: b.top - o.top,
      b: b.bottom - o.top,
      m: b.top - o.top + b.height / 2,
    };
  };
  for (const r of zzRows()) {
    if (!r.d) continue;
    const B = box(el(r.d));
    r.f.forEach((f) => {
      const A = box(el(f)), y = Math.min(Math.max(B.m, A.t + 8), A.b - 8);
      zig.push([onF.has(f) && onD.has(r.d), `M${A.r} ${y}L${B.l - 6} ${B.m}`]);
    });
    if (!isLeaf(r.d) && S.zz.has(r.d)) {
      const ch = scope(r.d).frs.filter((f) => el(f));
      if (ch.length) {
        const A = box(el(ch[0])),
          hit = ch.find((f) => onF.has(f) && onD.has(r.d)),
          H = hit && box(el(hit)),
          x = B.l + 16,
          tx = A.r - 26;
        zag.push([
          !!hit && hit === ch[0],
          `M${x} ${B.b}C${x} ${B.b + 16} ${tx} ${A.t - 22} ${tx} ${A.t - 6}`,
        ]);
        const L = box(el(ch.at(-1))), bx = A.l - 11;
        zag.push([false, `M${A.l} ${A.m}H${bx}V${L.m}H${L.l}`, 1]);
        ch.slice(1, -1).forEach((f) => {
          const Q = box(el(f));
          zag.push([false, `M${bx} ${Q.m}H${Q.l}`, 1]);
        });
        if (hit && hit !== ch[0]) {
          zag.push([
            true,
            `M${x} ${B.b}C${x} ${B.b + 16} ${tx} ${A.t - 22} ${tx} ${A.t - 6}`,
          ], [true, `M${A.l} ${A.m}H${bx}V${H.m}H${H.l}`, 1]);
        }
      }
    }
  }
  const all = [
    ...zig.map((z) => ["zig", ...z]),
    ...zag.map((z) => ["zag", ...z]),
  ].sort((a, b) => a[1] - b[1]);
  $("svg", c).innerHTML = "<defs>" +
    [["z0", "--line2"], ["z1", "--ink"]].map(([i, v]) =>
      `<marker id="${i}" viewBox="0 0 8 8" refX="5" refY="4" markerWidth="8" markerHeight="8" markerUnits="userSpaceOnUse" orient="auto"><path d="M0 0L8 4L0 8z" style="fill:var(${v});stroke:none"/></marker>`
    ).join("") + "</defs>" +
    all.map(([k, on, d, plain]) =>
      `<path class="${k} ${on ? "on" : ""}" ${
        plain ? "" : `marker-end="url(#${on ? "z1" : "z0"})"`
      } d="${d}"/>`
    ).join("");
  $$(".card,.zc", c).forEach((b) => {
    b.classList.toggle("sel", b.dataset.go === S.sel);
    b.classList.toggle("onp", onF.has(b.dataset.go) || onD.has(b.dataset.go));
  });
}
