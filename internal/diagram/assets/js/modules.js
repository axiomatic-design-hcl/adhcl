/* The module structure. A layer is the longest chain of dependencies beneath a module. */
view("modules", {
  label: "Modules",
  has: () => T.module.length,
  draw() {
    const leaf = T.module.filter((m) => !arr(m.contains).length),
      box = T.module.filter((m) => arr(m.contains).length);
    const inside = (m) =>
      m.within || box.find((b) => arr(b.contains).includes(m.id))?.id || null;
    const lay = {},
      lv = (id, st = []) => {
        if (lay[id] != null) return lay[id];
        if (st.includes(id)) return 0;
        const ds = arr(R[id].dependencies);
        return lay[id] = ds.length
          ? 1 + Math.max(...ds.map((x) => lv(x, [...st, id])))
          : 0;
      };
    leaf.forEach((m) => lv(m.id));
    const lanes = [...new Set(leaf.map(inside))],
      top = Math.max(0, ...Object.values(lay)),
      H = 40,
      GY = 64;
    const rows = (l) => {
      const g = {};
      leaf.filter((m) => inside(m) === l).forEach((m) =>
        (g[lay[m.id]] ??= []).push(m)
      );
      return g;
    };
    const wide = lanes.map((l) =>
      Math.max(...Object.values(rows(l)).map((r) => r.length))
    );
    const sum = wide.reduce((a, b) => a + b, 0);
    const W = Math.max(760, $("#view").clientWidth - 52), pad = 24, gap = 30;
    const cw = (W - gap * (lanes.length - 1) - pad * 2 * lanes.length) / sum;
    const pos = {};
    let x0 = 0, html = "";
    const y = (l) => 54 + (top - l) * GY;
    lanes.forEach((l, i) => {
      const g = rows(l),
        lw = wide[i] * cw + pad * 2,
        ls = Object.keys(g).map(Number);
      const t = y(Math.max(...ls)) - 46, b = y(Math.min(...ls)) + H + 18;
      if (l) {
        html +=
          `<div class="box" style="left:${x0}px;top:${t}px;width:${lw}px;height:${
            b - t
          }px"><button class="ref" data-go="${l}">${
            esc(name(l))
          }</button></div>`;
      }
      for (const [q, ms] of Object.entries(g)) {
        const mw = Math.min(cw - 14, 170);
        ms.sort((a, b) => bary(a) - bary(b));
        ms.forEach((m, k) => {
          const cx = x0 + pad + (wide[i] * cw) * ((k + .5) / ms.length);
          pos[m.id] = { x: cx - mw / 2, y: y(+q), w: mw };
        });
      }
      x0 += lw + gap;
    });
    function bary(m) {
      const xs = arr(m.dependencies).map((d) => pos[d]?.x).filter((x) =>
        x != null
      );
      return xs.length ? xs.reduce((a, b) => a + b) / xs.length : 0;
    }
    const edges = [];
    for (const m of leaf) {
      for (const d of arr(m.dependencies)) if (pos[d]) edges.push([m.id, d]);
    }
    const reach = (a, b, skip, seen = [a]) =>
      arr(R[a].dependencies).some((x) =>
        !(skip && x === b) && !seen.includes(x) &&
        (x === b || reach(x, b, false, [...seen, x]))
      );
    const sel = R[S.sel],
      flow = sel?.type === "flow" ? sel : null,
      m0 = sel?.type === "module" && pos[sel.id]
        ? sel.id
        : sel?.type === "dp"
        ? modulesOf(sel.id)[0]?.id
        : null;
    const step = {};
    flow?.steps.forEach((s, i) => arr(s).forEach((x) => step[x] = i + 1));
    const curve = (a, b) => {
      const p = pos[a], q = pos[b];
      const up = p.y < q.y;
      const x1 = p.x + p.w / 2, x2 = q.x + q.w / 2;
      if (p.y === q.y) {
        const l = p.x < q.x;
        return `M${l ? p.x + p.w : p.x} ${p.y + H / 2}L${
          l ? q.x - 7 : q.x + q.w + 7
        } ${q.y + H / 2}`;
      }
      const y1 = up ? p.y + H : p.y,
        y2 = up ? q.y - 6 : q.y + H + 6,
        k = (y2 - y1) * .45;
      return `M${x1} ${y1}C${x1} ${y1 + k} ${x2} ${y2 - k} ${x2} ${y2}`;
    };
    let svg = "<defs>" +
      [["a0", "--line2"], ["a1", "--how"], ["a2", "--what"], ["a3", "--ink"]]
        .map(
          ([i, c]) =>
            `<marker id="${i}" viewBox="0 0 8 8" refX="5" refY="4" markerWidth="8" markerHeight="8" markerUnits="userSpaceOnUse" orient="auto"><path d="M0 0L8 4L0 8z" style="fill:var(${c});stroke:none"/></marker>`,
        ).join("") +
      "</defs>";
    if (flow) {
      const o = flow.steps.map(arr);
      for (let i = 1; i < o.length; i++) {
        for (const a of o[i - 1]) {
          for (const b of o[i]) {
            if (pos[a] && pos[b]) {
              svg += `<path class="flow" marker-end="url(#a3)" d="${
                curve(a, b)
              }"/>`;
            }
          }
        }
      }
    } else {for (const [a, b] of edges) {
        const out = a === m0, inn = b === m0;
        if (m0 ? !(out || inn) : reach(a, b, true)) continue;
        svg += `<path class="${
          out ? "on" : inn ? "use" : ""
        }" marker-end="url(#${out ? "a1" : inn ? "a2" : "a0"})" d="${
          curve(a, b)
        }"/>`;
      }}
    html += `<svg aria-hidden="true">${svg}</svg>`;
    for (const m of leaf) {
      const p = pos[m.id];
      const dep = m0 && arr(R[m0].dependencies).includes(m.id),
        use = m0 && arr(m.dependencies).includes(m0);
      const dim = flow
        ? !step[m.id]
        : m0
        ? !(m.id === m0 || dep || use)
        : false;
      html += `<button class="mod ${
        m.id === S.sel || m.id === m0 ? "sel" : ""
      } ${dep ? "dep" : ""} ${use ? "use" : ""} ${
        dim ? "dim" : ""
      }" data-go="${m.id}" style="left:${p.x}px;top:${p.y}px;width:${p.w}px;height:${H}px">${
        step[m.id] ? `<em>${step[m.id]}</em>` : ""
      }${esc(name(m.id))}</button>`;
    }
    $("#view").innerHTML = `<div class="lead"><h2>${
      flow
        ? `${esc(name(flow.id))}, step by step`
        : m0
        ? `What ${esc(low(m0))} leans on, and what leans on it`
        : "How the design is built"
    }</h2><p>${
      flow
        ? `${esc(flow.input || "")} → ${esc(flow.output || "")}.`
        : m0
        ? '<span class="t-dp">Indigo: it depends on these.</span> <span class="t-fr">Green: these depend on it.</span>'
        : "An arrow points to what a module depends on. A dependency that a longer path already implies is hidden until you select a module."
    }</p>${about("modules")}</div>
  ${
      T.flow.length
        ? `<div class="scopes" role="group" aria-label="Follow a flow"><button data-go-clear aria-pressed="${!flow}">Dependencies</button>${
          T.flow.map((f) =>
            `<button data-go="${f.id}" aria-pressed="${flow?.id === f.id}">${
              esc(name(f.id))
            }</button>`
          ).join("")
        }</div>`
        : ""
    }<div class="mods" style="width:${W}px;height:${
      y(0) + H + 30
    }px">${html}</div>`;
  },
});
