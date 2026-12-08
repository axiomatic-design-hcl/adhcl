(() => {
  "use strict";

  const DATA = JSON.parse(document.getElementById("model-data").textContent);

  // Every list the payload may leave out is read as empty, so a small model never crashes the views.
  for (const k of ["files", "sources", "workloads", "assumptions", "contexts", "stakeholders", "needs", "constraints", "frs", "dps", "active_fr_ids", "active_dp_ids", "leaf_fr_ids", "leaf_dp_ids", "decisions", "couplings", "states", "modules", "flows", "scenarios", "pvs", "influences", "inactive_influences"]) {
    if (!Array.isArray(DATA[k])) DATA[k] = [];
  }
  DATA.nav = DATA.nav || {};
  for (const k of ["contexts", "branches"]) if (!Array.isArray(DATA.nav[k])) DATA.nav[k] = [];
  DATA.guide = DATA.guide || {};
  for (const k of ["codes", "junctions", "classifications"]) if (!DATA.guide[k]) DATA.guide[k] = {};
  DATA.snapshots = DATA.snapshots || {};
  for (const sn of Object.values(DATA.snapshots)) {
    for (const k of ["matrix_order", "findings", "support_gap_inf", "verified_criteria"]) if (!Array.isArray(sn[k])) sn[k] = [];
    for (const k of ["matrices", "impacts", "finding_counts"]) if (!sn[k]) sn[k] = {};
    for (const m of [...Object.values(sn.matrices), sn.master]) {
      if (m) for (const k of ["cycles", "ordered_frs", "ordered_dps", "grid", "conflicts"]) if (!Array.isArray(m[k])) m[k] = [];
    }
    for (const im of Object.values(sn.impacts)) {
      for (const k of ["affected_frs", "possible_frs", "needs", "scenarios", "modules", "pvs"]) if (!Array.isArray(im[k])) im[k] = [];
    }
  }

  // Theme tokens. Every color of the page is a CSS custom property of workbench.css. SVG presentation
  // attributes do not read custom properties in every browser, so drawings resolve the token value
  // when they are built. A theme change clears these values and redraws.
  const TOKEN_VALUES = new Map();
  function tok(name) {
    let value = TOKEN_VALUES.get(name);
    if (value === undefined) {
      value = getComputedStyle(document.documentElement).getPropertyValue(name).trim();
      TOKEN_VALUES.set(name, value);
    }
    return value;
  }

  // -------------------------------------------------------------------------
  // 1. O(1) Entity & Relationship Indexes
  // -------------------------------------------------------------------------
  const BY_ID = Object.create(null);
  const addList = (arr, kind) => {
    for (const item of arr || []) { item._kind = kind; BY_ID[item.id] = item; }
  };
  DATA.design._kind = "design";
  BY_ID[DATA.design.id] = DATA.design;
  addList(DATA.sources, "source");
  addList(DATA.workloads, "workload");
  addList(DATA.assumptions, "assumption");
  addList(DATA.contexts, "context");
  addList(DATA.stakeholders, "stakeholder");
  addList(DATA.needs, "need");
  addList(DATA.constraints, "constraint");
  addList(DATA.frs, "fr");
  addList(DATA.dps, "dp");
  addList(DATA.decisions, "decision");
  addList(DATA.couplings, "coupling");
  addList(DATA.states, "state");
  addList(DATA.modules, "module");
  addList(DATA.flows, "flow");
  addList(DATA.scenarios, "scenario");
  addList(DATA.pvs, "pv");
  for (const f of DATA.frs) for (const c of f.criteria || []) { c._kind = "criterion"; BY_ID[c.id] = c; }
  for (const dec of DATA.decisions) for (const c of dec.candidates || []) { c._kind = "candidate"; BY_ID[c.id] = c; }

  const INF_BY_CELL = new Map();
  for (const inf of DATA.influences) {
    const k = `${inf.from_dp}|${inf.to_fr}`;
    if (!INF_BY_CELL.has(k)) INF_BY_CELL.set(k, []);
    INF_BY_CELL.get(k).push(inf);
  }
  const FR_TO_DPS = new Map();
  for (const dp of DATA.dps) {
    for (const fid of dp.controls || []) {
      if (!FR_TO_DPS.has(fid)) FR_TO_DPS.set(fid, []);
      FR_TO_DPS.get(fid).push(dp);
    }
  }
  const DP_TO_MODS = new Map();
  for (const mod of DATA.modules) {
    for (const did of mod.realizes || []) {
      if (!DP_TO_MODS.has(did)) DP_TO_MODS.set(did, []);
      DP_TO_MODS.get(did).push(mod);
    }
  }
  const NEED_TO_FRS = new Map();
  for (const f of DATA.frs) {
    for (const nid of [...(f.direct_needs || []), ...(f.inherited_needs || [])]) {
      if (!NEED_TO_FRS.has(nid)) NEED_TO_FRS.set(nid, []);
      if (!NEED_TO_FRS.get(nid).includes(f)) NEED_TO_FRS.get(nid).push(f);
    }
  }
  const DIRECT_NEED_TO_FRS = new Map();
  for (const f of DATA.frs) {
    for (const nid of f.direct_needs || []) {
      if (!DIRECT_NEED_TO_FRS.has(nid)) DIRECT_NEED_TO_FRS.set(nid, []);
      DIRECT_NEED_TO_FRS.get(nid).push(f);
    }
  }
  const CON_TO_ITEMS = new Map();
  for (const item of [...DATA.frs, ...DATA.dps]) {
    for (const cid of item.bounded_by || []) {
      if (!CON_TO_ITEMS.has(cid)) CON_TO_ITEMS.set(cid, []);
      CON_TO_ITEMS.get(cid).push(item);
    }
  }
  const CRIT_TO_SCENARIOS = new Map();
  const FR_TO_SCENARIOS = new Map();
  for (const sc of DATA.scenarios) {
    for (const cid of sc.verifies || []) {
      if (!CRIT_TO_SCENARIOS.has(cid)) CRIT_TO_SCENARIOS.set(cid, []);
      CRIT_TO_SCENARIOS.get(cid).push(sc);
      const c = BY_ID[cid];
      if (c && c.fr) {
        if (!FR_TO_SCENARIOS.has(c.fr)) FR_TO_SCENARIOS.set(c.fr, []);
        if (!FR_TO_SCENARIOS.get(c.fr).includes(sc)) FR_TO_SCENARIOS.get(c.fr).push(sc);
      }
    }
  }
  const FR_TO_DECISION = new Map();
  const DP_TO_DECISION = new Map();
  for (const dec of DATA.decisions) {
    for (const fid of dec.addresses || []) FR_TO_DECISION.set(fid, dec);
    for (const c of dec.candidates || []) for (const did of c.dps || []) DP_TO_DECISION.set(did, { dec, cand: c });
  }
  const FR_CHILDREN_BY_PARENT = new Map();
  for (const f of DATA.frs) {
    const p = f.parent || DATA.design.id;
    if (!FR_CHILDREN_BY_PARENT.has(p)) FR_CHILDREN_BY_PARENT.set(p, []);
    FR_CHILDREN_BY_PARENT.get(p).push(f);
  }
  const ACTIVE_DP = new Set(DATA.active_dp_ids);
  const selectedDpOf = (fid) => (FR_TO_DPS.get(fid) || []).find((d) => ACTIVE_DP.has(d.id));
  // The Level-1 FR above an FR: climb while the parent DP controls an FR that has a parent of its own.
  const capabilityOf = (fid) => {
    let cur = BY_ID[fid];
    while (cur && cur.parent) {
      const pdp = BY_ID[cur.parent];
      const ctrl = pdp && pdp.controls && pdp.controls.length ? BY_ID[pdp.controls[0]] : null;
      if (!ctrl || !ctrl.parent) break;
      cur = ctrl;
    }
    return cur;
  };

  // -------------------------------------------------------------------------
  // 2. Application State
  // -------------------------------------------------------------------------
  const state = {
    view: "overview", // overview | board | tree | matrix | se | decisions | risks
    ctxKey: DATA.snapshots[DATA.nav.default_context] ? DATA.nav.default_context : (Object.keys(DATA.snapshots)[0] || "unconditional"),
    // Domain Board
    boardHiddenCols: new Set(),
    boardSelectedId: null,
    boardLinkedOnly: false,
    boardShowAltDps: false,
    boardQuery: "",
    // Requirements Tree
    treeDomain: "fr", // fr | dp | need | module
    treeBranch: "all", // all | <branch FR ID>
    treeOrient: "H", // H | V
    treeShowParams: true,
    treeShowCriteria: false,
    treeSearch: "",
    treeFocusId: null,
    // Design Matrix
    mxMode: "fr_dp", // fr_dp | ca_fr | dp_mod
    mxScope: DATA.nav.default_scope || "", // a scope ID or "master"
    mxDepth: "direct", // direct | leaves
    mxDisplay: "symbols", // symbols | focus | unknown
    mxRowFilter: "all", // all | coupled | unknown | uncoupled
    mxCompact: false,
    mxImpactDp: null,
    // SE Diagrams (EXACTLY 6 requested diagrams!)
    seTab: "junction", // junction | measures | modstruct | rtm | fdecomp | reqdiag
    seOrient: "H",
    seMeasuresOnlyUncov: false,
    seReqFocus: "", // cycle | branch:<fr> | single ("" = first preset on offer)
    seReqSingleId: DATA.nav.default_single_fr || "",
    rtmFilter: "all", // all | nomod | scgap | cycle | decision
    rtmQuery: "",
    // Decisions
    decFilter: "all",
    decQuery: "",
    // Risks
    riskTier: "design",
    riskCode: "all",
    riskQuery: "",
    // Inspector & Modals
    drawerStack: [],
    cmdOpen: false,
    cmdIndex: 0,
    guideOpen: false,
  };

  const snap = () => DATA.snapshots[state.ctxKey];

  // Formatting utilities
  const esc = (s) => String(s == null ? "" : s).replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;").replace(/"/g, "&quot;");
  const fmtText = (s) => esc(s).replace(/`([^`]+)`/g, '<code class="inl">$1</code>');
  const humanLabel = (label) => (label || "")
    .replace(/_/g, " ")
    .replace(/\b(ir|fr|dp|pv|id|hcl|rfc|adr|rtm|se|ca|ad|api|cli|ui|ux|json|html|css|sql|http|url|io|os|ci|cd|csv|png|svg|xml|yaml)\b/gi, (m) => m.toUpperCase())
    .replace(/^./, (c) => c.toUpperCase());
  const cap = (s) => (s ? s.charAt(0).toUpperCase() + s.slice(1) : "");
  const slug = (s) => String(s || "design").toLowerCase().replace(/[^a-z0-9]+/g, "-").replace(/^-+|-+$/g, "") || "design";
  const fileBase = (p) => String(p || "").split("/").pop();
  const brand = () => ({ title: humanLabel(DATA.design.label || DATA.design.id), sub: DATA.design.id });
  const shortAlias = (item) => (item && item.alias ? trunc(item.alias, 14) : "");
  const entityTitle = (id) => {
    const it = BY_ID[id];
    if (!it) return id;
    if (it._kind === "source") return it.title;
    return humanLabel(it.label || id);
  };
  const trunc = (s, n) => {
    if (!s) return "";
    const clean = String(s).replace(/`/g, "");
    return clean.length > n ? clean.slice(0, n - 1).trimEnd() + "…" : clean;
  };

  const erefBtn = (id, opts = {}) => {
    const it = BY_ID[id];
    if (!it) return `<code class="inl">${esc(id)}</code>`;
    const al = shortAlias(it);
    const label = opts.short ? (al || humanLabel(it.label)) : humanLabel(it.label || it.id);
    const badge = (!opts.short && al) ? `<span class="ea">${esc(al)}</span>` : "";
    return `<button type="button" class="eref" data-inspect="${esc(id)}" title="${esc(id + (it.alias ? " · " + it.alias : ""))}">${badge}<span class="el">${esc(label)}</span></button>`;
  };

  const clsPill = (cls, hasCycle) => {
    if (cls === "uncoupled") return `<span class="pill ok"><span class="dot ok"></span>Uncoupled</span>`;
    if (cls === "decoupled") return `<span class="pill warn"><span class="dot warn"></span>Decoupled</span>`;
    if (cls === "coupled") return `<span class="pill danger"><span class="dot danger"></span>Coupled</span>`;
    if (hasCycle) return `<span class="pill danger"><span class="dot danger"></span>Unresolved · Cycle</span>`;
    return `<span class="pill unk"><span class="dot unk"></span>Unresolved</span>`;
  };
  const juncPill = (j, provisional) => {
    const note = provisional ? " (provisional)" : "";
    if (j === "S") return `<span class="pill ok">S · Summation${note}</span>`;
    if (j === "C") return `<span class="pill warn">C · Control${note}</span>`;
    return `<span class="pill danger">F · Feedback${note}</span>`;
  };

  const infApplicable = (inf) => {
    if (!inf.under) return true;
    const s = snap();
    return (s.context_id && inf.under === s.context_id) || (s.workload_id && inf.under === s.workload_id);
  };
  const getCellRecords = (dpId, frId) => {
    const all = INF_BY_CELL.get(`${dpId}|${frId}`) || [];
    return { applicable: all.filter(infApplicable), unselected: all.filter((r) => !infApplicable(r)) };
  };

  const SAFETY_FIELDS = ["iteration_bound", "convergence", "stopping", "failure_behavior"];
  const missingSafety = (c) => SAFETY_FIELDS.filter((f) => !c[f]);
  const matrixOf = (s, sid) => (sid === "master" ? s.master : s.matrices[sid]) || null;
  const scopeIds = (s) => (s.master ? [...s.matrix_order, "master"] : [...s.matrix_order]);
  // Distinct known cycles over the sibling scopes and the master scope.
  const cycleList = (s) => {
    const seen = new Set();
    const out = [];
    for (const sid of scopeIds(s)) {
      for (const c of matrixOf(s, sid).cycles) {
        const key = [...c].sort().join("|");
        if (!seen.has(key)) { seen.add(key); out.push(c); }
      }
    }
    return out;
  };
  const cycleDpSet = (s) => new Set(cycleList(s).flat());
  const unknownTotal = (s) => s.matrix_order.reduce((a, k) => a + (s.matrices[k].unknown_count || 0), 0);
  // Scope names follow the Overview and Matrix selectors: label · alias, "Root (…)" for the design, "All Leaves (Master N×N)".
  const scopeDisplayName = (sid) => {
    const m = matrixOf(snap(), sid);
    if (sid === "master") return m ? `All Leaves (Master ${m.ordered_frs.length}×${m.ordered_dps.length})` : "All Leaves";
    if (sid === DATA.design.id) {
      const roots = FR_CHILDREN_BY_PARENT.get(DATA.design.id) || [];
      const rootDp = roots.length === 1 ? selectedDpOf(roots[0].id) : null;
      const a = roots.length === 1 ? shortAlias(roots[0]) : "";
      const b = rootDp ? shortAlias(rootDp) : "";
      return a && b ? `Root (${a} / ${b})` : "Root";
    }
    const it = BY_ID[sid];
    if (it) return `${humanLabel(it.label)}${it.alias ? " · " + shortAlias(it) : ""}`;
    return m && m.label ? m.label : sid;
  };

  // -------------------------------------------------------------------------
  // 3. Cross-Domain Connected Set Computation (for 5-Column Domain Board)
  // -------------------------------------------------------------------------
  function computeBoardConnected(selectedId) {
    const hit = new Set();
    if (!selectedId || !BY_ID[selectedId]) return hit;
    const it = BY_ID[selectedId];
    hit.add(selectedId);
    const s = snap();

    const linkFr = (fid) => {
      const f = BY_ID[fid];
      if (!f) return;
      hit.add(fid);
      for (const n of [...(f.direct_needs || []), ...(f.inherited_needs || [])]) hit.add(n);
      for (const c of f.bounded_by || []) hit.add(c);
      for (const dp of FR_TO_DPS.get(fid) || []) {
        if (ACTIVE_DP.has(dp.id) || state.boardShowAltDps) {
          hit.add(dp.id);
          for (const c of dp.bounded_by || []) hit.add(c);
          for (const m of DP_TO_MODS.get(dp.id) || []) hit.add(m.id);
          for (const st of dp.owns_state || []) hit.add(st);
        }
      }
    };

    if (it._kind === "need") {
      for (const f of NEED_TO_FRS.get(selectedId) || []) linkFr(f.id);
    } else if (it._kind === "constraint") {
      for (const x of CON_TO_ITEMS.get(selectedId) || []) {
        hit.add(x.id);
        if (x._kind === "fr") linkFr(x.id);
        if (x._kind === "dp") {
          for (const fid of x.controls || []) linkFr(fid);
          for (const m of DP_TO_MODS.get(x.id) || []) hit.add(m.id);
        }
      }
    } else if (it._kind === "fr") {
      linkFr(selectedId);
      // Include child FRs under its selected DP
      const dp = selectedDpOf(selectedId);
      if (dp) {
        for (const ch of FR_CHILDREN_BY_PARENT.get(dp.id) || []) linkFr(ch.id);
      }
    } else if (it._kind === "dp") {
      for (const fid of it.controls || []) linkFr(fid);
      for (const c of it.bounded_by || []) hit.add(c);
      for (const m of DP_TO_MODS.get(selectedId) || []) hit.add(m.id);
      for (const st of it.owns_state || []) hit.add(st);
      const imp = s.impacts[selectedId];
      if (imp) {
        for (const fid of imp.affected_frs || []) linkFr(fid);
        for (const n of imp.needs || []) hit.add(n);
      }
    } else if (it._kind === "module") {
      for (const st of it.owns_state || []) hit.add(st);
      for (const did of it.realizes || []) {
        hit.add(did);
        const dp = BY_ID[did];
        if (dp) for (const fid of dp.controls || []) linkFr(fid);
      }
    } else if (it._kind === "state") {
      for (const dp of DATA.dps) if ((dp.owns_state || []).includes(selectedId)) {
        hit.add(dp.id);
        for (const fid of dp.controls || []) linkFr(fid);
      }
      for (const mod of DATA.modules) if ((mod.owns_state || []).includes(selectedId)) hit.add(mod.id);
    }
    return hit;
  }

  // -------------------------------------------------------------------------
  // 4. Reusable Interactive SVG Diagram Canvas Engine
  //    (Pan, Wheel Zoom, +/-, Fit, Minimap, Export PNG)
  // -------------------------------------------------------------------------
  const ACTIVE_CANVAS = {
    tx: 0, ty: 0, scale: 1,
    vbW: 1000, vbH: 600,
    vpEl: null, svgEl: null, gEl: null, mmRect: null, zoomLbl: null,
  };

  function applyCanvasTransform() {
    const c = ACTIVE_CANVAS;
    if (!c.gEl || !c.vpEl) return;
    c.gEl.setAttribute("transform", `translate(${c.tx.toFixed(1)},${c.ty.toFixed(1)}) scale(${c.scale.toFixed(4)})`);
    if (c.zoomLbl) c.zoomLbl.textContent = Math.round(c.scale * 100) + "%";
    if (c.mmRect) {
      const rw = c.vpEl.clientWidth || 800;
      const rh = c.vpEl.clientHeight || 500;
      const vx = -c.tx / c.scale;
      const vy = -c.ty / c.scale;
      const vw = rw / c.scale;
      const vh = rh / c.scale;
      c.mmRect.setAttribute("x", vx.toFixed(1));
      c.mmRect.setAttribute("y", vy.toFixed(1));
      c.mmRect.setAttribute("width", Math.max(20, vw).toFixed(1));
      c.mmRect.setAttribute("height", Math.max(20, vh).toFixed(1));
    }
  }

  function fitCanvas(pad = 36, readableMin = false) {
    const c = ACTIVE_CANVAS;
    if (!c.vpEl || !c.gEl) return;
    const rw = c.vpEl.clientWidth || 900;
    const rh = c.vpEl.clientHeight || 540;
    const fitS = Math.min((rw - pad * 2) / Math.max(1, c.vbW), (rh - pad * 2) / Math.max(1, c.vbH), 1.1);
    if (readableMin && fitS < 0.62) {
      // Post-order layout emits root last: center vertically on the Root node (leftmost x) at crisp 85% scale!
      c.scale = 0.85;
      c.tx = 32;
      const allNodes = c.gEl.querySelectorAll("[data-cy]");
      const rootNode = allNodes.length ? allNodes[allNodes.length - 1] : null;
      const rootCy = rootNode ? Number(rootNode.dataset.cy) : c.vbH / 2;
      c.ty = (rh / 2) - rootCy * c.scale;
    } else {
      c.scale = Math.max(0.18, fitS);
      c.tx = (rw - c.vbW * c.scale) / 2;
      c.ty = (rh - c.vbH * c.scale) / 2;
    }
    applyCanvasTransform();
  }

  function centerNodeOnCanvas(nodeId) {
    const c = ACTIVE_CANVAS;
    if (!c.gEl || !c.vpEl) return;
    const el = c.gEl.querySelector(`[data-node-id="${CSS.escape(nodeId)}"]`);
    if (!el) return;
    const x = Number(el.dataset.cx || 0);
    const y = Number(el.dataset.cy || 0);
    const rw = c.vpEl.clientWidth || 900;
    const rh = c.vpEl.clientHeight || 540;
    c.scale = Math.max(c.scale, 0.85);
    c.tx = rw / 2 - x * c.scale;
    c.ty = rh / 2 - y * c.scale;
    applyCanvasTransform();
  }

  function exportCanvasPng(filename) {
    const c = ACTIVE_CANVAS;
    if (!c.gEl) return;
    const pad = 32;
    const w = Math.ceil(c.vbW + pad * 2);
    const h = Math.ceil(c.vbH + pad * 2);
    const clone = document.createElementNS("http://www.w3.org/2000/svg", "svg");
    clone.setAttribute("xmlns", "http://www.w3.org/2000/svg");
    clone.setAttribute("width", String(w));
    clone.setAttribute("height", String(h));
    clone.setAttribute("viewBox", `${-pad} ${-pad} ${w} ${h}`);
    const bg = document.createElementNS("http://www.w3.org/2000/svg", "rect");
    bg.setAttribute("x", String(-pad)); bg.setAttribute("y", String(-pad));
    bg.setAttribute("width", String(w)); bg.setAttribute("height", String(h));
    bg.setAttribute("fill", tok("--surface"));
    clone.appendChild(bg);
    const defs = c.svgEl.querySelector("defs");
    if (defs) clone.appendChild(defs.cloneNode(true));
    const inner = c.gEl.cloneNode(true);
    inner.removeAttribute("transform");
    clone.appendChild(inner);
    const svgStr = new XMLSerializer().serializeToString(clone);
    const blob = new Blob([svgStr], { type: "image/svg+xml;charset=utf-8" });
    const url = URL.createObjectURL(blob);
    const img = new Image();
    img.onload = () => {
      const scale = Math.min(2, 4096 / Math.max(w, h));
      const canvas = document.createElement("canvas");
      canvas.width = Math.round(w * scale);
      canvas.height = Math.round(h * scale);
      const ctx = canvas.getContext("2d");
      ctx.fillStyle = tok("--surface");
      ctx.fillRect(0, 0, canvas.width, canvas.height);
      ctx.scale(scale, scale);
      ctx.drawImage(img, 0, 0);
      URL.revokeObjectURL(url);
      const a = document.createElement("a");
      a.download = filename || "axiomatic-diagram.png";
      a.href = canvas.toDataURL("image/png");
      a.click();
    };
    img.src = url;
  }

  function wireCanvasViewport(vbW, vbH, focusId) {
    const vp = document.getElementById("cv-vp");
    const svg = document.getElementById("cv-svg");
    const g = document.getElementById("cv-g");
    const mm = document.getElementById("cv-minimap");
    const mmRect = document.getElementById("cv-mm-vp");
    const zoomLbl = document.getElementById("cv-zoom-lbl");
    if (!vp || !svg || !g) return;

    Object.assign(ACTIVE_CANVAS, { vbW, vbH, vpEl: vp, svgEl: svg, gEl: g, mmRect, zoomLbl });
    fitCanvas(36, true);
    if (focusId) centerNodeOnCanvas(focusId);

    // Drag to pan
    let dragging = false, sx = 0, sy = 0, stx = 0, sty = 0, moved = false;
    vp.onpointerdown = (e) => {
      if (e.target.closest(".canvas-toolbar") || e.target.closest(".minimap")) return;
      dragging = true; moved = false;
      sx = e.clientX; sy = e.clientY; stx = ACTIVE_CANVAS.tx; sty = ACTIVE_CANVAS.ty;
      vp.classList.add("dragging");
      vp.setPointerCapture?.(e.pointerId);
    };
    vp.onpointermove = (e) => {
      if (!dragging) return;
      const dx = e.clientX - sx, dy = e.clientY - sy;
      if (Math.abs(dx) > 3 || Math.abs(dy) > 3) moved = true;
      ACTIVE_CANVAS.tx = stx + dx;
      ACTIVE_CANVAS.ty = sty + dy;
      applyCanvasTransform();
    };
    vp.onpointerup = (e) => {
      if (!dragging) return;
      dragging = false;
      vp.classList.remove("dragging");
      if (moved) {
        const blockClick = (ev) => { ev.stopPropagation(); ev.preventDefault(); };
        vp.addEventListener("click", blockClick, { capture: true, once: true });
        setTimeout(() => vp.removeEventListener("click", blockClick, { capture: true }), 40);
      }
    };
    // Wheel zoom centered at pointer
    vp.onwheel = (e) => {
      e.preventDefault();
      const rect = vp.getBoundingClientRect();
      const px = e.clientX - rect.left;
      const py = e.clientY - rect.top;
      const factor = e.deltaY < 0 ? 1.12 : 0.89;
      const nextScale = Math.min(2.4, Math.max(0.15, ACTIVE_CANVAS.scale * factor));
      const ratio = nextScale / ACTIVE_CANVAS.scale;
      ACTIVE_CANVAS.tx = px - (px - ACTIVE_CANVAS.tx) * ratio;
      ACTIVE_CANVAS.ty = py - (py - ACTIVE_CANVAS.ty) * ratio;
      ACTIVE_CANVAS.scale = nextScale;
      applyCanvasTransform();
    };
    // Click minimap to jump
    if (mm) {
      mm.onclick = (e) => {
        const r = mm.getBoundingClientRect();
        const rx = (e.clientX - r.left) / r.width;
        const ry = (e.clientY - r.top) / r.height;
        const wx = rx * ACTIVE_CANVAS.vbW;
        const wy = ry * ACTIVE_CANVAS.vbH;
        ACTIVE_CANVAS.tx = (vp.clientWidth / 2) - wx * ACTIVE_CANVAS.scale;
        ACTIVE_CANVAS.ty = (vp.clientHeight / 2) - wy * ACTIVE_CANVAS.scale;
        applyCanvasTransform();
      };
    }
  }

  // Generic Tidy Tree Layout Engine (Horizontal or Vertical, exact non-overlapping coordinates!)
  function layoutTree(root, opts) {
    const orient = opts.orient || "H"; // H: left->right, V: top->bottom
    const nodeW = opts.nodeW || 240;
    const nodeH = opts.nodeH || 66;
    const gapX = opts.gapX || (orient === "H" ? 64 : 24);
    const gapY = opts.gapY || (orient === "H" ? 16 : 58);

    const nodes = [];
    const edges = [];
    let leafCursor = 0;

    function place(node, depth) {
      const w = node.w || nodeW;
      const h = node.h || nodeH;
      const kids = node.children || [];
      let mainPos, crossPos;
      if (!kids.length) {
        crossPos = leafCursor;
        leafCursor += (orient === "H" ? h + gapY : w + gapX);
      } else {
        const placedKids = kids.map((k) => place(k, depth + 1));
        const first = placedKids[0], last = placedKids[placedKids.length - 1];
        crossPos = orient === "H"
          ? ((first.y + first.h / 2) + (last.y + last.h / 2)) / 2 - h / 2
          : ((first.x + first.w / 2) + (last.x + last.w / 2)) / 2 - w / 2;
      }
      mainPos = depth * ((orient === "H" ? nodeW + gapX : nodeH + gapY));
      const x = orient === "H" ? mainPos + 24 : crossPos + 24;
      const y = orient === "H" ? crossPos + 24 : mainPos + 24;
      const rec = { ...node, x, y, w, h, cx: x + w / 2, cy: y + h / 2 };
      nodes.push(rec);
      if (kids.length) {
        // Connect to children (look up placed children by ref)
        for (const k of kids) {
          const kr = nodes.find((n) => n._ref === k);
          if (kr) edges.push({ from: rec, to: kr, label: k.edgeLabel || "", dashed: !!k.edgeDashed, color: k.edgeColor || tok("--edge") });
        }
      }
      rec._ref = node;
      return rec;
    }

    // Tag refs first
    const tag = (n) => { n._self = n; (n.children || []).forEach(tag); };
    tag(root);
    // Clean recursive placement returning placed records directly
    nodes.length = 0; edges.length = 0; leafCursor = 0;
    function walk(node, depth) {
      const w = node.w || nodeW;
      const h = node.h || nodeH;
      const kids = node.children || [];
      const placedKids = kids.map((k) => walk(k, depth + 1));
      let crossPos;
      if (!placedKids.length) {
        crossPos = leafCursor;
        leafCursor += (orient === "H" ? h + gapY : w + gapX);
      } else {
        const first = placedKids[0], last = placedKids[placedKids.length - 1];
        crossPos = orient === "H"
          ? ((first.y + first.h / 2) + (last.y + last.h / 2)) / 2 - h / 2
          : ((first.x + first.w / 2) + (last.x + last.w / 2)) / 2 - w / 2;
      }
      const mainPos = depth * ((orient === "H" ? nodeW + gapX : nodeH + gapY));
      const x = orient === "H" ? mainPos + 24 : crossPos + 24;
      const y = orient === "H" ? crossPos + 24 : mainPos + 24;
      const rec = { ...node, x, y, w, h, cx: x + w / 2, cy: y + h / 2 };
      nodes.push(rec);
      for (const kr of placedKids) {
        edges.push({ from: rec, to: kr, label: kr.edgeLabel || "", dashed: !!kr.edgeDashed, color: kr.edgeColor || tok("--edge-strong") });
      }
      return rec;
    }
    walk(root, 0);

    let maxX = 400, maxY = 300;
    for (const n of nodes) {
      if (n.x + n.w + 32 > maxX) maxX = n.x + n.w + 32;
      if (n.y + n.h + 32 > maxY) maxY = n.y + n.h + 32;
    }
    return { nodes, edges, width: maxX, height: maxY, orient };
  }

  function renderTreeSvgMarkup(layout, highlightId) {
    const { nodes, edges, width, height, orient } = layout;
    const edgePaths = edges.map((e) => {
      let d;
      if (orient === "H") {
        const x1 = e.from.x + e.from.w, y1 = e.from.y + e.from.h / 2;
        const x2 = e.to.x, y2 = e.to.y + e.to.h / 2;
        const mx = x1 + (x2 - x1) * 0.48;
        d = `M ${x1} ${y1} H ${mx} V ${y2} H ${x2 - 4}`;
      } else {
        const x1 = e.from.x + e.from.w / 2, y1 = e.from.y + e.from.h;
        const x2 = e.to.x + e.to.w / 2, y2 = e.to.y;
        const my = y1 + (y2 - y1) * 0.48;
        d = `M ${x1} ${y1} V ${my} H ${x2} V ${y2 - 4}`;
      }
      return `<path d="${d}" fill="none" stroke="${e.color}" stroke-width="1.5" ${e.dashed ? 'stroke-dasharray="5 4"' : ""} marker-end="url(#cv-arr)"/>`;
    }).join("");

    const nodeEls = nodes.map((n) => {
      const isHi = highlightId && n.inspectId === highlightId;
      const stroke = isHi ? tok("--accent-solid") : (n.stroke || tok("--accent-border"));
      const sw = isHi ? 2.6 : (n.strokeWidth || 1.4);
      const fill = n.fill || tok("--accent-bg");
      const ink = n.ink || tok("--accent-ink-strong");
      const subInk = n.subInk || tok("--ink-slate");

      if (n.shape === "circle") {
        // Junction node: the circle sits at the left of the node box, the caption fills the free space to its right.
        const r = Math.min(n.h, 54) / 2;
        const ccx = n.x + r + 2, tx = n.x + 2 * r + 12;
        const maxCh = Math.max(8, Math.floor((n.w - 2 * r - 14) / 5.9));
        return `
          <g style="cursor:${n.inspectId ? "pointer" : "default"}" ${n.inspectId ? `data-inspect="${esc(n.inspectId)}"` : ""} data-node-id="${esc(n.inspectId || n.id || "")}" data-cx="${n.cx}" data-cy="${n.cy}">
            <circle cx="${ccx}" cy="${n.cy}" r="${r}" fill="${fill}" stroke="${stroke}" stroke-width="${sw}"/>
            <text x="${ccx}" y="${n.cy + 5}" text-anchor="middle" font-family="ui-monospace,Menlo,monospace" font-size="14" font-weight="700" fill="${ink}">${esc(n.title)}</text>
            <text x="${tx}" y="${n.cy - 2}" font-family="-apple-system,Segoe UI,sans-serif" font-size="11.5" font-weight="650" fill="${ink}">${esc(trunc(n.subtitle, maxCh))}</text>
            ${n.subtitle2 ? `<text x="${tx}" y="${n.cy + 13}" font-family="-apple-system,Segoe UI,sans-serif" font-size="10.5" font-weight="600" fill="${subInk}">${esc(n.subtitle2)}</text>` : ""}
          </g>`;
      }

      const lines = n.lines || [];
      return `
        <g style="cursor:${n.inspectId ? "pointer" : "default"}" ${n.inspectId ? `data-inspect="${esc(n.inspectId)}"` : ""} data-node-id="${esc(n.inspectId || n.id || "")}" data-cx="${n.cx}" data-cy="${n.cy}">
          <rect x="${n.x}" y="${n.y}" width="${n.w}" height="${n.h}" rx="7" fill="${fill}" stroke="${stroke}" stroke-width="${sw}" ${n.dashed ? 'stroke-dasharray="5 3"' : ""}/>
          ${n.kicker ? `<text x="${n.x + 10}" y="${n.y + 15}" font-family="ui-monospace,Menlo,monospace" font-size="10" font-weight="600" fill="${n.kickerInk || subInk}">${esc(trunc(n.kicker, 36))}</text>` : ""}
          <text x="${n.x + 10}" y="${n.y + (n.kicker ? 32 : 22)}" font-family="-apple-system,Segoe UI,sans-serif" font-size="12.5" font-weight="650" fill="${ink}">${esc(trunc(n.title, Math.floor((n.w - 18) / 6.8)))}</text>
          ${lines.map((ln, idx) => `<text x="${n.x + 10}" y="${n.y + (n.kicker ? 48 : 39) + idx * 14}" font-family="${ln.mono ? "ui-monospace,Menlo,monospace" : "-apple-system,Segoe UI,sans-serif"}" font-size="10.5" fill="${ln.color || subInk}">${esc(trunc(ln.text, Math.floor((n.w - 18) / 5.9)))}</text>`).join("")}
        </g>`;
    }).join("");

    const miniNodes = nodes.map((n) => `<rect x="${n.x}" y="${n.y}" width="${n.w}" height="${n.h}" rx="3" fill="${n.fill || tok("--accent-bg")}" stroke="${n.stroke || tok("--accent-border")}" stroke-width="2"/>`).join("");

    return {
      width, height,
      mainInner: edgePaths + nodeEls,
      miniInner: miniNodes,
    };
  }

  function wrapInteractiveCanvas({ title, subtitle, toolbarExtra = "", svgContent, exportName = "diagram.png" }) {
    return `
      <div class="canvas-pane">
        <div class="canvas-head">
          <div>
            <h3>${esc(title)}</h3>
            ${subtitle ? `<div style="font-size:12px;color:var(--ink-muted)">${subtitle}</div>` : ""}
          </div>
          <span style="font-size:11.5px;color:var(--ink-muted)">Drag to pan · Scroll to zoom · Click any box to inspect</span>
        </div>
        <div class="canvas-viewport" id="cv-vp">
          <div class="canvas-toolbar" role="toolbar" aria-label="Diagram controls">
            <button type="button" class="ct-btn" id="cv-zin" title="Zoom in">+</button>
            <button type="button" class="ct-btn" id="cv-zout" title="Zoom out">−</button>
            <span class="ct-zoom num" id="cv-zoom-lbl">100%</span>
            <button type="button" class="ct-btn" id="cv-100" title="Reset to 100% readable scale">100%</button>
            <button type="button" class="ct-btn" id="cv-fit" title="Fit entire diagram to viewport">Fit All</button>
            <span class="ct-sep"></span>
            <button type="button" class="ct-btn" id="cv-png" data-export-name="${esc(exportName)}">Export PNG</button>
            ${toolbarExtra}
          </div>
          <svg class="main-svg" id="cv-svg" role="img" aria-label="${esc(title)}">
            <defs>
              <marker id="cv-arr" viewBox="0 0 10 10" refX="8" refY="5" markerWidth="6" markerHeight="6" orient="auto-start-reverse">
                <path d="M 0 1.5 L 9 5 L 0 8.5 z" fill="${tok("--edge-strong")}"/>
              </marker>
            </defs>
            <g id="cv-g">${svgContent.mainInner}</g>
          </svg>
          <div class="minimap" id="cv-minimap" title="Click to navigate viewport">
            <svg viewBox="0 0 ${svgContent.width} ${svgContent.height}" preserveAspectRatio="xMidYMid meet">
              ${svgContent.miniInner}
              <rect class="minimap-vp" id="cv-mm-vp" x="0" y="0" width="${svgContent.width}" height="${svgContent.height}"/>
            </svg>
          </div>
        </div>
      </div>`;
  }

  // -------------------------------------------------------------------------
  // 5. View Renderers
  // -------------------------------------------------------------------------

  let pendingCanvas = null; // { width, height, focusId }

  function renderOverview() {
    const s = snap();
    const order = s.matrix_order;
    const fc = s.finding_counts;
    const uncoupledCount = order.filter((k) => s.matrices[k].classification === "uncoupled").length;
    const sibUnkTotal = unknownTotal(s);
    const activeCtx = BY_ID[s.context_id];
    const proposedDps = DATA.dps.filter((d) => d.decision === "proposed");
    const cycles = cycleList(s);
    const cycScope = scopeIds(s).find((k) => matrixOf(s, k).has_known_cycle);
    const unkScopes = order.filter((k) => s.matrices[k].unknown_count > 0);
    const provisionalCount = DATA.decisions.filter((d) => d.provisional).length;
    const evidenceCount = DATA.decisions.reduce((a, d) => a + (d.candidates || []).filter((c) => c.information && c.information.basis === "measured").length, 0);
    const missingScn = s.findings.filter((f) => f.code === "missing_leaf_scenario").slice(0, 2);
    const noModLeaves = DATA.dps.filter((d) => d.is_leaf && !(DP_TO_MODS.get(d.id) || []).length).length;
    const noOwnsState = DATA.modules.filter((m) => !("owns_state" in m)).length;
    const otherCtxButtons = DATA.nav.contexts.filter((c) => c.key !== state.ctxKey).map((c) => {
      const isUncond = !c.id;
      return `<button type="button" class="btn sm ${isUncond ? "" : "accent"}" data-set-ctx="${esc(c.key)}" ${c.available ? "" : `disabled title="${esc(c.reason || "Not available")}"`}>${isUncond ? "Compare unconditional" : "Apply " + esc(humanLabel(c.label))}</button>`;
    }).join("");

    const rowsHtml = scopeIds(s).map((sid) => {
      const m = matrixOf(s, sid);
      const diagCount = m.grid.flat().filter((c) => c === "D").length;
      const cycCells = m.grid.flat().filter((c) => c === "C").length;
      const nonCycOff = Math.max(0, m.off_diag_material_count - cycCells);
      const tot = m.total_cells || 1;
      const pct = (v) => ((v / tot) * 100).toFixed(2) + "%";
      return `
        <tr class="clickable" data-open-matrix="${esc(sid)}">
          <td>
            <div style="font-weight:600">${esc(scopeDisplayName(sid))}</div>
            <div class="mono" style="font-size:11px;color:var(--ink-muted)">${esc(sid)}</div>
          </td>
          <td class="num mono">${m.ordered_frs.length}×${m.ordered_dps.length}</td>
          <td>${clsPill(m.classification, m.has_known_cycle)}</td>
          <td>${juncPill(m.junction, m.junction_provisional)}</td>
          <td>
            <div class="bar-track">
              <span class="bar-seg d" style="width:${pct(diagCount)}"></span>
              <span class="bar-seg c" style="width:${pct(cycCells)}"></span>
              <span class="bar-seg x" style="width:${pct(nonCycOff)}"></span>
              <span class="bar-seg z" style="width:${pct(m.zero_count)}"></span>
              <span class="bar-seg u" style="width:${pct(m.unknown_count)}"></span>
            </div>
            <div class="mono num" style="font-size:11px;color:var(--ink-muted);margin-top:3px">
              <b>${m.material_count}</b> X · <b>${m.zero_count}</b> 0 · <b>${m.unknown_count}</b> ?
            </div>
          </td>
          <td style="text-align:right"><button type="button" class="btn sm" data-open-matrix="${esc(sid)}">Open →</button></td>
        </tr>`;
    }).join("") || `<tr><td colspan="6" style="color:var(--ink-muted)">This design has no matrix scope.</td></tr>`;

    let cycleCard = "";
    if (cycles.length) {
      const first = matrixOf(s, cycScope).cycles[0];
      const rec = DATA.couplings.find((c) => c.scope === cycScope);
      const missing = rec ? missingSafety(rec).length : 0;
      const recText = rec
        ? ` Recorded in ${erefBtn(rec.id)}${missing ? `, missing ${missing} architecture feedback safety field${missing !== 1 ? "s" : ""}` : ""}.`
        : " No coupling record.";
      cycleCard = `
        <div class="triage-card danger">
          <div class="triage-top">
            <span class="pill solid-danger">Residual Coupling Cycle</span>
            <span class="triage-stat num">${cycles.length} cycle${cycles.length !== 1 ? "s" : ""}</span>
          </div>
          <p>In <strong>${esc(scopeDisplayName(cycScope))}</strong>, ${first.map((d) => erefBtn(d)).join(" ↔ ")} form a ${first.length}-control cycle.${recText}${cycles.length > 1 ? ` ${cycles.length - 1} more cycle${cycles.length > 2 ? "s" : ""} in other scopes.` : ""}</p>
          <div class="triage-actions">
            <button type="button" class="btn sm primary" data-open-matrix="${esc(cycScope)}" data-mx-display="focus">See cycle in matrix</button>
            <button type="button" class="btn sm" data-open-se="reqdiag">Requirement diagram</button>
          </div>
        </div>`;
    }

    const unkText = unkScopes.slice(0, 2).map((k) => `<strong>${s.matrices[k].unknown_count}</strong> cell${s.matrices[k].unknown_count !== 1 ? "s" : ""} of ${esc(scopeDisplayName(k))}`).join(" and ");
    const matrixText = activeCtx
      ? `Under ${erefBtn(activeCtx.id)}, <strong>${uncoupledCount}</strong> of ${order.length} scopes are uncoupled${unkText ? `; ${unkText} remain <code class="inl">?</code>` : "; no sibling cell is <code class=\"inl\">?</code>"}.`
      : `Without an operating context, <strong>${sibUnkTotal}</strong> sibling cell${sibUnkTotal !== 1 ? "s are" : " is"} <code class="inl">?</code>${DATA.contexts.length ? ". Influence claims scoped to a context are inactive" : ""}.`;

    return `
      <div class="surface">
        <div style="display:flex;align-items:flex-start;justify-content:space-between;gap:16px;flex-wrap:wrap">
          <div style="min-width:0;flex:1 1 360px">
            <div class="section-kicker">Axiomatic Software Design${DATA.nav.tool_version ? " · " + esc(DATA.nav.tool_version) : ""}</div>
            <h1>${esc(brand().title)} <span class="mono" style="font-size:14.5px;font-weight:500;color:var(--ink-muted)">${esc(DATA.design.id)}</span></h1>
            ${DATA.design.boundary ? `<p style="margin-top:8px;color:var(--ink-secondary);font-size:14px">${fmtText(DATA.design.boundary)}</p>` : ""}
          </div>
          <div style="display:flex;flex-direction:column;gap:6px;align-items:flex-start">
            <span class="pill ${s.error_count ? "danger" : "ok"}"><span class="dot ${s.error_count ? "danger" : "ok"}"></span>${s.error_count || 0} Errors · ${esc(cap(DATA.nav.profile))} profile</span>
            <span class="pill ${activeCtx ? "accent" : "warn"}">
              <span class="dot ${activeCtx ? "accent" : "warn"}"></span>
              ${activeCtx ? "Context: " + esc(humanLabel(activeCtx.label)) : "Unconditional (no context)"}
            </span>
          </div>
        </div>
        <div style="display:flex;gap:18px;flex-wrap:wrap;margin-top:14px;padding-top:12px;border-top:1px solid var(--border);font-size:12.5px;color:var(--ink-secondary)">
          ${DATA.design.level ? `<div><span class="mono" style="font-size:10.5px;text-transform:uppercase;color:var(--ink-muted)">Level</span><div>${fmtText(DATA.design.level)}</div></div>` : ""}
          <div><span class="mono" style="font-size:10.5px;text-transform:uppercase;color:var(--ink-muted)">Files (${DATA.files.length})</span><div class="d-pills" style="margin-top:3px">${DATA.files.map((f) => `<span class="loc-tag">${esc(f)}</span>`).join("")}</div></div>
          <div><span class="mono" style="font-size:10.5px;text-transform:uppercase;color:var(--ink-muted)">Sources (${DATA.sources.length})</span><div class="d-pills" style="margin-top:3px">${DATA.sources.map((src) => erefBtn(src.id, { short: true })).join("") || `<span style="color:var(--ink-muted)">none</span>`}</div></div>
        </div>
      </div>

      <div class="triage-grid">
        ${cycleCard}

        <div class="triage-card ${sibUnkTotal > 0 ? "warn" : "accent"}">
          <div class="triage-top">
            <span class="pill ${sibUnkTotal > 0 ? "warn" : "accent"}">Matrix Resolution</span>
            <span class="triage-stat num">${uncoupledCount} / ${order.length} uncoupled</span>
          </div>
          <p>${matrixText}</p>
          <div class="triage-actions">
            ${order.length ? `<button type="button" class="btn sm" data-open-matrix="${esc(unkScopes[0] || order[0])}" data-mx-display="unknown">Highlight unknowns (?)</button>` : ""}
            ${otherCtxButtons}
          </div>
        </div>

        <div class="triage-card warn">
          <div class="triage-top">
            <span class="pill warn">Provisional Trade-Offs</span>
            <span class="triage-stat num">${DATA.decisions.length} decisions</span>
          </div>
          <p><strong>${DATA.dps.filter((d) => !ACTIVE_DP.has(d.id)).length}</strong> alternative DPs evaluated${proposedDps.length ? ` (${proposedDps.length} open proposal: ${proposedDps.map((d) => erefBtn(d.id)).join(" ")})` : ""}. <strong>${provisionalCount}</strong> of ${DATA.decisions.length} decisions are <strong>provisional</strong>, and <strong>${evidenceCount}</strong> candidate${evidenceCount !== 1 ? "s have" : " has"} measured evidence.</p>
          <div class="triage-actions">
            <button type="button" class="btn sm" data-goto="decisions">${`Review ${DATA.decisions.length} decisions →`}</button>
            <button type="button" class="btn sm" data-goto="board">Open Domain Board</button>
          </div>
        </div>

        <div class="triage-card warn">
          <div class="triage-top">
            <span class="pill warn">Actionable Completeness Gaps</span>
            <span class="triage-stat num">${(fc.missing_leaf_scenario || 0) + (fc.incomplete_module_contract || 0) + (fc.incomplete_feedback_contract || 0)} contract gaps</span>
          </div>
          <p><strong>${fc.missing_leaf_scenario || 0}</strong> leaf FRs have unverified criteria${missingScn.length ? ` (${missingScn.map((f) => erefBtn(f.subject)).join(", ")})` : ""}, <strong>${noModLeaves}</strong> leaf DPs have no module, <strong>${noOwnsState}</strong> module${noOwnsState !== 1 ? "s" : ""} omit${noOwnsState === 1 ? "s" : ""} <code class="inl">owns_state</code>, and <strong>${fc.incomplete_criterion || 0}</strong> criteria are qualitative.</p>
          <div class="triage-actions">
            <button type="button" class="btn sm" data-goto="risks">Triage findings →</button>
            <button type="button" class="btn sm" data-open-se="rtm">Open RTM</button>
          </div>
        </div>
      </div>

      <div class="surface block-gap">
        <div class="section-head" style="margin-bottom:10px">
          <div>
            <h2>Scope Independence Scorecard</h2>
            <p>Derived sibling matrices and leaf master matrix under <strong>${s.context_id ? esc(s.context_id) : "no selected context"}</strong>.</p>
          </div>
          <div class="d-pills" style="font-size:11.5px;color:var(--ink-muted)">
            <span><span class="dot ok"></span> Diagonal X</span>
            <span><span class="dot danger"></span> Cycle X</span>
            <span><span class="dot warn"></span> Off-diag X</span>
            <span><span class="dot" style="background:var(--border)"></span> Zero (0)</span>
            <span><span class="dot unk"></span> Unknown (?)</span>
          </div>
        </div>
        <div style="overflow-x:auto">
          <table class="score-table">
            <thead><tr><th>Scope</th><th>Size</th><th>Classification</th><th>Junction</th><th>Distribution</th><th></th></tr></thead>
            <tbody>${rowsHtml}</tbody>
          </table>
        </div>
      </div>

      <div class="domain-strip">
        <button type="button" class="domain-box" data-goto="board">
          <div class="domain-num">1 · Customer Domain</div>
          <div class="domain-name">Domain Board</div>
          <div class="domain-metrics"><span><strong>${DATA.stakeholders.length}</strong> stakeholders · <strong>${DATA.needs.length}</strong> needs</span><span><strong>${DATA.constraints.length}</strong> constraints</span></div>
        </button>
        <button type="button" class="domain-box" data-goto="tree">
          <div class="domain-num">2 · Functional Domain</div>
          <div class="domain-name">Requirements Tree</div>
          <div class="domain-metrics"><span><strong>${DATA.frs.length}</strong> FRs (${DATA.leaf_fr_ids.length} leaves)</span><span><strong>${DATA.frs.reduce((a, f) => a + (f.criteria || []).length, 0)}</strong> acceptance criteria</span></div>
        </button>
        <button type="button" class="domain-box" data-goto="matrix">
          <div class="domain-num">3 · Physical Domain</div>
          <div class="domain-name">Design Matrix</div>
          <div class="domain-metrics"><span><strong>${DATA.active_dp_ids.length}</strong> selected · <strong>${DATA.dps.length - DATA.active_dp_ids.length}</strong> alt DPs</span><span><strong>${DATA.decisions.length}</strong> recorded decisions</span></div>
        </button>
        <button type="button" class="domain-box" data-goto="se">
          <div class="domain-num">4 · Systems Engineering</div>
          <div class="domain-name">${SE_TABS.length} SE Diagrams</div>
          <div class="domain-metrics"><span><strong>${DATA.modules.length}</strong> modules · <strong>${DATA.states.length}</strong> states</span><span><strong>${DATA.scenarios.length}</strong> scenarios · RTM</span></div>
        </button>
      </div>
    `;
  }

  // -------------------------------------------------------------------------
  // VIEW 2: 5-COLUMN AXIOMATIC DESIGN DOMAIN BOARD
  // -------------------------------------------------------------------------
  function renderBoard() {
    const s = snap();
    const cycleSet = cycleDpSet(s);
    const verifiedSet = new Set(s.verified_criteria);
    const connected = computeBoardConnected(state.boardSelectedId);
    const hasSel = Boolean(state.boardSelectedId && connected.size);
    const q = state.boardQuery.trim().toLowerCase();

    const eyeSvg = `<svg width="15" height="15" viewBox="0 0 20 20" fill="none" stroke="currentColor" stroke-width="1.6"><path d="M2 10s3-5.5 8-5.5S18 10 18 10s-3 5.5-8 5.5S2 10 2 10z"/><circle cx="10" cy="10" r="2.3"/></svg>`;

    const cols = [
      {
        key: "ca",
        title: "Customer Attributes",
        sub: "Needs",
        items: DATA.needs.map((n) => {
          const fc = (NEED_TO_FRS.get(n.id) || []).length;
          return {
            id: n.id,
            code: n.stakeholder ? humanLabel(n.stakeholder.replace("stakeholder.", "")) : "Need",
            title: humanLabel(n.label),
            desc: n.statement,
            pills: [`${fc} FR${fc !== 1 ? "s" : ""}`],
          };
        }),
      },
      {
        key: "con",
        title: "Constraints",
        sub: "Bounds",
        items: DATA.constraints.map((c) => {
          const tc = (CON_TO_ITEMS.get(c.id) || []).length;
          return {
            id: c.id,
            code: (c.kind || "constraint").toUpperCase(),
            title: humanLabel(c.label),
            desc: c.statement,
            pills: [`${tc} target${tc !== 1 ? "s" : ""}`],
          };
        }),
      },
      {
        key: "fr",
        title: "Functional Requirements",
        sub: "FR",
        items: DATA.frs.map((f) => {
          const dp = selectedDpOf(f.id);
          const uncov = f.is_leaf && (f.criteria || []).some((c) => !verifiedSet.has(c.id));
          return {
            id: f.id,
            code: shortAlias(f) || "FR",
            title: humanLabel(f.label),
            desc: f.statement,
            cycle: dp && cycleSet.has(dp.id),
            pills: [
              f.is_leaf ? "Leaf" : `${(FR_CHILDREN_BY_PARENT.get(dp?.id) || []).length} sub-FRs`,
              uncov ? "! Unverified" : null,
            ].filter(Boolean),
          };
        }),
      },
      {
        key: "dp",
        title: "Design Parameters",
        sub: "DP",
        items: DATA.dps.filter((d) => state.boardShowAltDps || ACTIVE_DP.has(d.id)).map((d) => ({
          id: d.id,
          code: shortAlias(d) || "DP",
          title: humanLabel(d.label),
          desc: d.responsibility,
          cycle: cycleSet.has(d.id),
          pills: [
            !ACTIVE_DP.has(d.id) ? d.decision : null,
            (DP_TO_MODS.get(d.id) || []).length ? `mod:${DP_TO_MODS.get(d.id)[0].label}` : (d.is_leaf && ACTIVE_DP.has(d.id) ? "No module" : null),
          ].filter(Boolean),
        })),
      },
      {
        key: "pv",
        title: "Process & Modules",
        sub: `${DATA.pvs.length} PVs · ${DATA.modules.length} Modules · ${DATA.states.length} States`,
        items: [
          ...DATA.pvs.map((p) => ({
            id: p.id,
            code: "PV",
            title: humanLabel(p.label),
            desc: p.note || p.address || "",
            pills: [p.kind || "pv"],
          })),
          ...DATA.modules.map((m) => ({
            id: m.id,
            code: "MODULE",
            title: humanLabel(m.label),
            desc: `Realizes ${m.realizes.length} DP${m.realizes.length !== 1 ? "s" : ""}. ${m.failure_behavior || ""}`,
            pills: ["owns_state" in m ? `${(m.owns_state || []).length} state` : "! owns_state omitted"],
          })),
          ...DATA.states.map((st) => ({
            id: st.id,
            code: "STATE",
            title: humanLabel(st.label),
            desc: st.description,
            pills: ["Owned state"],
          })),
        ],
      },
    ];

    const bannerHtml = hasSel ? `
      <div class="board-banner">
        <span><strong>Tracing:</strong> ${esc(entityTitle(state.boardSelectedId))} <code class="inl">${esc(state.boardSelectedId)}</code></span>
        <span class="pill ok">${connected.size} linked elements highlighted across columns</span>
        <div style="margin-left:auto;display:flex;gap:6px;flex-wrap:wrap">
          <button type="button" class="btn sm ${state.boardLinkedOnly ? "accent" : ""}" id="board-linked-only">${state.boardLinkedOnly ? "Showing linked only" : "Filter to linked only"}</button>
          <button type="button" class="btn sm" data-inspect="${esc(state.boardSelectedId)}">Open Inspector</button>
          <button type="button" class="btn sm ghost" id="board-clear-sel">Clear ×</button>
        </div>
      </div>` : "";

    const colsHtml = cols.map((col) => {
      if (state.boardHiddenCols.has(col.key)) {
        return `
          <div class="board-col collapsed-col" data-board-col-toggle="${col.key}" title="Show ${esc(col.title)}">
            <span class="eye-btn">${eyeSvg}</span>
            <div style="writing-mode:vertical-rl;transform:rotate(180deg);font-weight:650;font-size:12.5px;color:var(--ink-secondary);margin-top:10px">${esc(col.title)} (${col.items.length})</div>
          </div>`;
      }
      const visible = col.items.filter((it) => {
        if (hasSel && state.boardLinkedOnly && !connected.has(it.id)) return false;
        if (q && !(`${it.id} ${it.code} ${it.title} ${it.desc}`).toLowerCase().includes(q)) return false;
        return true;
      });
      return `
        <section class="board-col" aria-label="${esc(col.title)}">
          <div class="board-col-head">
            <div class="board-col-title">
              <span style="overflow:hidden;text-overflow:ellipsis;white-space:nowrap">${esc(col.title)}</span>
              <span class="pill mono" style="font-size:10.5px;padding:1px 6px">${visible.length}</span>
            </div>
            <button type="button" class="eye-btn" data-board-col-toggle="${col.key}" title="Hide column">${eyeSvg}</button>
          </div>
          <div class="board-col-body">
            ${col.key === "pv" ? `<div style="font-size:11.5px;color:var(--ink-muted);padding:4px 6px;background:var(--surface-subtle);border-radius:6px">Model declares <strong>${DATA.pvs.length}</strong> <code class="inl">pv</code> blocks; showing <strong>${DATA.modules.length}</strong> modules and <strong>${DATA.states.length}</strong> states.</div>` : ""}
            ${visible.map((it) => {
              const isAct = state.boardSelectedId === it.id;
              const isLink = hasSel && !isAct && connected.has(it.id);
              const isDim = hasSel && !connected.has(it.id);
              return `
                <div class="b-card ${isAct ? "is-active" : (isLink ? "is-linked" : "")} ${it.cycle ? "is-cycle" : ""} ${isDim ? "is-dim" : ""}" data-board-pick="${esc(it.id)}" role="button" tabindex="0">
                  <div class="b-card-top">
                    <span class="b-card-code">${esc(it.code)}</span>
                    <button type="button" class="btn sm ghost" style="padding:1px 6px;font-size:11px" data-inspect="${esc(it.id)}" title="Open details in Inspector">Details</button>
                  </div>
                  <div class="b-card-title">${esc(it.title)}</div>
                  <div class="b-card-desc">${fmtText(it.desc)}</div>
                  ${it.pills.length ? `<div class="b-card-foot">${it.pills.map((p) => `<span class="pill ${p.startsWith("!") ? "danger" : (p === "No module" || p === "proposed" ? "warn" : "unk")}" style="font-size:10.5px;padding:1px 6px">${esc(p.replace(/^!\s*/, ""))}</span>`).join("")}</div>` : ""}
                </div>`;
            }).join("") || `<div style="padding:20px;text-align:center;font-size:12.5px;color:var(--ink-muted)">No items match.</div>`}
          </div>
        </section>`;
    }).join("");

    return `
      <div class="section-head" style="margin-bottom:10px">
        <div>
          <div class="section-kicker">Axiomatic Design · Five-Domain Overview</div>
          <h1>Domain Board</h1>
          <p>Click any card in any column to highlight its complete trace thread across Customer, Constraint, Functional, Physical, and Process domains. Use the eye icon to fold columns.</p>
        </div>
        <div class="toolbar" style="margin:0">
          <input type="search" class="input" id="board-search" placeholder="${`Filter all ${BOARD_COLS.length} columns…`}" value="${esc(state.boardQuery)}">
          <button type="button" class="chip" aria-pressed="${state.boardShowAltDps}" id="board-alt-dps">${`Show inactive DPs (+${DATA.dps.length - DATA.active_dp_ids.length})`}</button>
          ${state.boardHiddenCols.size ? `<button type="button" class="btn sm" id="board-show-all-cols">Show all columns</button>` : ""}
        </div>
      </div>
      ${bannerHtml}
      <div class="board-grid">${colsHtml}</div>
    `;
  }

  // -------------------------------------------------------------------------
  // VIEW 3: SPLIT-PANE REQUIREMENTS TREE
  // -------------------------------------------------------------------------
  function buildRequirementsTreeData() {
    const s = snap();
    const cycleSet = cycleDpSet(s);
    const verifiedSet = new Set(s.verified_criteria);

    if (state.treeDomain === "need") {
      return {
        listItems: DATA.needs.map((n) => ({ id: n.id, code: humanLabel((n.stakeholder || "").replace("stakeholder.", "")), title: humanLabel(n.label), desc: n.statement })),
        root: {
          title: `${brand().title} Needs`,
          kicker: `${DATA.stakeholders.length} Stakeholders · ${DATA.needs.length} Needs`,
          fill: tok("--ink"), stroke: tok("--ink"), ink: tok("--on-ink"), kickerInk: tok("--on-ink-muted"), w: 230, h: 56,
          children: DATA.stakeholders.map((st) => ({
            inspectId: st.id,
            kicker: "STAKEHOLDER",
            title: humanLabel(st.label),
            fill: tok("--accent-bg-soft"), stroke: tok("--accent-border"), ink: tok("--accent-ink-strong"), w: 220, h: 56,
            children: DATA.needs.filter((n) => n.stakeholder === st.id).map((n) => {
              const frs = DIRECT_NEED_TO_FRS.get(n.id) || [];
              return {
                inspectId: n.id,
                kicker: `${frs.length} direct FR${frs.length !== 1 ? "s" : ""}`,
                title: humanLabel(n.label),
                lines: [{ text: n.statement }],
                fill: tok("--surface"), stroke: tok("--border-strong"), ink: tok("--ink"), w: 260, h: 68,
              };
            }),
          })),
        },
        nodeW: 260, nodeH: 68,
      };
    }

    if (state.treeDomain === "module") {
      return {
        listItems: DATA.modules.map((m) => ({ id: m.id, code: `${m.realizes.length} DPs`, title: humanLabel(m.label), desc: m.failure_behavior || "" })),
        root: {
          title: "Logical Modules",
          kicker: `${DATA.modules.length} Modules · ${DATA.states.length} States`,
          fill: tok("--ink"), stroke: tok("--ink"), ink: tok("--on-ink"), kickerInk: tok("--on-ink-muted"), w: 220, h: 56,
          children: DATA.modules.map((m) => ({
            inspectId: m.id,
            kicker: "owns_state" in m ? `STATE: ${(m.owns_state || []).map((x) => x.replace("state.", "")).join(", ") || "none"}` : "OWNS_STATE OMITTED",
            kickerInk: "owns_state" in m ? tok("--ink-slate") : tok("--warn-ink-mid"),
            title: humanLabel(m.label),
            lines: [{ text: `Realizes ${m.realizes.length} DP(s) · ${(m.dependencies || []).length} dep(s)` }],
            fill: "owns_state" in m ? tok("--surface") : tok("--warn-bg-soft"),
            stroke: "owns_state" in m ? tok("--edge") : tok("--warn-solid"),
            ink: tok("--ink"), w: 250, h: 66,
            children: state.treeShowParams ? m.realizes.map((did) => {
              const d = BY_ID[did];
              return { inspectId: did, kicker: shortAlias(d) || "DP", title: humanLabel(d.label), fill: tok("--ok-bg"), stroke: tok("--ok-border"), ink: tok("--ok-ink"), w: 220, h: 52 };
            }) : [],
          })),
        },
        nodeW: 250, nodeH: 66,
      };
    }

    // FR or DP hierarchy tree
    const isDpMode = state.treeDomain === "dp";
    const buildFrNode = (f) => {
      const dp = selectedDpOf(f.id);
      const kids = dp ? (FR_CHILDREN_BY_PARENT.get(dp.id) || []) : [];
      const inCyc = dp && cycleSet.has(dp.id);
      const uncov = f.is_leaf && (f.criteria || []).some((c) => !verifiedSet.has(c.id));
      const lines = [];
      if (isDpMode && dp) {
        lines.push({ text: dp.responsibility });
        if (state.treeShowParams) lines.push({ text: `Controls ${shortAlias(f) || f.label}: ${f.statement}`, color: tok("--accent-ink") });
      } else {
        lines.push({ text: f.statement });
        if (state.treeShowParams && dp) lines.push({ text: `DP → ${shortAlias(dp) || ""} ${humanLabel(dp.label)}`, color: tok("--ok-ink-mid"), mono: true });
      }
      if (state.treeShowCriteria && (f.criteria || []).length) {
        lines.push({ text: `Criteria (${f.criteria.length}): ${f.criteria.map((c) => humanLabel(c.label)).join(", ")}`, color: uncov ? tok("--danger-ink-mid") : tok("--ink-muted") });
      }
      const h = 42 + lines.length * 15;
      return {
        inspectId: isDpMode && dp ? dp.id : f.id,
        kicker: isDpMode && dp
          ? `${shortAlias(dp) || "DP"}${inCyc ? " · CYCLE" : ""}`
          : `${shortAlias(f) || "FR"}${inCyc ? " · CYCLE" : ""}${uncov ? " · UNVERIFIED" : ""}`,
        kickerInk: inCyc || uncov ? tok("--danger-ink-mid") : (isDpMode ? tok("--ok-ink-mid") : tok("--accent-ink")),
        title: isDpMode && dp ? humanLabel(dp.label) : humanLabel(f.label),
        lines,
        fill: inCyc ? tok("--danger-bg-soft") : (isDpMode ? tok("--ok-bg-soft") : tok("--accent-bg-soft")),
        stroke: inCyc ? tok("--danger-solid") : (isDpMode ? tok("--ok-border") : tok("--accent-border")),
        strokeWidth: inCyc ? 2 : 1.4,
        ink: inCyc ? tok("--danger-ink") : (isDpMode ? tok("--ok-ink") : tok("--accent-ink-strong")),
        w: state.treeShowParams || state.treeShowCriteria ? 286 : 250,
        h,
        children: kids.map(buildFrNode),
      };
    };

    const rootFrs = FR_CHILDREN_BY_PARENT.get(DATA.design.id) || [];
    let treeRoot;
    if (state.treeBranch !== "all" && BY_ID[state.treeBranch]) {
      treeRoot = buildFrNode(BY_ID[state.treeBranch]);
    } else if (!rootFrs.length) {
      treeRoot = { title: brand().title, kicker: "NO FUNCTIONAL REQUIREMENTS", fill: tok("--ink"), stroke: tok("--ink"), ink: tok("--on-ink"), kickerInk: tok("--on-ink-muted"), w: 250, h: 52, children: [] };
    } else {
      treeRoot = rootFrs.length === 1 ? buildFrNode(rootFrs[0]) : { title: "Functional Requirements", children: rootFrs.map(buildFrNode) };
    }

    const listItems = isDpMode
      ? DATA.dps.filter((d) => ACTIVE_DP.has(d.id)).map((d) => ({ id: d.id, code: shortAlias(d) || "DP", title: humanLabel(d.label), desc: d.responsibility, cycle: cycleSet.has(d.id) }))
      : DATA.frs.map((f) => ({ id: f.id, code: shortAlias(f) || "FR", title: humanLabel(f.label), desc: f.statement, cycle: selectedDpOf(f.id) && cycleSet.has(selectedDpOf(f.id).id) }));

    return {
      listItems,
      root: treeRoot,
      nodeW: state.treeShowParams || state.treeShowCriteria ? 286 : 250,
      nodeH: state.treeShowParams && state.treeShowCriteria ? 88 : 74,
    };
  }

  const emptyView = (title, text) => `
    <div class="surface"><h1>${esc(title)}</h1><p style="margin-top:8px;color:var(--ink-secondary);font-size:14px">${esc(text)}</p></div>`;

  function subtreeSize(f) {
    const dp = selectedDpOf(f.id);
    return 1 + (dp ? (FR_CHILDREN_BY_PARENT.get(dp.id) || []).reduce((a, c) => a + subtreeSize(c), 0) : 0);
  }

  function renderTreeView() {
    const td = buildRequirementsTreeData();
    const layout = layoutTree(td.root, { orient: state.treeOrient, nodeW: td.nodeW, nodeH: td.nodeH });
    const svgContent = renderTreeSvgMarkup(layout, state.treeFocusId);
    pendingCanvas = { width: svgContent.width, height: svgContent.height, focusId: state.treeFocusId };

    const q = state.treeSearch.trim().toLowerCase();
    const filteredList = td.listItems.filter((it) => !q || (`${it.id} ${it.code} ${it.title} ${it.desc}`).toLowerCase().includes(q));

    const branchSel = ((state.treeDomain === "fr" || state.treeDomain === "dp") && DATA.nav.branches.length) ? `
      <span class="ct-sep"></span>
      <select class="select" id="tree-branch-sel" style="padding:3px 7px;font-size:12px" aria-label="Branch focus">
        <option value="all" ${state.treeBranch === "all" ? "selected" : ""}>All branches (${DATA.frs.length})</option>
        ${DATA.nav.branches.filter((b) => BY_ID[b.fr]).map((b) => `<option value="${esc(b.fr)}" ${state.treeBranch === b.fr ? "selected" : ""}>${esc(shortAlias(BY_ID[b.fr]) ? shortAlias(BY_ID[b.fr]) + " " : "")}${esc(humanLabel(BY_ID[b.fr].label))} (${subtreeSize(BY_ID[b.fr])})</option>`).join("")}
      </select>` : "";

    const toolbarExtra = `
      <span class="ct-sep"></span>
      <button type="button" class="ct-btn" id="tree-toggle-orient">${state.treeOrient === "H" ? "Horizontal" : "Vertical"}</button>
      <button type="button" class="ct-btn" id="tree-toggle-criteria" aria-pressed="${state.treeShowCriteria}">Criteria</button>
      <button type="button" class="ct-btn" id="tree-toggle-params" aria-pressed="${state.treeShowParams}">Parameters</button>
      ${branchSel}
    `;

    const domainTitles = { fr: "Requirement Tree (FR)", dp: "Design Parameter Tree (DP)", need: "Stakeholder Needs Tree", module: "Module Realization Tree" };

    return `
      <div class="tree-split">
        <aside class="tree-list-pane" aria-label="Hierarchy list">
          <div class="tree-list-head">
            <select class="select" id="tree-domain-sel" aria-label="Select tree domain">
              <option value="fr" ${state.treeDomain === "fr" ? "selected" : ""}>Functional Requirements (${DATA.frs.length})</option>
              <option value="dp" ${state.treeDomain === "dp" ? "selected" : ""}>Design Parameters (${DATA.active_dp_ids.length})</option>
              <option value="need" ${state.treeDomain === "need" ? "selected" : ""}>Customer Needs (${DATA.needs.length})</option>
              <option value="module" ${state.treeDomain === "module" ? "selected" : ""}>Logical Modules (${DATA.modules.length})</option>
            </select>
            <input type="search" class="input" id="tree-search" style="min-width:0;width:100%" placeholder="Jump to node…" value="${esc(state.treeSearch)}">
          </div>
          <div class="tree-list-scroll">
            ${filteredList.map((it) => `
              <div class="b-card ${state.treeFocusId === it.id ? "is-active" : ""} ${it.cycle ? "is-cycle" : ""}" data-tree-focus="${esc(it.id)}" role="button" tabindex="0">
                <div class="b-card-top">
                  <span class="b-card-code">${esc(it.code)}</span>
                  <button type="button" class="btn sm ghost" style="padding:1px 5px;font-size:11px" data-inspect="${esc(it.id)}">Inspect</button>
                </div>
                <div class="b-card-title">${esc(it.title)}</div>
                <div class="b-card-desc">${fmtText(it.desc)}</div>
              </div>`).join("") || `<div style="padding:16px;text-align:center;font-size:12.5px;color:var(--ink-muted)">No matching nodes.</div>`}
          </div>
        </aside>
        ${wrapInteractiveCanvas({
          title: domainTitles[state.treeDomain],
          subtitle: `${layout.nodes.length} nodes · ${state.treeShowParams ? "Showing paired parameters" : "Hierarchy only"}`,
          toolbarExtra,
          svgContent,
          exportName: `${slug(DATA.design.label)}-${state.treeDomain}-tree.png`,
        })}
      </div>
    `;
  }

  // -------------------------------------------------------------------------
  // VIEW 4: MULTI-MODE DESIGN MATRIX WORKBENCH
  // -------------------------------------------------------------------------
  function renderMatrixView() {
    const s = snap();

    // Non-FR/DP matrix modes: CA/FR and DP/Module (strictly from authored links!)
    if (state.mxMode === "ca_fr" || state.mxMode === "dp_mod") {
      const isCaFr = state.mxMode === "ca_fr";
      const rows = isCaFr ? DATA.needs : DATA.modules;
      const isLevelOne = (f) => {
        if (!f.parent) return true;
        const p = BY_ID[f.parent];
        const c = p && p.controls && p.controls.length ? BY_ID[p.controls[0]] : null;
        return Boolean(c && !c.parent);
      };
      const cols = isCaFr ? DATA.frs.filter((f) => state.mxDepth === "leaves" ? f.is_leaf : isLevelOne(f)) : DATA.dps.filter((d) => ACTIVE_DP.has(d.id) && (state.mxDepth === "leaves" ? d.is_leaf : true));

      const colHeads = cols.map((c, ci) => `
        <th data-col="${ci}">
          <button type="button" class="mx-col-btn" data-inspect="${esc(c.id)}" title="${esc(c.id)}">
            <span class="mc-code">${esc(shortAlias(c) || humanLabel(c.label).slice(0, 10))}</span>
            <span class="mc-sub">${esc(humanLabel(c.label))}</span>
          </button>
        </th>`).join("");

      const bodyRows = rows.map((r, ri) => {
        const linkedCount = cols.reduce((acc, c) => {
          const hit = isCaFr ? ((c.direct_needs || []).includes(r.id) || (c.inherited_needs || []).includes(r.id)) : (r.realizes || []).includes(c.id);
          return acc + (hit ? 1 : 0);
        }, 0);
        if (state.mxRowFilter === "coupled" && linkedCount < 2) return "";
        const tds = cols.map((c, ci) => {
          const direct = isCaFr ? (c.direct_needs || []).includes(r.id) : (r.realizes || []).includes(c.id);
          const inherited = isCaFr && !direct && (c.inherited_needs || []).includes(r.id);
          const cls = direct ? "code-D" : (inherited ? "code-X" : "code-0");
          const sym = direct ? "X" : (inherited ? "i" : "");
          return `<td class="mx-cell" data-r="${ri}" data-c="${ci}"><button type="button" class="mx-btn ${cls}" data-inspect="${esc(c.id)}" title="${esc(r.id)} → ${esc(c.id)}">${sym}</button></td>`;
        }).join("");
        return `
          <tr data-row="${ri}">
            <th>
              <button type="button" class="mx-row-btn" data-inspect="${esc(r.id)}">
                <span class="mr-code">${esc(humanLabel(r.label))}</span>
                <span class="mr-sub">${esc(isCaFr ? r.statement : `${r.realizes.length} realized DPs`)}</span>
              </button>
            </th>
            ${tds}
          </tr>`;
      }).join("");

      return `
        <div class="section-head">
          <div>
            <div class="section-kicker">Axiomatic Design Matrix Workbench</div>
            <h1>Design Matrix</h1>
            <p>${isCaFr ? "Customer Needs (CA) mapped to Functional Requirements (FR). Direct links show X; inherited links show i." : "Logical Modules mapped to their realized Design Parameters (DP)."}</p>
          </div>
        </div>
        <div class="mx-controls-card">
          <div class="mx-filter-row">
            <div class="ctrl-group"><label for="mx-mode-sel">Matrix Mode:</label>
              <select class="select" id="mx-mode-sel">
                <option value="fr_dp">FR / DP (Independence)</option>
                <option value="ca_fr" ${isCaFr ? "selected" : ""}>CA / FR (Needs → Requirements)</option>
                <option value="dp_mod" ${!isCaFr ? "selected" : ""}>Module / DP (Realization)</option>
              </select>
            </div>
            <div class="ctrl-group"><label for="mx-depth-sel">Column Scope:</label>
              <select class="select" id="mx-depth-sel">
                <option value="direct" ${state.mxDepth === "direct" ? "selected" : ""}>Level 1 / All selected</option>
                <option value="leaves" ${state.mxDepth === "leaves" ? "selected" : ""}>${`Leaves only (${isCaFr ? DATA.leaf_fr_ids.length : DATA.leaf_dp_ids.length})`}</option>
              </select>
            </div>
            <button type="button" class="chip" aria-pressed="${state.mxCompact}" id="mx-toggle-compact">Compact</button>
          </div>
        </div>
        <div class="mx-wrap">
          <table class="mx-table ${state.mxCompact || cols.length > 16 ? "compact" : ""}" id="mx-table">
            <thead><tr><th class="corner">${isCaFr ? "Need \\ FR" : "Module \\ DP"}</th>${colHeads}</tr></thead>
            <tbody>${bodyRows}</tbody>
          </table>
        </div>
      `;
    }

    // Standard FR / DP Independence Matrix
    const effectiveScope = state.mxDepth === "leaves" ? "master" : state.mxScope;
    const m = matrixOf(s, effectiveScope) || matrixOf(s, s.matrix_order[0]) || s.master;
    if (!m) return emptyView("Design Matrix", "This design has no FR and DP matrix to show.");
    const compact = state.mxCompact || m.ordered_dps.length >= 16;

    const impactSet = new Set();
    if (state.mxImpactDp && s.impacts[state.mxImpactDp]) {
      for (const fid of s.impacts[state.mxImpactDp].affected_frs) impactSet.add(fid);
    }

    let cycleHtml = "";
    if (m.has_known_cycle) {
      const cycDps = m.cycles[0];
      const cp = DATA.couplings.find((c) => c.scope === m.scope);
      cycleHtml = `
        <div class="cycle-banner">
          <div>
            <h3>Residual Coupling Cycle Detected (${cycDps.length} controls)</h3>
            <p>${cycDps.map((d) => erefBtn(d)).join(" ↔ ")} form a mutual influence cycle. Visible even while ${m.unknown_count} cells remain unknown.</p>
          </div>
          ${cp ? `<button type="button" class="btn sm primary" data-inspect="${esc(cp.id)}">Inspect coupling record</button>` : ""}
        </div>`;
    }

    let seqHtml = "";
    if (effectiveScope !== "master" && m.ordered_dps.length > 1) {
      const cycSet = new Set((m.cycles || []).flat());
      const parts = [];
      let i = 0;
      while (i < m.ordered_dps.length) {
        if (cycSet.has(m.ordered_dps[i])) {
          const grp = [];
          while (i < m.ordered_dps.length && cycSet.has(m.ordered_dps[i])) { grp.push(erefBtn(m.ordered_dps[i], { short: true })); i++; }
          parts.push(`<span class="seq-cycle-group">${grp.join(" ↔ ")}</span>`);
        } else { parts.push(erefBtn(m.ordered_dps[i], { short: true })); i++; }
      }
      seqHtml = `<div class="seq-strip"><span class="mono" style="font-size:10.5px;text-transform:uppercase;color:var(--ink-muted);font-weight:600;margin-right:4px">${m.classification === "uncoupled" ? "Independent (any order)" : "Triangular Order"}${m.junction_provisional ? " (provisional)" : ""}:</span>${parts.join(m.classification === "uncoupled" ? `<span>·</span>` : `<span>→</span>`)}</div>`;
    }

    const colHeaders = m.ordered_dps.map((did, ci) => {
      const dp = BY_ID[did];
      const isSrc = state.mxImpactDp === did;
      return `
        <th data-col="${ci}" class="${isSrc ? "impact-src" : ""}">
          <button type="button" class="mx-col-btn" data-mx-dp="${esc(did)}" title="Click to highlight blast radius & inspect ${esc(did)}">
            <span class="mc-code">${esc(shortAlias(dp) || humanLabel(dp.label).slice(0, 10))}</span>
            <span class="mc-sub">${esc(humanLabel(dp.label))}</span>
          </button>
        </th>`;
    }).join("");

    const bodyRows = m.ordered_frs.map((fid, ri) => {
      const rowCodes = m.grid[ri];
      const hasOff = rowCodes.some((c) => c === "X" || c === "C");
      const hasUnk = rowCodes.some((c) => c === "?");
      if (state.mxRowFilter === "coupled" && !hasOff) return "";
      if (state.mxRowFilter === "unknown" && !hasUnk) return "";
      if (state.mxRowFilter === "uncoupled" && (hasOff || hasUnk)) return "";

      const fr = BY_ID[fid];
      const isHit = impactSet.has(fid);
      const tds = rowCodes.map((code, ci) => {
        const did = m.ordered_dps[ci];
        const clsCode = code === "?" ? "U" : code;
        const sym = code === "D" ? "X" : (code === "C" ? "X" : (code === "0" ? "·" : code));
        return `<td class="mx-cell" data-r="${ri}" data-c="${ci}"><button type="button" class="mx-btn code-${clsCode}" data-cell-fr="${esc(fid)}" data-cell-dp="${esc(did)}" data-cell-code="${esc(code)}">${sym}</button></td>`;
      }).join("");
      return `
        <tr data-row="${ri}" class="${isHit ? "impact-hit" : ""}">
          <th>
            <button type="button" class="mx-row-btn" data-inspect="${esc(fid)}" title="${esc(fid)}: ${esc(fr.statement)}">
              <span class="mr-code">${esc(shortAlias(fr) || humanLabel(fr.label))}</span>
              <span class="mr-sub">${esc(humanLabel(fr.label))}</span>
            </button>
          </th>
          ${tds}
        </tr>`;
    }).join("");

    const tblCls = ["mx-table", compact ? "compact" : "", state.mxDisplay === "focus" ? "mode-focus" : "", state.mxDisplay === "unknown" ? "mode-unknown" : ""].filter(Boolean).join(" ");

    return `
      <div class="section-head">
        <div>
          <div class="section-kicker">Independence Axiom · Axiomatic Design Matrix</div>
          <h1>Design Matrix</h1>
          <p>Visualize relationships between Functional Requirements and Design Parameters. Hover any cell for instant mechanism/zero rationale; click to inspect.</p>
        </div>
        <div style="display:flex;gap:8px;align-items:center">${clsPill(m.classification, m.has_known_cycle)}${juncPill(m.junction, m.junction_provisional)}</div>
      </div>

      <div class="mx-controls-card">
        <div class="mx-filter-row">
          <div class="ctrl-group"><label for="mx-mode-sel">Matrix Mode:</label>
            <select class="select" id="mx-mode-sel">
              <option value="fr_dp" selected>FR / DP</option>
              <option value="ca_fr">CA / FR</option>
              <option value="dp_mod">Module / DP</option>
            </select>
          </div>
          <div class="ctrl-group"><label for="mx-scope-sel">Scope / Parent:</label>
            <select class="select" id="mx-scope-sel" ${state.mxDepth === "leaves" ? "disabled" : ""}>
              ${s.matrix_order.map((sid) => `<option value="${esc(sid)}" ${state.mxScope === sid ? "selected" : ""}>${esc(scopeDisplayName(sid))} (${s.matrices[sid].ordered_frs.length}×${s.matrices[sid].ordered_dps.length})</option>`).join("")}
            </select>
          </div>
          <div class="ctrl-group"><label for="mx-depth-sel">Depth Level:</label>
            <select class="select" id="mx-depth-sel">
              <option value="direct" ${state.mxDepth === "direct" ? "selected" : ""}>Direct children (Sibling scope)</option>
              <option value="leaves" ${state.mxDepth === "leaves" ? "selected" : ""}>${s.master ? `All sub-levels (Master ${s.master.ordered_frs.length}×${s.master.ordered_dps.length})` : "All sub-levels"}</option>
            </select>
          </div>
          <div class="ctrl-group"><label for="mx-rowfilter-sel">Filter Rows:</label>
            <select class="select" id="mx-rowfilter-sel">
              <option value="all" ${state.mxRowFilter === "all" ? "selected" : ""}>All Rows (${m.ordered_frs.length})</option>
              <option value="coupled" ${state.mxRowFilter === "coupled" ? "selected" : ""}>Off-diagonal / Coupled only</option>
              <option value="unknown" ${state.mxRowFilter === "unknown" ? "selected" : ""}>Contains Unknown (?)</option>
              <option value="uncoupled" ${state.mxRowFilter === "uncoupled" ? "selected" : ""}>Fully Diagonal only</option>
            </select>
          </div>
          <div class="ctrl-group" style="margin-left:auto">
            <select class="select" id="mx-impact-select" aria-label="Simulate DP change">
              <option value="">Simulate DP change…</option>
              ${m.ordered_dps.map((did) => `<option value="${esc(did)}" ${state.mxImpactDp === did ? "selected" : ""}>${esc(shortAlias(BY_ID[did]) || "")} ${esc(humanLabel(BY_ID[did].label))}</option>`).join("")}
            </select>
            ${state.mxImpactDp ? `<button type="button" class="btn sm" id="mx-clear-impact">Clear</button>` : ""}
          </div>
        </div>
        <div class="mx-filter-row" style="padding-top:10px;border-top:1px solid var(--border)">
          <span style="font-size:12px;font-weight:600;color:var(--ink-muted)">Highlight:</span>
          <button type="button" class="chip" aria-pressed="${state.mxDisplay === "symbols"}" data-mx-display="symbols">All cells</button>
          <button type="button" class="chip" aria-pressed="${state.mxDisplay === "focus"}" data-mx-display="focus">Focus X &amp; Cycles</button>
          <button type="button" class="chip" aria-pressed="${state.mxDisplay === "unknown"}" data-mx-display="unknown">Unknowns (${m.unknown_count})</button>
          <span class="toggle-switch" style="margin-left:auto">
            <span>Spacious</span>
            <button type="button" class="toggle-track" id="mx-toggle-compact" aria-pressed="${compact}" aria-label="Toggle compact matrix layout"><span class="toggle-knob"></span></button>
            <span>Compact</span>
          </span>
        </div>
      </div>

      ${cycleHtml}
      ${seqHtml}

      <div class="hover-ribbon" id="mx-ribbon" aria-live="polite">
        <span class="pill solid-dark" style="border-color:var(--on-ink-line)">Hover / Click a cell</span>
        <span class="hr-muted">Move over any matrix cell to preview its exact causal mechanism or zero justification inline.</span>
      </div>

      <div class="mx-wrap">
        <table class="${tblCls}" id="mx-table">
          <thead><tr><th class="corner">FR \\ DP</th>${colHeaders}</tr></thead>
          <tbody>${bodyRows || `<tr><td colspan="${m.ordered_dps.length + 1}" style="padding:20px;text-align:center;color:var(--ink-muted)">No rows match this row filter.</td></tr>`}</tbody>
        </table>
      </div>

      <div class="mx-legend-bar">
        <span class="pill ok">X Diagonal control (${m.ordered_frs.length})</span>
        <span class="pill warn">X Off-diagonal precedence (${m.off_diag_material_count})</span>
        <span class="pill solid-danger">X Coupling cycle (${m.grid.flat().filter((c) => c === "C").length})</span>
        <span class="pill">· Justified zero (${m.zero_count})</span>
        <span class="pill unk">? Unknown / undeclared (${m.unknown_count})</span>
      </div>
    `;
  }

  // -------------------------------------------------------------------------
  // VIEW 5: SYSTEMS ENGINEERING DIAGRAMS (EXACTLY 6 REQUESTED DIAGRAMS!)
  //   1. Module Junction Diagram
  //   2. Measures Tree
  //   3. Module Structure Diagram
  //   4. Requirements Traceability Matrix (RTM)
  //   5. Functional Decomposition Tree
  //   6. Requirement Diagram
  // -------------------------------------------------------------------------

  function buildJunctionDiagram() {
    const s = snap();
    const jStyle = {
      S: { fill: tok("--ok-bg"), stroke: tok("--ok-solid"), ink: tok("--ok-ink"), label: "S · Summation" },
      C: { fill: tok("--warn-bg"), stroke: tok("--warn-solid"), ink: tok("--warn-ink"), label: "C · Control" },
      F: { fill: tok("--danger-bg"), stroke: tok("--danger-solid"), ink: tok("--danger-ink"), label: "F · Feedback" },
    };

    function buildScopeNode(scopeId) {
      const m = s.matrices[scopeId];
      if (!m) return null;
      const js = jStyle[m.junction];
      const children = m.ordered_dps.map((did) => {
        const dp = BY_ID[did];
        if (s.matrices[did]) {
          // Composite branch -> recurse to its junction!
          return {
            inspectId: did,
            kicker: `${shortAlias(dp) || "DP"} · COMPOSITE`,
            title: humanLabel(dp.label),
            fill: tok("--accent-bg-soft"), stroke: tok("--accent-border"), ink: tok("--accent-ink-strong"), w: 210, h: 52,
            children: [buildScopeNode(did)],
          };
        }
        const mods = DP_TO_MODS.get(did) || [];
        if (mods.length) {
          return {
            inspectId: mods[0].id,
            kicker: `${shortAlias(dp) || "DP"} → MODULE`,
            title: humanLabel(mods[0].label),
            lines: [{ text: humanLabel(dp.label), color: tok("--ink-slate") }],
            fill: tok("--surface"), stroke: tok("--ink"), ink: tok("--ink"), w: 220, h: 58,
          };
        }
        return {
          inspectId: did,
          kicker: `${shortAlias(dp) || "DP"} · UNMAPPED LEAF`,
          kickerInk: tok("--warn-ink-mid"),
          title: humanLabel(dp.label),
          lines: [{ text: "No realization module declared", color: tok("--warn-ink-strong") }],
          fill: tok("--warn-bg-soft"), stroke: tok("--warn-solid"), dashed: true, ink: tok("--warn-ink"), w: 220, h: 58,
        };
      });

      return {
        inspectId: scopeId,
        shape: "circle",
        title: m.junction,
        subtitle: scopeId === DATA.design.id ? "Root" : humanLabel(BY_ID[scopeId]?.label),
        subtitle2: `${m.classification}${m.junction_provisional ? " · provisional" : ""}`,
        fill: js.fill, stroke: js.stroke, strokeWidth: 2.2, ink: js.ink,
        w: 220, h: 58,
        children,
      };
    }

    const root = buildScopeNode(DATA.design.id) || { title: "No matrix scope", fill: tok("--surface-subtle"), stroke: tok("--edge"), ink: tok("--ink-secondary"), w: 220, h: 52, children: [] };
    return layoutTree(root, { orient: state.seOrient, nodeW: 220, nodeH: 58, gapX: 60, gapY: 16 });
  }

  // One root for several root FRs: a synthetic node that carries the design title.
  function branchRoot(rootFrs, walk) {
    if (rootFrs.length === 1) return walk(rootFrs[0]);
    const kids = rootFrs.map(walk).filter(Boolean);
    return { title: brand().title, kicker: kids.length ? `${kids.length} ROOT FRS` : "NO REQUIREMENTS", fill: tok("--ink"), stroke: tok("--ink"), ink: tok("--on-ink"), kickerInk: tok("--on-ink-muted"), w: 240, h: 52, children: kids };
  }

  // FRs paired with the DPs of the first known cycle of the first matrix that has one.
  function cycleFrs(s) {
    for (const sid of scopeIds(s)) {
      const m = matrixOf(s, sid);
      if (!m.has_known_cycle || !m.cycles.length) continue;
      const out = [];
      for (const did of m.cycles[0]) {
        const dp = BY_ID[did];
        const fid = dp && (dp.controls || []).find((f) => m.ordered_frs.includes(f));
        if (fid && !out.includes(BY_ID[fid])) out.push(BY_ID[fid]);
      }
      return out;
    }
    return [];
  }

  // Focus presets of the requirement diagram: the cycle (only if one exists), one per top-level branch, one single FR.
  function reqPresets(s) {
    const out = [];
    const cyc = cycleFrs(s);
    if (cyc.length) out.push({ key: "cycle", label: `Coupled cycle (${cyc.length} FRs)`, frs: cyc });
    for (const b of DATA.nav.branches) {
      const fr = BY_ID[b.fr];
      if (!fr) continue;
      const frs = (b.frs || []).map((id) => BY_ID[id]).filter(Boolean);
      out.push({ key: `branch:${b.fr}`, label: `${shortAlias(fr) ? shortAlias(fr) + " " : ""}${humanLabel(fr.label)} (${frs.length} FRs)`, frs });
    }
    const one = BY_ID[state.seReqSingleId] || BY_ID[DATA.nav.default_single_fr] || DATA.frs[0];
    if (one) out.push({ key: "single", label: "Single FR focus…", frs: [one] });
    return out;
  }
  function activePreset() {
    const presets = reqPresets(snap());
    return presets.find((p) => p.key === state.seReqFocus) || presets[0] || null;
  }

  function buildMeasuresTree() {
    const s = snap();
    const verifiedSet = new Set(s.verified_criteria);

    function walkFr(f) {
      const dp = selectedDpOf(f.id);
      const childFrs = dp ? (FR_CHILDREN_BY_PARENT.get(dp.id) || []) : [];
      const crits = (f.criteria || []).filter((c) => !state.seMeasuresOnlyUncov || !verifiedSet.has(c.id));
      const critNodes = crits.map((c) => {
        const scs = CRIT_TO_SCENARIOS.get(c.id) || [];
        const ok = verifiedSet.has(c.id);
        return {
          inspectId: c.id,
          kicker: ok ? `${c.predicate ? "MEASURABLE" : "QUALITATIVE"} · ${scs.length} SCENARIO${scs.length !== 1 ? "S" : ""}` : "UNVERIFIED · 0 SCENARIOS",
          kickerInk: ok ? tok("--ok-ink-mid") : tok("--danger-ink-mid"),
          title: humanLabel(c.label),
          lines: [{ text: c.statement || "" }],
          fill: ok ? tok("--ok-bg-soft") : tok("--danger-bg-soft"),
          stroke: ok ? tok("--ok-border") : tok("--danger-solid"),
          strokeWidth: ok ? 1.3 : 2,
          ink: ok ? tok("--ok-ink") : tok("--danger-ink"),
          w: 270, h: 62,
        };
      });
      const subNodes = childFrs.map(walkFr).filter(Boolean);
      const kids = [...critNodes, ...subNodes];
      if (state.seMeasuresOnlyUncov && !kids.length) return null;
      return {
        inspectId: f.id,
        kicker: `${shortAlias(f) || "FR"} · ${(f.criteria || []).length} measure${(f.criteria || []).length !== 1 ? "s" : ""}`,
        title: humanLabel(f.label),
        fill: tok("--accent-bg-soft"), stroke: tok("--accent-border"), ink: tok("--accent-ink-strong"), w: 230, h: 50,
        children: kids,
      };
    }
    const built = branchRoot(FR_CHILDREN_BY_PARENT.get(DATA.design.id) || [], walkFr) || { title: "No uncovered measures", fill: tok("--ok-bg-soft"), stroke: tok("--ok-border"), ink: tok("--ok-ink"), w: 240, h: 52, children: [] };
    return layoutTree(built, { orient: state.seOrient, nodeW: 270, nodeH: 62, gapX: 54, gapY: 14 });
  }

  function buildModuleStructureSvg() {
    // Layered Module Structure & State Ownership diagram: a module sits one layer right of its deepest dependency.
    const mods = DATA.modules;
    if (!mods.length) {
      return { width: 420, height: 120, mainInner: `<text x="24" y="48" font-family="-apple-system,Segoe UI,sans-serif" font-size="13" fill="${tok("--ink-muted")}">This design declares no modules.</text>`, miniInner: "" };
    }
    const byId = new Map(mods.map((m) => [m.id, m]));
    const layerOf = new Map();
    const visiting = new Set();
    const layerFor = (m) => {
      if (layerOf.has(m.id)) return layerOf.get(m.id);
      if (visiting.has(m.id)) return 0;
      visiting.add(m.id);
      let l = 0;
      for (const dep of m.dependencies || []) {
        const d = byId.get(dep);
        if (d) l = Math.max(l, layerFor(d) + 1);
      }
      visiting.delete(m.id);
      layerOf.set(m.id, l);
      return l;
    };
    mods.forEach(layerFor);
    const layers = Array.from({ length: Math.max(...mods.map((m) => layerOf.get(m.id))) + 1 }, () => []);
    for (const m of mods) layers[layerOf.get(m.id)].push(m);

    // Frames: parallel step groups of each flow, flows that share no module with another flow, and composite modules.
    const frames = [];
    const flowMods = DATA.flows.map((fl) => [...new Set((fl.steps || []).flat().filter((id) => byId.has(id)))]);
    DATA.flows.forEach((fl, fi) => {
      for (const step of fl.steps || []) {
        if (!Array.isArray(step)) continue;
        const members = step.filter((id) => byId.has(id));
        if (members.length > 1) frames.push({ kind: "flow", members, title: `S · SUMMATION (${members.length} INDEPENDENT STEPS)` });
      }
      const mine = flowMods[fi];
      if (DATA.flows.length > 1 && mine.length && mine.every((id) => !flowMods.some((o, oi) => oi !== fi && o.includes(id)))) {
        frames.push({ kind: "independent", members: mine, title: `INDEPENDENT FLOW (${fl.label})` });
      }
    });
    for (const m of mods) {
      const members = (m.contains || []).filter((id) => byId.has(id));
      if (members.length) frames.push({ kind: "composite", members, title: `COMPOSITE · ${humanLabel(m.label)}` });
    }
    frames.forEach((f, i) => { f.ord = i; });
    // The run of a frame: its members as one adjacent stretch of one layer, or null.
    const runOf = (fr) => {
      const ls = new Set(fr.members.map((id) => layerOf.get(id)));
      if (ls.size !== 1) return null;
      const layer = [...ls][0];
      const idx = fr.members.map((id) => layers[layer].findIndex((x) => x.id === id)).sort((a, b) => a - b);
      return idx[idx.length - 1] - idx[0] === idx.length - 1 ? { layer, from: idx[0], to: idx[idx.length - 1] } : null;
    };
    // Larger frames first. A frame pulls its members together inside their layer, but never inside a bigger frame
    // and never at the cost of a frame accepted before it.
    const accepted = [];
    for (const fr of [...frames].sort((a, b) => b.members.length - a.members.length || a.ord - b.ord)) {
      const ls = new Set(fr.members.map((id) => layerOf.get(id)));
      if (ls.size !== 1) continue;
      const list = layers[[...ls][0]];
      const before = list.slice();
      if (!runOf(fr)) {
        if (accepted.some((a) => fr.members.every((id) => a.members.includes(id)))) continue;
        const set = new Set(fr.members);
        const first = Math.min(...fr.members.map((id) => list.findIndex((x) => x.id === id)));
        const rest = list.filter((x) => !set.has(x.id));
        rest.splice(first, 0, ...list.filter((x) => set.has(x.id)));
        list.splice(0, list.length, ...rest);
      }
      if (accepted.every((a) => runOf(a))) accepted.push(fr); else list.splice(0, list.length, ...before);
    }
    const drawn = accepted.map((fr) => ({ ...fr, ...runOf(fr) })).sort((a, b) => a.ord - b.ord);

    const BOX_H = 74, ROW_GAP = 12;
    const widthOf = (m) => ((m.realizes || []).length <= 1 ? 196 : 236);
    const titleW = (f) => Math.ceil(f.title.length * 6.4) + 24;
    const colX = [], colW = [];
    let cx0 = 24;
    layers.forEach((list, li) => {
      colX[li] = cx0;
      colW[li] = Math.max(...list.map(widthOf), ...drawn.filter((f) => f.layer === li).map((f) => titleW(f) - 24));
      cx0 += colW[li] + 70;
    });
    const pos = {};
    let bottom = 0;
    layers.forEach((list, li) => {
      let y = 24;
      list.forEach((m, i) => {
        y += drawn.filter((f) => f.layer === li && f.from === i).length * 28;
        pos[m.id] = { x: colX[li], y, w: widthOf(m), h: BOX_H };
        y += BOX_H + ROW_GAP + drawn.filter((f) => f.layer === li && f.to === i).length * 14;
      });
      bottom = Math.max(bottom, y);
    });
    const width = cx0 - 70 + 24;
    const height = bottom + 12;

    // A frame that holds smaller frames at its start or end needs room around them.
    const isInner = (g, f) => g !== f && g.layer === f.layer && (g.members.length < f.members.length || (g.members.length === f.members.length && g.ord > f.ord));
    const frameSvg = drawn.map((f) => {
      const first = pos[layers[f.layer][f.from].id], last = pos[layers[f.layer][f.to].id];
      const innerTop = drawn.filter((g) => isInner(g, f) && g.from === f.from).length;
      const innerBottom = drawn.filter((g) => isInner(g, f) && g.to === f.to).length;
      const fx = colX[f.layer] - 12, fy = first.y - 26 - innerTop * 28, fw = colW[f.layer] + 24, fh = last.y + last.h + 12 + innerBottom * 14 - fy;
      const blue = f.kind === "flow";
      return `
        <rect x="${fx}" y="${fy}" width="${fw}" height="${fh}" rx="12" fill="${blue ? tok("--accent-bg-soft") : tok("--ok-bg-soft")}" stroke="${blue ? tok("--accent-border") : tok("--ok-border")}" stroke-dasharray="6 4"/>
        <text x="${fx + 12}" y="${fy + 17}" font-family="ui-monospace,Menlo,monospace" font-size="10.5" font-weight="700" fill="${blue ? tok("--accent-ink") : tok("--ok-ink")}">${esc(f.title)}</text>`;
    }).join("");

    const edges = [];
    for (const mod of mods) {
      for (const dep of mod.dependencies || []) {
        const a = pos[dep], b = pos[mod.id];
        if (!a || !b) continue;
        const x1 = a.x + a.w, y1 = a.y + a.h / 2;
        const x2 = b.x - 4, y2 = b.y + b.h / 2;
        const cx = (x1 + x2) / 2;
        edges.push(`<path d="M ${x1} ${y1} C ${cx} ${y1}, ${cx} ${y2}, ${x2} ${y2}" fill="none" stroke="${tok("--edge")}" stroke-width="1.6" marker-end="url(#cv-arr)"/>`);
      }
    }
    const nodes = mods.map((mod) => {
      const p = pos[mod.id];
      const hasGap = !("owns_state" in mod);
      const statesStr = hasGap ? "owns_state omitted" : ((mod.owns_state || []).map((s) => s.replace("state.", "")).join(", ") || "stateless");
      return `
        <g style="cursor:pointer" data-inspect="${esc(mod.id)}" data-node-id="${esc(mod.id)}" data-cx="${p.x + p.w / 2}" data-cy="${p.y + p.h / 2}">
          <rect x="${p.x}" y="${p.y}" width="${p.w}" height="${p.h}" rx="8" fill="${tok("--surface")}" stroke="${hasGap ? tok("--warn-solid") : tok("--ink")}" stroke-width="${hasGap ? 2 : 1.5}"/>
          <rect x="${p.x}" y="${p.y}" width="${p.w}" height="24" rx="8" fill="${hasGap ? tok("--warn-bg") : tok("--surface-subtle")}"/>
          <line x1="${p.x}" y1="${p.y + 24}" x2="${p.x + p.w}" y2="${p.y + 24}" stroke="${hasGap ? tok("--warn-border") : tok("--border")}"/>
          <text x="${p.x + 10}" y="${p.y + 16}" font-family="-apple-system,Segoe UI,sans-serif" font-size="12" font-weight="700" fill="${tok("--ink")}">${esc(trunc(humanLabel(mod.label), Math.floor((p.w - 18) / 7)))}</text>
          <text x="${p.x + 10}" y="${p.y + 41}" font-family="ui-monospace,Menlo,monospace" font-size="10.5" fill="${tok("--ink-secondary")}">Realizes: ${mod.realizes.length} DP${mod.realizes.length !== 1 ? "s" : ""} · ${(mod.invariants || []).length} inv</text>
          <text x="${p.x + 10}" y="${p.y + 57}" font-family="ui-monospace,Menlo,monospace" font-size="10.5" fill="${hasGap ? tok("--warn-ink-mid") : tok("--accent-ink")}">State: ${esc(trunc(statesStr, 26))}</text>
        </g>`;
    }).join("");

    const miniNodes = mods.map((mod) => {
      const p = pos[mod.id];
      return `<rect x="${p.x}" y="${p.y}" width="${p.w}" height="${p.h}" rx="4" fill="${tok("--accent-bg-soft")}" stroke="${tok("--accent-border")}" stroke-width="2"/>`;
    }).join("");

    return { width, height, mainInner: frameSvg + edges.join("") + nodes, miniInner: miniNodes };
  }

  function buildFunctionalDecompTree() {
    const s = snap();
    const cycleSet = cycleDpSet(s);
    const walk = (f) => {
      const dp = selectedDpOf(f.id);
      const kids = dp ? (FR_CHILDREN_BY_PARENT.get(dp.id) || []) : [];
      const inCyc = dp && cycleSet.has(dp.id);
      return {
        inspectId: f.id,
        kicker: `${shortAlias(f) || "FR"} · ${f.is_leaf ? "LEAF" : kids.length + " CHILDREN"}`,
        kickerInk: inCyc ? tok("--danger-ink-mid") : tok("--accent-ink"),
        title: humanLabel(f.label),
        lines: [{ text: f.statement }],
        fill: inCyc ? tok("--danger-bg-soft") : (f.is_leaf ? tok("--surface") : tok("--accent-bg-soft")),
        stroke: inCyc ? tok("--danger-solid") : (f.is_leaf ? tok("--edge") : tok("--accent-solid")),
        strokeWidth: inCyc ? 2 : 1.4,
        ink: tok("--ink"),
        w: 256, h: 66,
        children: kids.map(walk),
      };
    };
    const rootFr = branchRoot(FR_CHILDREN_BY_PARENT.get(DATA.design.id) || [], walk);
    return layoutTree(rootFr, { orient: state.seOrient, nodeW: 256, nodeH: 66, gapX: 54, gapY: 14 });
  }

  function buildRequirementDiagramSvg() {
    // SysML-style Requirement Diagram: Needs («deriveReqt») -> FRs («requirement») <- DPs («satisfy») & Scenarios («verify») & Constraints («bound»)
    const preset = activePreset();
    const targetFrs = preset ? preset.frs : [];
    const focusKey = preset ? preset.key : "";

    // Collect distinct linked entities across 4 vertical swimlanes:
    // Col 0: Needs & Constraints | Col 1: «requirement» FRs | Col 2: «satisfy» DPs | Col 3: «verify» Scenarios
    const needsSet = new Map(), dpsSet = new Map(), scsSet = new Map();
    const links = [];
    for (const f of targetFrs) {
      const fNeeds = (f.direct_needs || []).length ? f.direct_needs : (f.inherited_needs || []);
      for (const nid of fNeeds) { needsSet.set(nid, BY_ID[nid]); links.push({ from: nid, to: f.id, stereo: "«deriveReqt»", color: tok("--indigo-solid") }); }
      const dp = selectedDpOf(f.id);
      if (dp) { dpsSet.set(dp.id, dp); links.push({ from: dp.id, to: f.id, stereo: "«satisfy»", color: tok("--ok-solid") }); }
      const scs = (FR_TO_SCENARIOS.get(f.id) || []).slice(0, focusKey === "single" ? 12 : 2);
      for (const sc of scs) { scsSet.set(sc.id, sc); links.push({ from: sc.id, to: f.id, stereo: "«verify»", color: tok("--warn-solid") }); }
    }

    const colData = [
      { x: 24, title: "NEEDS (ORIGIN)", w: 230, items: [...needsSet.values()], fill: tok("--indigo-bg"), stroke: tok("--indigo-border"), ink: tok("--indigo-ink"), stereo: "«need»" },
      { x: 320, title: "REQUIREMENTS", w: 260, items: targetFrs, fill: tok("--accent-bg-soft"), stroke: tok("--accent-solid"), ink: tok("--accent-ink-strong"), stereo: "«requirement»" },
      { x: 650, title: "DESIGN PARAMETERS", w: 240, items: [...dpsSet.values()], fill: tok("--ok-bg-soft"), stroke: tok("--ok-solid"), ink: tok("--ok-ink"), stereo: "«satisfy · DP»" },
      { x: 960, title: "VERIFYING SCENARIOS", w: 230, items: [...scsSet.values()], fill: tok("--warn-bg-soft"), stroke: tok("--warn-solid"), ink: tok("--warn-ink"), stereo: "«testCase»" },
    ];

    const pos = new Map();
    let maxY = 240;
    const colHeaders = colData.map((c) => `<text x="${c.x}" y="24" font-family="ui-monospace,Menlo,monospace" font-size="11" font-weight="700" fill="${tok("--ink-muted")}">${c.title} (${c.items.length})</text>`).join("");
    const nodeSvgs = [];
    const miniSvgs = [];
    for (const col of colData) {
      let y = 42;
      for (const it of col.items) {
        const h = 64;
        pos.set(it.id, { x: col.x, y, w: col.w, h });
        const al = shortAlias(it);
        const sub = it.statement || it.responsibility || it.description || "";
        nodeSvgs.push(`
          <g style="cursor:pointer" data-inspect="${esc(it.id)}" data-node-id="${esc(it.id)}" data-cx="${col.x + col.w / 2}" data-cy="${y + h / 2}">
            <rect x="${col.x}" y="${y}" width="${col.w}" height="${h}" rx="7" fill="${col.fill}" stroke="${col.stroke}" stroke-width="1.5"/>
            <text x="${col.x + 10}" y="${y + 15}" font-family="ui-monospace,Menlo,monospace" font-size="9.5" font-weight="600" fill="${col.ink}">${esc(col.stereo)}${al ? " · " + esc(al) : ""}</text>
            <text x="${col.x + 10}" y="${y + 32}" font-family="-apple-system,Segoe UI,sans-serif" font-size="12" font-weight="700" fill="${tok("--ink")}">${esc(trunc(humanLabel(it.label), 30))}</text>
            <text x="${col.x + 10}" y="${y + 49}" font-family="-apple-system,Segoe UI,sans-serif" font-size="10.5" fill="${tok("--ink-tertiary")}">${esc(trunc(sub, 36))}</text>
          </g>`);
        miniSvgs.push(`<rect x="${col.x}" y="${y}" width="${col.w}" height="${h}" rx="3" fill="${col.fill}" stroke="${col.stroke}" stroke-width="2"/>`);
        y += h + 14;
      }
      if (y + 30 > maxY) maxY = y + 30;
    }

    const edgeSvgs = links.map((lk) => {
      const a = pos.get(lk.from), b = pos.get(lk.to);
      if (!a || !b) return "";
      const leftToRight = a.x < b.x;
      const x1 = leftToRight ? a.x + a.w : a.x;
      const y1 = a.y + a.h / 2;
      const x2 = leftToRight ? b.x - 4 : b.x + b.w + 4;
      const y2 = b.y + b.h / 2;
      const cx = (x1 + x2) / 2;
      return `<path d="M ${x1} ${y1} C ${cx} ${y1}, ${cx} ${y2}, ${x2} ${y2}" fill="none" stroke="${lk.color}" stroke-width="1.4" stroke-dasharray="5 3" opacity="0.82" marker-end="url(#cv-arr)"/>`;
    }).join("");

    return { width: 1220, height: maxY, mainInner: colHeaders + edgeSvgs + nodeSvgs.join(""), miniInner: miniSvgs.join("") };
  }

  function renderRtmTable() {
    const s = snap();
    const verifiedSet = new Set(s.verified_criteria);
    const cycleSet = cycleDpSet(s);
    const q = state.rtmQuery.trim().toLowerCase();

    const allRows = DATA.leaf_fr_ids.map((fid) => {
      const f = BY_ID[fid];
      const dp = selectedDpOf(fid);
      const cap = capabilityOf(fid);
      const needs = (f.direct_needs || []).length ? f.direct_needs : (f.inherited_needs || []);
      const mods = dp ? (DP_TO_MODS.get(dp.id) || []) : [];
      const crits = f.criteria || [];
      const uncov = crits.filter((c) => !verifiedSet.has(c.id));
      const scs = FR_TO_SCENARIOS.get(fid) || [];
      const inCyc = dp && cycleSet.has(dp.id);
      const dec = FR_TO_DECISION.get(fid);
      return { f, dp, cap, needs, mods, crits, uncov, scs, inCyc, dec };
    });
    const rows = allRows.filter((r) => {
      if (state.rtmFilter === "nomod" && r.mods.length) return false;
      if (state.rtmFilter === "scgap" && !r.uncov.length) return false;
      if (state.rtmFilter === "cycle" && !r.inCyc) return false;
      if (state.rtmFilter === "decision" && !r.dec) return false;
      if (q) {
        const hay = `${r.f.id} ${r.f.alias || ""} ${r.f.statement} ${r.dp?.id || ""} ${r.mods.map((m) => m.id).join(" ")} ${r.needs.join(" ")}`.toLowerCase();
        if (!hay.includes(q)) return false;
      }
      return true;
    });

    return `
      <div class="toolbar">
        <input type="search" class="input" id="rtm-search" placeholder="Search leaf FR, DP, need, module…" value="${esc(state.rtmQuery)}">
        <button type="button" class="chip" aria-pressed="${state.rtmFilter === "all"}" data-rtm-filter="all">All leaves (${DATA.leaf_fr_ids.length})</button>
        <button type="button" class="chip" aria-pressed="${state.rtmFilter === "scgap"}" data-rtm-filter="scgap"><span class="dot danger"></span>Uncovered Criteria (${allRows.filter((r) => r.uncov.length).length})</button>
        <button type="button" class="chip" aria-pressed="${state.rtmFilter === "nomod"}" data-rtm-filter="nomod"><span class="dot warn"></span>No Module (${allRows.filter((r) => !r.mods.length).length})</button>
        <button type="button" class="chip" aria-pressed="${state.rtmFilter === "cycle"}" data-rtm-filter="cycle"><span class="dot danger"></span>In Cycle (${allRows.filter((r) => r.inCyc).length})</button>
        <button type="button" class="chip" aria-pressed="${state.rtmFilter === "decision"}" data-rtm-filter="decision">Has Decision</button>
        <button type="button" class="btn sm" id="rtm-export-csv" style="margin-left:auto">Export CSV</button>
      </div>
      <div class="rtm-wrap">
        <table class="rtm-table">
          <thead>
            <tr>
              <th>Need</th>
              <th>Capability (L1)</th>
              <th>Leaf Requirement (FR)</th>
              <th>Criteria</th>
              <th>Design Parameter (DP)</th>
              <th>Module &amp; State</th>
              <th>Verifying Scenarios</th>
            </tr>
          </thead>
          <tbody>
            ${rows.map((r) => `
              <tr>
                <td><div class="d-pills">${r.needs.map((n) => erefBtn(n, { short: true })).join("") || `<span class="gap-dash">No need</span>`}</div></td>
                <td>${r.cap && r.cap.id !== r.f.id ? erefBtn(r.cap.id, { short: true }) : `<span style="font-size:11.5px;color:var(--ink-muted)">Same as leaf</span>`}</td>
                <td>
                  <div style="margin-bottom:3px">${erefBtn(r.f.id)} ${r.inCyc ? `<span class="pill solid-danger" style="font-size:10px;padding:1px 5px">Cycle</span>` : ""}</div>
                  <div style="font-size:12px;color:var(--ink-secondary);max-width:260px">${fmtText(r.f.statement)}</div>
                </td>
                <td>
                  <div class="d-pills">${r.crits.map((c) => {
                    const ok = verifiedSet.has(c.id);
                    return `<button type="button" class="eref" style="${!ok ? "border-color:var(--danger-solid);background:var(--danger-bg-soft);color:var(--danger-ink)" : ""}" data-inspect="${esc(c.id)}">${esc(humanLabel(c.label))}</button>`;
                  }).join("")}</div>
                </td>
                <td>${r.dp ? erefBtn(r.dp.id) : `<span class="gap-dash">Uncontrolled</span>`}</td>
                <td>
                  ${r.mods.length
                    ? `<div class="d-pills">${r.mods.map((m) => erefBtn(m.id)).join("")}${(r.dp?.owns_state || []).map((st) => `<button type="button" class="pill accent mono" style="font-size:10.5px" data-inspect="${esc(st)}">${esc(st.replace("state.", ""))}</button>`).join("")}</div>`
                    : `<span class="gap-dash">No module</span>`}
                </td>
                <td>
                  ${r.scs.length
                    ? `<div class="d-pills">${r.scs.slice(0, 3).map((sc) => erefBtn(sc.id, { short: true })).join("")}${r.scs.length > 3 ? `<button type="button" class="pill" data-inspect="${esc(r.f.id)}">+${r.scs.length - 3}</button>` : ""}</div>`
                    : `<span class="gap-dash">No scenario</span>`}
                </td>
              </tr>`).join("") || `<tr><td colspan="7" style="text-align:center;padding:24px;color:var(--ink-muted)">No rows match this filter.</td></tr>`}
          </tbody>
        </table>
      </div>
    `;
  }

  const SE_TABS = [
    { id: "junction", label: "Module Junction" },
    { id: "measures", label: "Measures Tree" },
    { id: "modstruct", label: "Module Structure" },
    { id: "rtm", label: "Traceability Matrix (RTM)" },
    { id: "fdecomp", label: "Functional Decomposition" },
    { id: "reqdiag", label: "Requirement Diagram" },
  ];
  const BOARD_COLS = ["ca", "con", "fr", "dp", "pv"];

  function renderSeDiagrams() {
    const seTabs = SE_TABS;

    const tabsHtml = `
      <div class="seg-tabs" role="tablist" aria-label="Systems Engineering Diagrams">
        ${seTabs.map((t) => `<button type="button" role="tab" aria-selected="${state.seTab === t.id}" data-se-tab="${t.id}">${esc(t.label)}</button>`).join("")}
      </div>`;

    let bodyHtml = "";
    if (state.seTab === "rtm") {
      bodyHtml = renderRtmTable();
    } else {
      let svgContent, title, subtitle, toolbarExtra = "", exportName = "se-diagram.png";
      if (state.seTab === "junction") {
        const lay = buildJunctionDiagram();
        svgContent = renderTreeSvgMarkup(lay, null);
        title = "Module Junction Diagram (Derived S / C / F Composition)";
        subtitle = "Derived from matrix classifications: S (Summation) = independent, C (Control) = ordered precedence, F (Feedback) = residual cycle. Dashed amber nodes are leaf DPs that no module realizes.";
        toolbarExtra = `<span class="ct-sep"></span><button type="button" class="ct-btn" id="se-toggle-orient">${state.seOrient === "H" ? "Horizontal" : "Vertical"}</button>`;
        exportName = "module-junction-diagram.png";
      } else if (state.seTab === "measures") {
        const lay = buildMeasuresTree();
        svgContent = renderTreeSvgMarkup(lay, null);
        title = `Measures Tree (${DATA.frs.reduce((a, f) => a + (f.criteria || []).length, 0)} Acceptance Criteria)`;
        subtitle = "All acceptance criteria attached to the requirement hierarchy. Green = verified by scenario(s); Crimson = unverified criterion gap.";
        toolbarExtra = `
          <span class="ct-sep"></span>
          <button type="button" class="ct-btn" id="se-toggle-orient">${state.seOrient === "H" ? "Horizontal" : "Vertical"}</button>
          <button type="button" class="ct-btn" id="se-measures-uncov" aria-pressed="${state.seMeasuresOnlyUncov}">${`Uncovered only (${DATA.frs.reduce((a, f) => a + (f.criteria || []).filter((c) => !snap().verified_criteria.includes(c.id)).length, 0)})`}</button>`;
        exportName = "measures-tree.png";
      } else if (state.seTab === "modstruct") {
        svgContent = buildModuleStructureSvg();
        title = `Module Structure Diagram (${DATA.modules.length} Modules · ${new Set(DATA.modules.flatMap((m) => m.owns_state || [])).size} Owned States)`;
        subtitle = "Module boundaries, state ownership, dependency edges, and the independent step groups of each flow.";
        exportName = "module-structure-diagram.png";
      } else if (state.seTab === "fdecomp") {
        const lay = buildFunctionalDecompTree();
        svgContent = renderTreeSvgMarkup(lay, null);
        title = `Functional Decomposition Tree (${DATA.frs.length} FRs · ${DATA.leaf_fr_ids.length} Leaves)`;
        subtitle = "Pure FR decomposition from the root FRs down to the leaves. A red border marks FRs in a coupling cycle.";
        toolbarExtra = `<span class="ct-sep"></span><button type="button" class="ct-btn" id="se-toggle-orient">${state.seOrient === "H" ? "Horizontal" : "Vertical"}</button>`;
        exportName = "functional-decomposition-tree.png";
      } else if (state.seTab === "reqdiag") {
        svgContent = buildRequirementDiagramSvg();
        title = "Requirement Diagram (SysML «deriveReqt» / «satisfy» / «verify»)";
        subtitle = "Traceability graph linking originating Needs, Requirements, satisfying DPs, and verifying Scenarios. Pick a focus slice to keep relationships crisp.";
        const focusKeyNow = (activePreset() || {}).key;
        toolbarExtra = `
          <span class="ct-sep"></span>
          <select class="select" id="se-req-focus" style="padding:3px 7px;font-size:12px" aria-label="Requirement diagram scope">
            ${reqPresets(snap()).map((p) => `<option value="${esc(p.key)}" ${focusKeyNow === p.key ? "selected" : ""}>${esc(p.label)}</option>`).join("")}
          </select>
          ${focusKeyNow === "single" ? `<select class="select" id="se-req-single" style="padding:3px 7px;font-size:12px">${DATA.frs.map((f) => `<option value="${esc(f.id)}" ${(BY_ID[state.seReqSingleId] || BY_ID[DATA.nav.default_single_fr] || {}).id === f.id ? "selected" : ""}>${esc(shortAlias(f) || "")} ${esc(humanLabel(f.label))}</option>`).join("")}</select>` : ""}
        `;
        exportName = "requirement-diagram.png";
      }

      pendingCanvas = { width: svgContent.width, height: svgContent.height, focusId: null };
      bodyHtml = `<div class="tree-split canvas-only">${wrapInteractiveCanvas({ title, subtitle, toolbarExtra, svgContent, exportName })}</div>`;
    }

    return `
      <div class="section-head" style="margin-bottom:10px">
        <div>
          <div class="section-kicker">${`Systems Engineering · Curated ${SE_TABS.length}-Diagram Suite`}</div>
          <h1>Systems Engineering Diagrams</h1>
          <p>${`Focused interactive renderings of the ${SE_TABS.length} core SE views, derived from the model files (${DATA.files.length} files).`}</p>
        </div>
      </div>
      ${tabsHtml}
      ${bodyHtml}
    `;
  }

  // -------------------------------------------------------------------------
  // VIEW 6: DECISIONS STUDIO
  // -------------------------------------------------------------------------
  const basisOf = (c) => (c.information && c.information.basis) || "unknown";
  const feasCls = (f) => (f === "feasible" ? "ok" : (f === "infeasible" ? "danger" : "unk"));

  function renderDecisions() {
    const q = state.decQuery.trim().toLowerCase();
    const list = DATA.decisions.filter((dec) => {
      if (state.decFilter !== "all" && state.decFilter !== "proposed" && dec.file !== state.decFilter) return false;
      if (state.decFilter === "proposed" && !dec.candidates.some((c) => c.dps.some((d) => BY_ID[d]?.decision === "proposed"))) return false;
      if (q) {
        const hay = JSON.stringify(dec).toLowerCase() + dec.candidates.map((c) => c.dps.map((d) => (BY_ID[d]?.responsibility || "") + " " + (BY_ID[d]?.why || "")).join(" ")).join(" ").toLowerCase();
        if (!hay.includes(q)) return false;
      }
      return true;
    });

    const basisSummary = (dec) => [...new Set((dec.candidates || []).map(basisOf))].join(", ") || "unknown";
    const cardsHtml = list.map((dec) => {
      const addrFrs = (dec.addresses || []).map((fid) => BY_ID[fid]).filter(Boolean);
      const sortedCands = [...dec.candidates].sort((a, b) => {
        const sc = (c) => c.label === dec.selected ? 0 : (c.dps.some((d) => BY_ID[d]?.decision === "proposed") ? 1 : 2);
        return sc(a) - sc(b);
      });
      return `
        <article class="dec-card">
          <div class="dec-head">
            <div>
              <div style="display:flex;align-items:center;gap:8px;flex-wrap:wrap;margin-bottom:4px">
                <h2>${esc(humanLabel(dec.label))}</h2>
                <span class="mono" style="font-size:11.5px;color:var(--ink-muted)">${esc(dec.id)}</span>
                <span class="loc-tag">${esc(dec.loc)}</span>
              </div>
              <div style="display:flex;align-items:center;gap:6px;flex-wrap:wrap;font-size:13px;color:var(--ink-secondary)">
                <span>Addresses:</span>
                ${addrFrs.map((f) => `${erefBtn(f.id)} <span>${fmtText(f.statement)}</span>`).join(" · ")}
              </div>
            </div>
            <div style="display:flex;gap:6px;flex-wrap:wrap">
              ${dec.provisional ? `<span class="pill warn">Provisional</span>` : `<span class="pill ok">Confirmed</span>`}
              ${dec.context ? `<span class="pill accent">${esc(dec.context)}</span>` : ""}${dec.workload ? `<span class="pill">${esc(dec.workload)}</span>` : ""}${dec.horizon ? `<span class="pill">${esc(dec.horizon)}</span>` : ""}
              <span class="pill unk">${dec.candidates.length} candidates · basis: ${esc(basisSummary(dec))}</span>
            </div>
          </div>
          ${dec.why ? `<div class="dec-why"><strong style="color:var(--ink)">Selection rationale:</strong> ${fmtText(dec.why)}</div>` : ""}
          <div>
            ${sortedCands.map((c) => {
              const isSel = c.label === dec.selected;
              const dpObjs = (c.dps || []).map((d) => BY_ID[d]).filter(Boolean);
              const isProp = dpObjs.some((d) => d.decision === "proposed");
              const badge = isSel ? `<span class="pill ok"><span class="dot ok"></span>Selected</span>` : (isProp ? `<span class="pill accent"><span class="dot accent"></span>Proposed</span>` : `<span class="pill unk">Rejected</span>`);
              return `
                <div class="cand-row ${isSel ? "is-selected" : (isProp ? "is-proposed" : "")}">
                  <div>${badge}</div>
                  <div>
                    <div style="display:flex;align-items:center;gap:8px;flex-wrap:wrap;margin-bottom:3px">
                      <strong>${esc(humanLabel(c.label))}</strong>
                      ${dpObjs.map((d) => erefBtn(d.id)).join("")}
                      <span class="pill unk" style="font-size:10.5px;padding:1px 6px">basis: ${esc(basisOf(c))}</span>
                      ${c.feasibility ? `<span class="pill ${feasCls(c.feasibility)}" style="font-size:10.5px;padding:1px 6px">${esc(c.feasibility)}</span>` : ""}
                    </div>
                    ${dpObjs.map((d) => `<div style="font-size:13px">${fmtText(d.responsibility)}</div>${d.why ? `<div class="cand-reason">${fmtText(d.why)}</div>` : ""}`).join("")}
                  </div>
                </div>`;
            }).join("")}
          </div>
        </article>`;
    }).join("");

    const proposedCount = DATA.decisions.filter((dec) => dec.candidates.some((c) => c.dps.some((d) => BY_ID[d]?.decision === "proposed"))).length;
    return `
      <div class="section-head">
        <div>
          <div class="section-kicker">Information Axiom · Trade-Offs &amp; Alternatives</div>
          <h1>Design Decisions (${DATA.decisions.length})</h1>
          <p>All ${DATA.decisions.reduce((a, d) => a + d.candidates.length, 0)} candidate controls compared with selection rationales and rejection reasons preserved verbatim.</p>
        </div>
      </div>
      <div class="toolbar">
        <input type="search" class="input" id="dec-search" placeholder="Search decisions, alternatives, or rationales…" value="${esc(state.decQuery)}">
        <button type="button" class="chip" aria-pressed="${state.decFilter === "all"}" data-dec-filter="all">All (${DATA.decisions.length})</button>
        ${[...new Set(DATA.decisions.map((d) => d.file))].map((f) => `<button type="button" class="chip" aria-pressed="${state.decFilter === f}" data-dec-filter="${esc(f)}">${esc(fileBase(f))} (${DATA.decisions.filter((d) => d.file === f).length})</button>`).join("")}
        ${proposedCount ? `<button type="button" class="chip" aria-pressed="${state.decFilter === "proposed"}" data-dec-filter="proposed"><span class="dot accent"></span>Open proposal (${proposedCount})</button>` : ""}
      </div>
      <div class="dec-list">${cardsHtml || `<div class="surface" style="text-align:center;color:var(--ink-muted)">No decisions match this filter.</div>`}</div>
    `;
  }

  // -------------------------------------------------------------------------
  // VIEW 7: RISKS & TRIAGED FINDINGS
  // -------------------------------------------------------------------------
  function renderRisks() {
    const s = snap();
    const fc = s.finding_counts;
    const allCodes = [...new Set([...Object.keys(DATA.guide.codes), ...Object.keys(fc)])];
    const codesOfTier = (tier) => allCodes.filter((k) => ((DATA.guide.codes[k] || {}).tier || "design") === tier);
    const designCodes = codesOfTier("design");
    const evidenceCodes = codesOfTier("evidence");
    const designTotal = designCodes.reduce((a, k) => a + (fc[k] || 0), 0);
    const evidenceTotal = evidenceCodes.reduce((a, k) => a + (fc[k] || 0), 0);

    let items = s.findings.slice();
    if ((state.riskTier === "evidence" || state.riskTier === "all") && (state.riskCode === "support_gap" || state.riskCode === "all")) {
      for (const idx of s.support_gap_inf) {
        const inf = DATA.influences[idx];
        items.push({ code: "support_gap", tier: "evidence", severity: "warning", subject: `${inf.from_dp} -> ${inf.to_fr}`, message: `The claimed influence from ${inf.from_dp} to ${inf.to_fr} has no reviewed support.`, loc: inf.loc });
      }
    }
    const q = state.riskQuery.trim().toLowerCase();
    const filtered = items.filter((fn) => {
      if (state.riskTier !== "all" && fn.tier !== state.riskTier) return false;
      if (state.riskCode !== "all" && fn.code !== state.riskCode) return false;
      if (q && !(`${fn.code} ${fn.subject} ${fn.message} ${fn.loc}`).toLowerCase().includes(q)) return false;
      return true;
    });
    const visibleCodes = state.riskTier === "design" ? designCodes : (state.riskTier === "evidence" ? evidenceCodes : [...designCodes, ...evidenceCodes]);

    const couplingHtml = DATA.couplings.map((cp) => {
      const safetyFields = SAFETY_FIELDS;
      return `
        <div class="surface" style="border-left:4px solid var(--danger-solid);margin-bottom:14px">
          <div style="display:flex;align-items:flex-start;justify-content:space-between;gap:12px;flex-wrap:wrap;margin-bottom:8px">
            <div>
              <span class="pill solid-danger" style="margin-bottom:5px">Residual Coupling Record</span>
              <h2>${esc(humanLabel(cp.label))} <span class="mono" style="font-size:12px;font-weight:400;color:var(--ink-muted)">${esc(cp.id)}</span></h2>
            </div>
            <div class="d-pills">${cp.origin ? `<span class="pill warn">${esc(cp.origin)}</span>` : ""}<span class="loc-tag">${esc(cp.loc)}</span></div>
          </div>
          <div class="kv-row"><div class="kv-k">Scope</div><div>${erefBtn(cp.scope)}</div></div>
          <div class="kv-row"><div class="kv-k">Affects</div><div class="d-pills">${(cp.affects || []).map((id) => erefBtn(id)).join("")}</div></div>
          <div class="kv-row"><div class="kv-k">Reason</div><div>${fmtText(cp.reason)}</div></div>
          ${cp.condition ? `<div class="kv-row"><div class="kv-k">Condition</div><div>${fmtText(cp.condition)}</div></div>` : ""}
          ${cp.decision ? `<div class="kv-row"><div class="kv-k">Disposition</div><div>${fmtText(cp.decision)}</div></div>` : ""}
          ${cp.residual_risk ? `<div class="kv-row"><div class="kv-k">Residual Risk</div><div>${fmtText(cp.residual_risk)}</div></div>` : ""}
          <div class="kv-row"><div class="kv-k">Feedback Contract</div><div class="d-pills">${safetyFields.map((k) => cp[k] ? `<span class="pill ok">${esc(k)}: present</span>` : `<span class="pill danger">Missing: ${esc(k)}</span>`).join("")}</div></div>
        </div>`;
    }).join("");

    const shown = filtered.slice(0, 120);
    const findingRows = shown.map((fn) => {
      let subjHtml = `<code class="inl">${esc(fn.subject)}</code>`;
      if (BY_ID[fn.subject]) subjHtml = erefBtn(fn.subject);
      else if (fn.subject && fn.subject.includes(" -> ")) {
        const [dpId, frId] = fn.subject.split(" -> ");
        if (BY_ID[dpId] && BY_ID[frId]) subjHtml = `<button type="button" class="eref" data-cell-fr="${esc(frId)}" data-cell-dp="${esc(dpId)}"><span class="el mono">${esc(shortAlias(BY_ID[dpId]) || dpId)} → ${esc(shortAlias(BY_ID[frId]) || frId)}</span></button>`;
      }
      const codeCls = fn.severity === "error" ? "danger" : (fn.tier === "design" ? "warn" : "unk");
      const action = (DATA.guide.codes[fn.code] || {}).action;
      return `<tr><td><span class="pill ${codeCls} mono" style="font-size:11px">${esc(fn.code)}</span></td><td>${subjHtml}</td><td style="font-size:12.5px;color:var(--ink-secondary)">${fmtText(fn.message)}${action ? `<div style="margin-top:4px;font-size:12px;color:var(--ink-muted)"><strong>Action:</strong> ${fmtText(action)}</div>` : ""}</td><td><span class="loc-tag">${esc(fn.loc)}</span></td></tr>`;
    }).join("");

    return `
      <div class="section-head">
        <div>
          <div class="section-kicker">Diagnostics, Assumptions &amp; Evidence Limits</div>
          <h1>Risks &amp; Findings</h1>
          <p>Actionable design gaps separated from evidence and review-support warnings.</p>
        </div>
        <span class="pill ${s.error_count ? "danger" : "ok"}"><span class="dot ${s.error_count ? "danger" : "ok"}"></span>${s.error_count || 0} Errors · ${s.warning_count || 0} Warnings</span>
      </div>
      ${couplingHtml}
      <div style="display:grid;grid-template-columns:repeat(auto-fit,minmax(280px,1fr));gap:12px;margin-bottom:16px">
        ${DATA.contexts.map((ctx) => `<div class="surface"><div style="display:flex;justify-content:space-between;margin-bottom:6px"><span class="pill accent">Operating Context</span><span class="loc-tag">${esc(ctx.loc)}</span></div><h3 style="margin-bottom:5px">${esc(ctx.id)}</h3><p style="font-size:13px;color:var(--ink-secondary)">${fmtText(ctx.description)}</p></div>`).join("")}
        ${DATA.assumptions.map((a) => `<div class="surface"><div style="display:flex;justify-content:space-between;margin-bottom:6px"><span class="pill warn">Assumption · ${esc(a.status || "to_validate")}</span><span class="loc-tag">${esc(a.loc)}</span></div><h3 style="margin-bottom:5px">${esc(humanLabel(a.label))}</h3><p style="font-size:13px;color:var(--ink-secondary)">${fmtText(a.statement)}</p></div>`).join("")}
      </div>
      <div class="surface">
        <div style="display:flex;align-items:center;justify-content:space-between;gap:12px;flex-wrap:wrap;margin-bottom:12px">
          <h2>Triaged Diagnostics</h2>
          <div class="seg-tabs" style="margin:0" role="tablist">
            <button type="button" role="tab" aria-selected="${state.riskTier === "design"}" data-risk-tier="design">Actionable Design Gaps (${designTotal})</button>
            <button type="button" role="tab" aria-selected="${state.riskTier === "evidence"}" data-risk-tier="evidence">Evidence &amp; Support (${evidenceTotal})</button>
            <button type="button" role="tab" aria-selected="${state.riskTier === "all"}" data-risk-tier="all">All (${designTotal + evidenceTotal})</button>
          </div>
        </div>
        <div class="toolbar">
          <input type="search" class="input" id="risk-search" placeholder="Filter findings…" value="${esc(state.riskQuery)}">
          <button type="button" class="chip" aria-pressed="${state.riskCode === "all"}" data-risk-code="all">All in tier</button>
          ${visibleCodes.filter((c) => fc[c]).map((c) => `<button type="button" class="chip" aria-pressed="${state.riskCode === c}" data-risk-code="${esc(c)}" title="${esc((DATA.guide.codes[c] || {}).meaning || "")}">${esc(c)} <strong class="num">${fc[c]}</strong></button>`).join("")}
        </div>
        <div style="overflow-x:auto"><table class="score-table"><thead><tr><th>Code</th><th>Subject</th><th>Finding</th><th>Source</th></tr></thead><tbody>${findingRows || `<tr><td colspan="4" style="text-align:center;color:var(--ink-muted)">No findings match.</td></tr>`}</tbody></table></div>
        ${filtered.length > shown.length ? `<div style="margin-top:10px;font-size:12px;color:var(--ink-muted);text-align:center">Showing first ${shown.length} of ${filtered.length} matching findings.</div>` : ""}
      </div>
    `;
  }

  // -------------------------------------------------------------------------
  // 6. Right Slide-Over Inspector Drawer (Entities + Matrix Cells)
  // -------------------------------------------------------------------------
  function openInspector(target, push = true) {
    if (push) {
      const top = state.drawerStack[state.drawerStack.length - 1];
      if (!top || JSON.stringify(top) !== JSON.stringify(target)) state.drawerStack.push(target);
    }
    const drawer = document.getElementById("drawer");
    const backdrop = document.getElementById("drawer-backdrop");
    const body = document.getElementById("drawer-body");
    const title = document.getElementById("drawer-title");
    document.getElementById("drawer-back").hidden = state.drawerStack.length <= 1;

    if (target.type === "cell") {
      title.textContent = "Matrix Cell";
      body.innerHTML = renderCellInspector(target.fr, target.dp);
    } else {
      const it = BY_ID[target.id];
      title.textContent = it ? humanLabel(it._kind) : "Inspector";
      body.innerHTML = it ? renderEntityInspector(it) : `<p>Unknown entity <code class="inl">${esc(target.id)}</code></p>`;
    }
    drawer.classList.add("open");
    drawer.setAttribute("aria-hidden", "false");
    backdrop.hidden = false;
    body.scrollTop = 0;
  }

  function closeInspector() {
    document.getElementById("drawer").classList.remove("open");
    document.getElementById("drawer").setAttribute("aria-hidden", "true");
    document.getElementById("drawer-backdrop").hidden = true;
    state.drawerStack = [];
  }

  // A record's location tag. With a file and a line it is a control that opens the source panel on the block's lines.
  function locControl(rec) {
    if (!rec.loc) return "";
    if (!rec.file || !rec.line) return `<span class="loc-tag">${esc(rec.loc)}</span>`;
    return `<button type="button" class="loc-tag" data-src-file="${esc(rec.file)}" data-src-line="${rec.line}" data-src-end="${rec.end_line || rec.line}" title="Show the source of this block">${esc(rec.loc)}</button>`;
  }

  // The grid code of one FR and DP cell: the master matrix first, then each sibling matrix.
  function cellCode(frId, dpId) {
    const s = snap();
    for (const m of [s.master, ...s.matrix_order.map((k) => s.matrices[k])]) {
      if (!m) continue;
      const ri = m.ordered_frs.indexOf(frId), ci = m.ordered_dps.indexOf(dpId);
      if (ri >= 0 && ci >= 0 && m.grid[ri]) return m.grid[ri][ci];
    }
    return null;
  }

  function renderCellInspector(frId, dpId) {
    const fr = BY_ID[frId], dp = BY_ID[dpId];
    const { applicable, unselected } = getCellRecords(dpId, frId);
    const isDiag = (dp.controls || []).includes(frId);
    const inCycle = cellCode(frId, dpId) === "C";
    const eff = applicable.length ? applicable[0].effect : "unknown";
    const badge = eff === "material"
      ? (isDiag ? `<span class="pill ok">X · Diagonal Control</span>` : (inCycle ? `<span class="pill solid-danger">X · Coupling Cycle</span>` : `<span class="pill warn">X · Off-Diagonal Precedence</span>`))
      : (eff === "none" ? `<span class="pill">0 · Justified Zero</span>` : `<span class="pill unk">? · Unknown / Undeclared</span>`);

    const recHtml = applicable.length ? applicable.map((r) => `
      <div class="d-box">
        <div style="display:flex;justify-content:space-between;gap:8px;margin-bottom:5px;flex-wrap:wrap">
          <strong>${r.effect === "material" ? "Causal Mechanism" : "Zero Justification"}</strong>
          ${locControl(r)}
        </div>
        <p>${fmtText(r.mechanism || r.because || "")}</p>
        <div class="d-pills" style="margin-top:8px">
          ${r.mechanism_source ? `<span class="pill">${esc(r.mechanism_source)}</span>` : ""}
          ${r.under ? `<button type="button" class="pill accent" data-inspect="${esc(r.under)}">under: ${esc(r.under)}</button>` : `<span class="pill">Unconditional</span>`}
          ${(r.holds_if || []).map((a) => erefBtn(a)).join("")}
          ${(r.cites || []).map((c) => erefBtn(c, { short: true })).join("")}
        </div>
      </div>`).join("") : `
      <div class="d-box">
        <p style="color:var(--ink-secondary)">No applicable influence declared under <strong>${esc(state.ctxKey)}</strong>.</p>
        ${unselected.length ? `<div style="margin-top:8px;padding-top:8px;border-top:1px solid var(--border)"><div class="d-sec-title">${unselected.length} Inactive Context-Scoped Claim(s)</div>${unselected.map((u) => `<p style="font-size:12.5px;color:var(--ink-muted)">Under <code class="inl">${esc(u.under)}</code> → <strong>${esc(u.effect)}</strong>: ${fmtText(u.because || u.mechanism || "")}</p>`).join("")}${[...new Set(unselected.map((u) => u.under))].filter((id) => DATA.nav.contexts.some((c) => c.key === id && c.available)).map((id) => `<button type="button" class="btn sm accent" style="margin-top:8px;margin-right:6px" data-set-ctx="${esc(id)}">Apply ${esc(id)}</button>`).join("")}</div>` : ""}
      </div>`;

    return `
      <div>${badge}</div>
      <div class="d-box"><div class="d-sec-title">Source Control (Column DP)</div><div style="margin-bottom:5px">${erefBtn(dpId)}</div><div style="font-size:12.5px;color:var(--ink-secondary)">${fmtText(dp.responsibility)}</div></div>
      <div class="d-box"><div class="d-sec-title">Target Outcome (Row FR)</div><div style="margin-bottom:5px">${erefBtn(frId)}</div><div style="font-size:12.5px;color:var(--ink-secondary)">${fmtText(fr.statement)}</div></div>
      <div><div class="d-sec-title">Declared Influence Basis</div>${recHtml}</div>`;
  }

  function renderEntityInspector(it) {
    const s = snap();
    const verifiedSet = new Set(s.verified_criteria);
    const citesHtml = (it.cites || []).length ? `<div><div class="d-sec-title">Cited Sources</div><div class="d-pills">${it.cites.map((c) => erefBtn(c, { short: true })).join("")}</div></div>` : "";
    const header = `
      <div>
        <div style="display:flex;align-items:center;gap:6px;flex-wrap:wrap;margin-bottom:5px">
          <span class="pill mono">${esc(it._kind)}</span>
          ${it.alias ? `<span class="pill accent mono">${esc(it.alias)}</span>` : ""}
          ${it.decision ? `<span class="pill ${it.decision === "selected" ? "ok" : (it.decision === "proposed" ? "accent" : "unk")}">${esc(it.decision)}</span>` : ""}
          ${locControl(it)}
        </div>
        <h2 style="font-size:18px">${esc(entityTitle(it.id))}</h2>
        <div class="mono" style="font-size:11.5px;color:var(--ink-muted);margin-top:2px">${esc(it.id)}</div>
      </div>`;

    if (it._kind === "fr") {
      const dps = FR_TO_DPS.get(it.id) || [];
      const dec = FR_TO_DECISION.get(it.id);
      const incoming = DATA.influences.filter((inf) => inf.to_fr === it.id && infApplicable(inf) && inf.effect === "material");
      return `
        ${header}
        <div class="d-box"><div class="d-sec-title">Requirement Statement</div><p>${fmtText(it.statement)}</p></div>
        ${it.parent ? `<div><div class="d-sec-title">Parent DP</div>${erefBtn(it.parent)}</div>` : ""}
        ${(it.inherited_from || []).length ? `<div><div class="d-sec-title">Needs Inherited From</div><div class="d-pills">${it.inherited_from.map((f) => erefBtn(f)).join("")}</div></div>` : ""}
        <div><div class="d-sec-title">Controlling DPs (${dps.length})</div><div class="d-pills">${dps.map((d) => erefBtn(d.id)).join("")}</div></div>
        ${dec ? `<div><div class="d-sec-title">Trade-Off Decision</div>${erefBtn(dec.id)}</div>` : ""}
        <div>
          <div class="d-sec-title">Acceptance Criteria (${(it.criteria || []).length})</div>
          <div style="display:flex;flex-direction:column;gap:7px">
            ${(it.criteria || []).map((c) => {
              const scs = CRIT_TO_SCENARIOS.get(c.id) || [];
              const ok = verifiedSet.has(c.id);
              return `<div class="d-box"><div style="display:flex;justify-content:space-between;margin-bottom:3px"><strong>${esc(humanLabel(c.label))}</strong>${ok ? `<span class="pill ok" style="font-size:10px">Verified (${scs.length})</span>` : `<span class="pill danger" style="font-size:10px">Uncovered</span>`}</div><p style="font-size:12.5px;color:var(--ink-secondary)">${fmtText(c.statement || "")}</p>${scs.length ? `<div class="d-pills" style="margin-top:5px">${scs.map((sc) => erefBtn(sc.id, { short: true })).join("")}</div>` : ""}</div>`;
            }).join("")}
          </div>
        </div>
        <div><div class="d-sec-title">Materially Influenced By (${incoming.length})</div><div class="d-pills">${incoming.map((inf) => `<button type="button" class="eref" data-cell-fr="${esc(it.id)}" data-cell-dp="${esc(inf.from_dp)}"><span class="ea">${esc(shortAlias(BY_ID[inf.from_dp]) || "X")}</span><span class="el">${esc(humanLabel(BY_ID[inf.from_dp]?.label))}</span></button>`).join("")}</div></div>
        ${(it.bounded_by || []).length ? `<div><div class="d-sec-title">Constraints</div><div class="d-pills">${it.bounded_by.map((c) => erefBtn(c)).join("")}</div></div>` : ""}
        ${citesHtml}`;
    }

    if (it._kind === "dp") {
      const imp = s.impacts[it.id];
      const mods = DP_TO_MODS.get(it.id) || [];
      const inactiveInf = DATA.inactive_influences.filter((inf) => inf.from_dp === it.id);
      return `
        ${header}
        <div class="d-box"><div class="d-sec-title">Mechanism / Responsibility</div><p>${fmtText(it.responsibility)}</p></div>
        ${it.why ? `<div class="d-box"><div class="d-sec-title">Selection / Rejection Rationale</div><p>${fmtText(it.why)}</p></div>` : ""}
        <div><div class="d-sec-title">Controls</div><div class="d-pills">${(it.controls || []).map((f) => erefBtn(f)).join("")}</div></div>
        ${(it.children_frs || []).length ? `<div><div class="d-sec-title">Child FRs (${it.children_frs.length})</div><div class="d-pills">${it.children_frs.map((f) => erefBtn(f)).join("")}</div>${s.matrices[it.id] ? `<button type="button" class="btn sm primary" style="margin-top:8px" data-open-matrix="${esc(it.id)}">Open ${s.matrices[it.id].ordered_frs.length}×${s.matrices[it.id].ordered_dps.length} matrix →</button>` : ""}</div>` : ""}
        ${imp ? `<div class="d-box" style="border-left:3px solid var(--warn-solid)"><div class="d-sec-title">Change Impact Blast Radius</div><div style="margin-bottom:6px"><strong>Affected FRs (${imp.affected_frs.length}):</strong><div class="d-pills" style="margin-top:4px">${imp.affected_frs.map((f) => erefBtn(f)).join("")}</div></div>${imp.possible_frs.length ? `<div style="margin-bottom:6px"><strong>Possible FRs (${imp.possible_frs.length}):</strong><div class="d-pills" style="margin-top:4px">${imp.possible_frs.map((f) => erefBtn(f)).join("")}</div></div>` : ""}${imp.needs.length ? `<div style="margin-bottom:6px"><strong>Needs (${imp.needs.length}):</strong><div class="d-pills" style="margin-top:4px">${imp.needs.map((n) => erefBtn(n, { short: true })).join("")}</div></div>` : ""}${imp.scenarios.length ? `<div style="margin-bottom:6px"><strong>Scenarios (${imp.scenarios.length}):</strong><div class="d-pills" style="margin-top:4px">${imp.scenarios.slice(0, 8).map((sc) => erefBtn(sc, { short: true })).join("")}</div></div>` : ""}${imp.modules.length ? `<div style="margin-bottom:6px"><strong>Modules (${imp.modules.length}):</strong><div class="d-pills" style="margin-top:4px">${imp.modules.map((m) => erefBtn(m, { short: true })).join("")}</div></div>` : ""}${imp.pvs.length ? `<div><strong>PVs (${imp.pvs.length}):</strong><div class="d-pills" style="margin-top:4px">${imp.pvs.map((p) => erefBtn(p, { short: true })).join("")}</div></div>` : ""}</div>` : ""}
        ${!ACTIVE_DP.has(it.id) && inactiveInf.length ? `<div class="d-box"><div class="d-sec-title">Declared influences of an inactive DP (${inactiveInf.length})</div>${inactiveInf.map((inf) => `<p style="font-size:12.5px;color:var(--ink-secondary)">→ ${erefBtn(inf.to_fr, { short: true })} <strong>${esc(inf.effect)}</strong>${inf.under ? ` under <code class="inl">${esc(inf.under)}</code>` : ""}: ${fmtText(inf.mechanism || inf.because || "")}</p>`).join("")}</div>` : ""}
        ${mods.length ? `<div><div class="d-sec-title">Realized By Module</div><div class="d-pills">${mods.map((m) => erefBtn(m.id)).join("")}</div></div>` : (it.is_leaf ? `<div><span class="pill warn">No realization module declared</span></div>` : "")}
        ${(it.owns_state || []).length ? `<div><div class="d-sec-title">Owns State</div><div class="d-pills">${it.owns_state.map((st) => erefBtn(st)).join("")}</div></div>` : ""}
        ${citesHtml}`;
    }

    if (it._kind === "module") {
      return `
        ${header}
        <div><div class="d-sec-title">Realizes DPs (${(it.realizes || []).length})</div><div class="d-pills">${(it.realizes || []).map((d) => erefBtn(d)).join("")}</div></div>
        ${(it.contains || []).length ? `<div><div class="d-sec-title">Contains Modules</div><div class="d-pills">${it.contains.map((m) => erefBtn(m)).join("")}</div></div>` : ""}
        ${it.within ? `<div><div class="d-sec-title">Within Module</div>${erefBtn(it.within)}</div>` : ""}
        <div><div class="d-sec-title">Owned State</div><div class="d-pills">${"owns_state" in it ? ((it.owns_state || []).map((st) => erefBtn(st)).join("") || `<span class="pill">Explicit empty []</span>`) : `<span class="pill warn">Omitted from contract</span>`}</div></div>
        <div><div class="d-sec-title">Dependencies</div><div class="d-pills">${(it.dependencies || []).map((m) => erefBtn(m)).join("") || `<span class="pill ok">None</span>`}</div></div>
        <div class="d-box"><div class="d-sec-title">Inputs &amp; Outputs</div><ul class="step-list">${(it.inputs || []).map((x) => `<li><b>In:</b> ${fmtText(x)}</li>`).join("")}${(it.outputs || []).map((x) => `<li><b>Out:</b> ${fmtText(x)}</li>`).join("")}</ul></div>
        <div class="d-box"><div class="d-sec-title">Invariants</div><ul class="step-list">${(it.invariants || []).map((x) => `<li>${fmtText(x)}</li>`).join("")}</ul></div>
        <div class="d-box"><div class="d-sec-title">Failure Behavior</div><p>${fmtText(it.failure_behavior || "")}</p></div>
        ${citesHtml}`;
    }

    if (it._kind === "scenario") {
      return `
        ${header}
        <div><span class="pill ${it.kind === "failure" ? "danger" : (it.kind === "change" ? "accent" : "ok")}">${esc(it.kind)} scenario</span></div>
        ${it.description ? `<div class="d-box"><p>${fmtText(it.description)}</p></div>` : ""}
        ${(it.steps || []).length ? `<div class="d-box"><div class="d-sec-title">Steps</div><ol class="step-list">${it.steps.map((st) => `<li>${fmtText(st)}</li>`).join("")}</ol></div>` : ""}
        ${(it.verifies || []).length ? `<div><div class="d-sec-title">Verifies Criteria</div><div class="d-pills">${it.verifies.map((c) => erefBtn(c)).join("")}</div></div>` : ""}
        ${(it.vary || []).length ? `<div><div class="d-sec-title">Varies</div><div class="d-pills">${it.vary.map((d) => erefBtn(d)).join("")}</div></div>` : ""}
        ${citesHtml}`;
    }

    const textBody = it.statement || it.description || it.role || it.reason || "";
    return `
      ${header}
      ${textBody ? `<div class="d-box"><p>${fmtText(textBody)}</p></div>` : ""}
      ${it.why ? `<div class="d-box"><div class="d-sec-title">Why</div><p>${fmtText(it.why)}</p></div>` : ""}
      ${it.decision ? `<div class="d-box"><div class="d-sec-title">Disposition</div><p>${fmtText(it.decision)}</p></div>` : ""}
      ${it.residual_risk ? `<div class="d-box"><div class="d-sec-title">Residual Risk</div><p>${fmtText(it.residual_risk)}</p></div>` : ""}
      ${it.affects ? `<div><div class="d-sec-title">Affects</div><div class="d-pills">${it.affects.map((a) => erefBtn(a)).join("")}</div></div>` : ""}
      ${it.fr ? `<div><div class="d-sec-title">Belongs to FR</div>${erefBtn(it.fr)}</div>` : ""}
      ${it._kind === "need" ? `<div><div class="d-sec-title">Served By FRs</div><div class="d-pills">${(NEED_TO_FRS.get(it.id) || []).map((f) => erefBtn(f.id)).join("") || `<span class="pill unk">No direct FR</span>`}</div></div>` : ""}
      ${it._kind === "constraint" ? `<div><div class="d-sec-title">Bounds</div><div class="d-pills">${(CON_TO_ITEMS.get(it.id) || []).map((x) => erefBtn(x.id)).join("") || `<span class="pill unk">Global</span>`}</div></div>` : ""}
      ${it._kind === "criterion" ? `<div><div class="d-sec-title">Verified By Scenarios</div><div class="d-pills">${(CRIT_TO_SCENARIOS.get(it.id) || []).map((sc) => erefBtn(sc.id)).join("") || `<span class="pill danger">Uncovered</span>`}</div></div>` : ""}
      ${it.predicate ? `<div class="d-box"><div class="d-sec-title">Measure</div><code class="inl">${esc(it.predicate)}</code></div>` : ""}
      ${it.under ? `<div><div class="d-sec-title">Holds Under</div>${erefBtn(it.under)}</div>` : ""}
      ${it.allocated_from ? `<div><div class="d-sec-title">Allocated From</div>${erefBtn(it.allocated_from)}</div>` : ""}
      ${it.url ? `<div class="d-box"><div class="d-sec-title">Document Path</div><code class="inl">${esc(it.url)}</code></div>` : ""}
      ${citesHtml}`;
  }

  // -------------------------------------------------------------------------
  // 7. Command Palette Search & Export Utilities
  // -------------------------------------------------------------------------
  const SEARCH_INDEX = Object.values(BY_ID).map((it) => {
    const primary = it.statement || it.responsibility || it.title || it.role || it.description || it.reason || "";
    return { id: it.id, kind: it._kind, title: entityTitle(it.id), alias: it.alias || "", sub: primary, hay: `${it.id} ${it.alias || ""} ${it._kind} ${primary}`.toLowerCase() };
  });

  function renderCmdResults() {
    const q = (document.getElementById("cmd-input").value || "").trim().toLowerCase();
    const terms = q.split(/\s+/).filter(Boolean);
    const hits = terms.length
      ? SEARCH_INDEX.filter((x) => terms.every((t) => x.hay.includes(t))).slice(0, 30)
      : SEARCH_INDEX.filter((x) => ["coupling", "fr", "dp", "decision", "module"].includes(x.kind)).slice(0, 18);
    state.cmdHits = hits;
    if (state.cmdIndex >= hits.length) state.cmdIndex = 0;
    document.getElementById("cmd-results").innerHTML = hits.length ? hits.map((h, i) => `
      <button type="button" class="cmd-item ${i === state.cmdIndex ? "active" : ""}" data-cmd-pick="${esc(h.id)}">
        <span class="pill mono" style="font-size:10.5px;min-width:68px;justify-content:center">${esc(h.kind)}</span>
        <div class="ci-main">
          <div class="ci-title">${h.alias ? `<span class="mono" style="font-size:11px;color:var(--accent-ink);margin-right:6px">${esc(h.alias)}</span>` : ""}${esc(h.title)}</div>
          <div class="ci-sub">${esc(h.id)}${h.sub ? " · " + esc(h.sub.slice(0, 88)) : ""}</div>
        </div>
      </button>`).join("") : `<div style="padding:20px;text-align:center;color:var(--ink-muted)">No matching entities.</div>`;
  }

  function exportModelJson() {
    const blob = new Blob([JSON.stringify(DATA, (k, v) => (k === "_kind" ? undefined : v), 2)], { type: "application/json" });
    const a = document.createElement("a");
    a.download = `${slug(DATA.design.label)}-assessment.json`;
    a.href = URL.createObjectURL(blob);
    a.click();
    setTimeout(() => URL.revokeObjectURL(a.href), 1000);
  }

  function exportRtmCsv() {
    const verifiedSet = new Set(snap().verified_criteria);
    const csvCell = (v) => `"${String(v == null ? "" : v).replace(/"/g, '""')}"`;
    const lines = [["Need", "Capability_FR", "Leaf_FR", "Leaf_Alias", "Statement", "Criteria", "Uncovered_Criteria", "DP", "Module", "Scenarios"].map(csvCell).join(",")];
    for (const fid of DATA.leaf_fr_ids) {
      const f = BY_ID[fid], dp = selectedDpOf(fid), cap = capabilityOf(fid);
      const needs = ((f.direct_needs || []).length ? f.direct_needs : (f.inherited_needs || [])).join("; ");
      const crits = (f.criteria || []).map((c) => c.id).join("; ");
      const uncov = (f.criteria || []).filter((c) => !verifiedSet.has(c.id)).map((c) => c.id).join("; ");
      const mods = (dp ? (DP_TO_MODS.get(dp.id) || []) : []).map((m) => m.id).join("; ");
      const scs = (FR_TO_SCENARIOS.get(fid) || []).map((x) => x.id).join("; ");
      lines.push([needs, cap ? cap.id : "", f.id, f.alias || "", f.statement, crits, uncov, dp ? dp.id : "", mods, scs].map(csvCell).join(","));
    }
    const blob = new Blob([lines.join("\n")], { type: "text/csv;charset=utf-8" });
    const a = document.createElement("a");
    a.download = `${slug(DATA.design.label)}-rtm.csv`;
    a.href = URL.createObjectURL(blob);
    a.click();
    setTimeout(() => URL.revokeObjectURL(a.href), 1000);
  }

  // -------------------------------------------------------------------------
  // 8. Main Render & Event Wiring
  // -------------------------------------------------------------------------
  // One registry of views. The rail, the keyboard shortcuts 1-9, and the router read it; none of them reads view internals.
  const VIEWS = [
    {
      id: "overview", label: "Overview", group: "Workspace", fullBleed: false, render: renderOverview,
      icon: `<svg viewBox="0 0 20 20" fill="none" stroke="currentColor" stroke-width="1.7"><rect x="3" y="3" width="6" height="6" rx="1.5"/><rect x="11" y="3" width="6" height="6" rx="1.5"/><rect x="3" y="11" width="6" height="6" rx="1.5"/><rect x="11" y="11" width="6" height="6" rx="1.5"/></svg>`,
      badge: () => null,
    },
    {
      id: "board", label: "Domain Board", group: "Workspace", fullBleed: true, render: renderBoard,
      icon: `<svg viewBox="0 0 20 20" fill="none" stroke="currentColor" stroke-width="1.7"><rect x="2.5" y="3" width="3.5" height="14" rx="1"/><rect x="8.2" y="3" width="3.5" height="14" rx="1"/><rect x="14" y="3" width="3.5" height="14" rx="1"/></svg>`,
      badge: () => ({ text: String(BOARD_COLS.length), cls: "num" }),
    },
    {
      id: "tree", label: "Requirements Tree", group: "Workspace", fullBleed: true, render: renderTreeView,
      icon: `<svg viewBox="0 0 20 20" fill="none" stroke="currentColor" stroke-width="1.7"><rect x="2.5" y="7.5" width="4.5" height="5" rx="1"/><rect x="13" y="3" width="4.5" height="4.5" rx="1"/><rect x="13" y="12.5" width="4.5" height="4.5" rx="1"/><path d="M7 10h3m0 0V5.2h3m-3 4.8v4.8h3"/></svg>`,
      badge: () => ({ text: String(DATA.frs.length), cls: "num" }),
    },
    {
      id: "matrix", label: "Design Matrix", group: "Workspace", fullBleed: false, render: renderMatrixView,
      icon: `<svg viewBox="0 0 20 20" fill="none" stroke="currentColor" stroke-width="1.7"><rect x="3" y="3" width="14" height="14" rx="2"/><path d="M3 8h14M3 13h14M8 3v14M13 3v14"/></svg>`,
      badge: (s) => (cycleDpSet(s).size ? { text: "Cycle", cls: "danger" } : null),
    },
    {
      id: "se", label: "SE Diagrams", group: "Analysis & SE", fullBleed: true, render: renderSeDiagrams,
      icon: `<svg viewBox="0 0 20 20" fill="none" stroke="currentColor" stroke-width="1.7"><circle cx="5.5" cy="10" r="2.5"/><rect x="12" y="3.5" width="5.5" height="4.5" rx="1"/><rect x="12" y="12" width="5.5" height="4.5" rx="1"/><path d="M8 10h2m0 0V5.7h2m-2 4.3v4.3h2"/></svg>`,
      badge: () => ({ text: String(SE_TABS.length), cls: "num" }),
    },
    {
      id: "decisions", label: "Decisions", group: "Analysis & SE", fullBleed: false, render: renderDecisions,
      icon: `<svg viewBox="0 0 20 20" fill="none" stroke="currentColor" stroke-width="1.7"><path d="M4 6h12M4 10h8M4 14h10"/><circle cx="15.5" cy="10" r="2"/></svg>`,
      badge: () => ({ text: String(DATA.decisions.length), cls: "num" }),
    },
    {
      id: "risks", label: "Risks & Findings", group: "Analysis & SE", fullBleed: false, render: renderRisks,
      icon: `<svg viewBox="0 0 20 20" fill="none" stroke="currentColor" stroke-width="1.7"><path d="M10 3L2.5 16.5h15L10 3z"/><path d="M10 8.5v3.5M10 14.3h.01"/></svg>`,
      // Design-tier findings that name a missing artifact; bulk codes count many rows and are left out.
      badge: (s) => {
        const n = Object.keys(s.finding_counts).reduce((a, k) => {
          const g = DATA.guide.codes[k] || {};
          return a + ((g.tier || "design") === "design" && !g.bulk ? s.finding_counts[k] : 0);
        }, 0);
        return n ? { text: String(n), cls: "danger num" } : null;
      },
    },
  ];
  const VIEW_META = Object.fromEntries(VIEWS.map((v) => [v.id, v]));

  function syncHash(push = false) {
    let target = `#${state.view}`;
    if (state.view === "matrix") target = `#matrix/${state.mxDepth === "leaves" ? "master" : state.mxScope}`;
    else if (state.view === "se") target = `#se/${state.seTab}`;
    if (location.hash !== target) {
      try { if (push) history.pushState(null, "", target); else history.replaceState(null, "", target); } catch (_) {}
    }
  }

  function applyHash() {
    const raw = decodeURIComponent((location.hash || "").replace(/^#/, ""));
    if (!raw) return;
    const [head, rest] = raw.split("/");
    if (VIEW_META[head]) {
      state.view = head;
      if (head === "matrix" && rest) {
        if (rest === "master") state.mxDepth = "leaves";
        else if (DATA.snapshots[state.ctxKey].matrices[rest]) { state.mxDepth = "direct"; state.mxScope = rest; }
      }
      if (head === "se" && SE_TABS.some((t) => t.id === rest)) state.seTab = rest;
      if (head === "tree" && ["fr", "dp", "need", "module"].includes(rest)) state.treeDomain = rest;
    } else if (head === "inspect" && rest && BY_ID[rest]) {
      openInspector({ type: "entity", id: rest });
    } else if (BY_ID[raw]) {
      openInspector({ type: "entity", id: raw });
    }
  }

  function paintRail() {
    const s = snap();
    let group = null;
    let html = "";
    for (const v of VIEWS) {
      if (v.group !== group) { group = v.group; html += `<div class="nav-group-label">${esc(group)}</div>`; }
      const b = v.badge(s);
      html += `<button type="button" class="nav-item" data-view="${esc(v.id)}" aria-current="${v.id === state.view ? "page" : "false"}">${v.icon}<span>${esc(v.label)}</span>${b ? `<span class="nav-badge ${b.cls}">${esc(b.text)}</span>` : ""}</button>`;
    }
    document.getElementById("rail-nav").innerHTML = html;
  }

  function ctxHint() {
    const s = snap();
    if (!s.context_id) return `Context-scoped claims are inactive. ${unknownTotal(s)} sibling cells are unknown.`;
    const n = DATA.influences.filter((inf) => inf.under === s.context_id).length;
    return `${n} influence claim${n !== 1 ? "s are" : " is"} scoped to this context.`;
  }

  function paintContextSwitch() {
    const s = snap();
    document.getElementById("ctx-box").style.display = DATA.nav.contexts.length > 1 ? "" : "none";
    document.getElementById("ctx-seg").innerHTML = DATA.nav.contexts.map((c) =>
      `<button type="button" aria-pressed="${c.key === state.ctxKey}" data-set-ctx="${esc(c.key)}" ${c.available ? "" : `disabled title="${esc(c.reason || "Not available")}"`}>${esc(c.id ? (c.label || c.id) : "Unconditional")}</button>`).join("");
    const info = document.getElementById("ctx-info");
    info.style.display = s.context_id ? "" : "none";
    if (s.context_id) info.setAttribute("data-inspect", s.context_id);
    document.getElementById("ctx-hint").textContent = ctxHint();
  }

  function guideHtml() {
    const g = DATA.guide;
    const sub = (v) => `<p style="margin-top:5px;font-size:12.5px;color:var(--ink-secondary)">${fmtText(v)}</p>`;
    const block = (title, inner) => (inner ? `<div><h3 style="margin-bottom:8px">${esc(title)}</h3>${inner}</div>` : "");
    const cards = (map) => Object.keys(map).map((k) => `<div class="d-box"><span class="pill mono">${esc(k)}</span>${sub(map[k])}</div>`).join("");
    const codeRows = Object.keys(g.codes).map((k) => {
      const c = g.codes[k];
      return `<tr><td><span class="pill mono" style="font-size:11px">${esc(k)}</span></td><td>${esc(c.tier || "")}</td><td style="font-size:12.5px;color:var(--ink-secondary)">${fmtText(c.meaning || "")}</td><td style="font-size:12.5px;color:var(--ink-secondary)">${fmtText(c.action || "")}</td></tr>`;
    }).join("");
    return [
      block("Junctions", Object.keys(g.junctions).length ? `<div class="guide-grid">${cards(g.junctions)}</div>` : ""),
      block("Classifications", Object.keys(g.classifications).length ? `<div class="guide-grid">${cards(g.classifications)}</div>` : ""),
      block("Finding Codes", codeRows ? `<div style="overflow-x:auto"><table class="score-table"><thead><tr><th>Code</th><th>Tier</th><th>Meaning</th><th>Action</th></tr></thead><tbody>${codeRows}</tbody></table></div>` : ""),
    ].join("");
  }

  function paintShell() {
    const b = brand();
    document.getElementById("brand-title").textContent = b.title;
    document.getElementById("brand-sub").textContent = b.sub;
    document.getElementById("guide-dynamic").innerHTML = guideHtml();
  }

  // Keep the active matrix scope, requirement-diagram preset, and similar picks valid in the active snapshot.
  function normalizeState() {
    const s = snap();
    if (!s.matrices[state.mxScope]) {
      state.mxScope = s.matrices[DATA.nav.default_scope] ? DATA.nav.default_scope : (s.matrix_order[0] || "");
    }
    const presets = reqPresets(s);
    if (!presets.some((p) => p.key === state.seReqFocus)) state.seReqFocus = presets.length ? presets[0].key : "";
    if (state.treeBranch !== "all" && !BY_ID[state.treeBranch]) state.treeBranch = "all";
    if (state.mxImpactDp && !s.impacts[state.mxImpactDp]) state.mxImpactDp = null;
    if (state.decFilter !== "all" && state.decFilter !== "proposed" && !DATA.decisions.some((d) => d.file === state.decFilter)) state.decFilter = "all";
  }

  function updateChrome() {
    const s = snap();
    paintRail();
    paintContextSwitch();
    const uncond = !s.context_id;
    const topBadge = document.getElementById("top-ctx-pill");
    topBadge.className = `pill ${uncond ? "warn" : "accent"}`;
    topBadge.innerHTML = `<span class="dot ${uncond ? "warn" : "accent"}"></span>${esc(uncond ? "Unconditional" : s.context_id)}`;
    if (uncond) topBadge.removeAttribute("data-inspect"); else topBadge.setAttribute("data-inspect", s.context_id);
    const seNames = { junction: "Module Junction", measures: "Measures Tree", modstruct: "Module Structure", rtm: "RTM", fdecomp: "Functional Decomposition", reqdiag: "Requirement Diagram" };
    let sub = "";
    if (state.view === "matrix") sub = ` › ${state.mxMode === "fr_dp" ? scopeDisplayName(state.mxDepth === "leaves" ? "master" : state.mxScope) : state.mxMode.toUpperCase()}`;
    else if (state.view === "se") sub = ` › ${seNames[state.seTab]}`;
    document.getElementById("crumbs").innerHTML = `<span>${esc(brand().title)}</span> <span>/</span> <strong>${esc(VIEW_META[state.view].label)}</strong>${sub ? `<span>${esc(sub)}</span>` : ""}`;

    const root = document.getElementById("view-root");
    root.classList.toggle("full-bleed", !!VIEW_META[state.view].fullBleed);
  }

  function render(pushHash = true) {
    normalizeState();
    if (pushHash) syncHash(true);
    pendingCanvas = null;
    updateChrome();
    document.getElementById("view-root").innerHTML = VIEW_META[state.view].render();
    bindViewEvents();
    if (pendingCanvas) wireCanvasViewport(pendingCanvas.width, pendingCanvas.height, pendingCanvas.focusId);
    if (state.drawerStack.length) openInspector(state.drawerStack[state.drawerStack.length - 1], false);
  }

  function bindViewEvents() {
    const wireInput = (id, key) => {
      const el = document.getElementById(id);
      if (!el) return;
      el.oninput = () => {
        const pos = el.selectionStart;
        state[key] = el.value;
        render(false);
        const next = document.getElementById(id);
        if (next) { next.focus(); next.setSelectionRange(pos, pos); }
      };
    };
    wireInput("board-search", "boardQuery");
    wireInput("tree-search", "treeSearch");
    wireInput("rtm-search", "rtmQuery");
    wireInput("dec-search", "decQuery");
    wireInput("risk-search", "riskQuery");

    const wireSelect = (id, fn) => { const el = document.getElementById(id); if (el) el.onchange = () => fn(el.value); };
    wireSelect("tree-domain-sel", (v) => { state.treeDomain = v; state.treeFocusId = null; render(false); });
    wireSelect("tree-branch-sel", (v) => { state.treeBranch = v; state.treeFocusId = null; render(false); });
    wireSelect("mx-mode-sel", (v) => { state.mxMode = v; render(false); });
    wireSelect("mx-scope-sel", (v) => { state.mxScope = v; state.mxImpactDp = null; render(true); });
    wireSelect("mx-depth-sel", (v) => { state.mxDepth = v; render(false); });
    wireSelect("mx-rowfilter-sel", (v) => { state.mxRowFilter = v; render(false); });
    wireSelect("mx-impact-select", (v) => { state.mxImpactDp = v || null; render(false); if (state.mxImpactDp) openInspector({ type: "entity", id: state.mxImpactDp }); });
    wireSelect("se-req-focus", (v) => { state.seReqFocus = v; render(false); });
    wireSelect("se-req-single", (v) => { state.seReqSingleId = v; render(false); });

    // Matrix crosshair & live hover ribbon
    const mxTable = document.getElementById("mx-table");
    const ribbon = document.getElementById("mx-ribbon");
    if (mxTable && ribbon) {
      let lastR = null, lastC = null;
      const clearCross = () => {
        if (lastR !== null) {
          mxTable.querySelector(`tr[data-row="${lastR}"]`)?.classList.remove("hl-row");
          mxTable.querySelector(`thead th[data-col="${lastC}"]`)?.classList.remove("hl-col");
        }
      };
      mxTable.onmouseover = (e) => {
        const btn = e.target.closest(".mx-btn");
        if (!btn || !btn.dataset.cellFr) return;
        const td = btn.closest("td");
        const r = td.dataset.r, c = td.dataset.c;
        if (r !== lastR || c !== lastC) {
          clearCross(); lastR = r; lastC = c;
          mxTable.querySelector(`tr[data-row="${r}"]`)?.classList.add("hl-row");
          mxTable.querySelector(`thead th[data-col="${c}"]`)?.classList.add("hl-col");
        }
        const frId = btn.dataset.cellFr, dpId = btn.dataset.cellDp, code = btn.dataset.cellCode;
        const { applicable, unselected } = getCellRecords(dpId, frId);
        const rec = applicable[0];
        const symLabel = code === "D" ? "X · Diagonal" : (code === "C" ? "X · CYCLE" : (code === "X" ? "X · Off-diag" : (code === "0" ? "0 · Zero" : "? · Unknown")));
        const pillCls = code === "C" ? "solid-danger" : (code === "D" ? "ok" : (code === "X" ? "warn" : "unk"));
        const text = rec ? (rec.mechanism || rec.because || "") : (unselected.length ? `Inactive claim under ${unselected[0].under}` : "No declared influence between these endpoints");
        ribbon.innerHTML = `<span class="pill ${pillCls}">${symLabel}</span><strong>${esc(shortAlias(BY_ID[dpId]) || dpId)} → ${esc(shortAlias(BY_ID[frId]) || frId)}</strong><span style="color:var(--on-ink-soft);flex:1;min-width:180px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap">${fmtText(text)}</span><span class="hr-muted" style="font-size:11px">Click to pin</span>`;
      };
      mxTable.onmouseleave = clearCross;
    }
  }

  // Close the palette, drop focus from its input, and hand focus to the next target so the keyboard shortcuts work at once.
  function closeCmd(target) {
    state.cmdOpen = false;
    document.getElementById("cmd-modal").hidden = true;
    document.getElementById("cmd-input").blur();
    const el = target || document.getElementById("view-root");
    if (el) el.focus({ preventScroll: true });
  }
  function pickCmd(id) {
    closeCmd(null);
    openInspector({ type: "entity", id });
    const drawer = document.getElementById("drawer");
    drawer.tabIndex = -1;
    drawer.focus({ preventScroll: true });
  }

  document.addEventListener("click", (e) => {
    const t = e.target;

    // Canvas toolbar buttons
    if (t.closest("#cv-zin")) { ACTIVE_CANVAS.scale = Math.min(2.4, ACTIVE_CANVAS.scale * 1.18); applyCanvasTransform(); return; }
    if (t.closest("#cv-zout")) { ACTIVE_CANVAS.scale = Math.max(0.15, ACTIVE_CANVAS.scale * 0.84); applyCanvasTransform(); return; }
    if (t.closest("#cv-100")) { ACTIVE_CANVAS.scale = 1.0; ACTIVE_CANVAS.tx = 40; ACTIVE_CANVAS.ty = 64; applyCanvasTransform(); return; }
    if (t.closest("#cv-fit")) { fitCanvas(36, false); return; }
    const pngBtn = t.closest("#cv-png");
    if (pngBtn) { exportCanvasPng(pngBtn.dataset.exportName); return; }

    // Tree toggles
    if (t.closest("#tree-toggle-orient")) { state.treeOrient = state.treeOrient === "H" ? "V" : "H"; render(false); return; }
    if (t.closest("#tree-toggle-criteria")) { state.treeShowCriteria = !state.treeShowCriteria; render(false); return; }
    if (t.closest("#tree-toggle-params")) { state.treeShowParams = !state.treeShowParams; render(false); return; }
    if (t.closest("#se-toggle-orient")) { state.seOrient = state.seOrient === "H" ? "V" : "H"; render(false); return; }
    if (t.closest("#se-measures-uncov")) { state.seMeasuresOnlyUncov = !state.seMeasuresOnlyUncov; render(false); return; }

    // Inspect button (check BEFORE card/board pick!)
    const insp = t.closest("[data-inspect]");
    if (insp) { openInspector({ type: "entity", id: insp.dataset.inspect }); return; }

    // Matrix cell inspect
    const cellBtn = t.closest("[data-cell-fr][data-cell-dp]");
    if (cellBtn) { openInspector({ type: "cell", fr: cellBtn.dataset.cellFr, dp: cellBtn.dataset.cellDp }); return; }

    // Board card selection (cross-column trace highlight)
    const bPick = t.closest("[data-board-pick]");
    if (bPick) {
      const id = bPick.dataset.boardPick;
      state.boardSelectedId = state.boardSelectedId === id ? null : id;
      if (!state.boardSelectedId) state.boardLinkedOnly = false;
      render(false); return;
    }
    const colTog = t.closest("[data-board-col-toggle]");
    if (colTog) {
      const k = colTog.dataset.boardColToggle;
      if (state.boardHiddenCols.has(k)) state.boardHiddenCols.delete(k); else state.boardHiddenCols.add(k);
      render(false); return;
    }
    if (t.closest("#board-linked-only")) { state.boardLinkedOnly = !state.boardLinkedOnly; render(false); return; }
    if (t.closest("#board-clear-sel")) { state.boardSelectedId = null; state.boardLinkedOnly = false; render(false); return; }
    if (t.closest("#board-alt-dps")) { state.boardShowAltDps = !state.boardShowAltDps; render(false); return; }
    if (t.closest("#board-show-all-cols")) { state.boardHiddenCols.clear(); render(false); return; }

    // Tree left-list card click -> center node on canvas
    const tFocus = t.closest("[data-tree-focus]");
    if (tFocus) {
      state.treeFocusId = tFocus.dataset.treeFocus;
      document.querySelectorAll(".tree-list-scroll .b-card").forEach((el) => el.classList.toggle("is-active", el.dataset.treeFocus === state.treeFocusId));
      centerNodeOnCanvas(state.treeFocusId);
      return;
    }

    // Matrix column header -> blast radius
    const mxDp = t.closest("[data-mx-dp]");
    if (mxDp) {
      const did = mxDp.dataset.mxDp;
      state.mxImpactDp = state.mxImpactDp === did ? null : did;
      render(false);
      openInspector({ type: "entity", id: did });
      return;
    }
    const openMx = t.closest("[data-open-matrix]");
    if (openMx) {
      state.view = "matrix";
      state.mxMode = "fr_dp";
      const sc = openMx.dataset.openMatrix;
      if (sc === "master") state.mxDepth = "leaves";
      else { state.mxDepth = "direct"; state.mxScope = sc; }
      if (openMx.dataset.mxDisplay) state.mxDisplay = openMx.dataset.mxDisplay;
      window.scrollTo(0, 0); render(true); return;
    }
    const openSe = t.closest("[data-open-se]");
    if (openSe) { state.view = "se"; state.seTab = openSe.dataset.openSe; window.scrollTo(0, 0); render(true); return; }

    // Navigation
    const navBtn = t.closest(".nav-item[data-view]");
    if (navBtn) { state.view = navBtn.dataset.view; document.getElementById("rail").classList.remove("open"); window.scrollTo(0, 0); render(true); return; }
    const gotoBtn = t.closest("[data-goto]");
    if (gotoBtn) { state.view = gotoBtn.dataset.goto; window.scrollTo(0, 0); render(true); return; }
    const ctxBtn = t.closest("[data-set-ctx]");
    if (ctxBtn) { if (DATA.snapshots[ctxBtn.dataset.setCtx]) { state.ctxKey = ctxBtn.dataset.setCtx; render(false); } return; }

    const mapClick = (attr, key, push = false) => {
      const el = t.closest(`[${attr}]`);
      if (!el) return false;
      state[key] = el.getAttribute(attr);
      if (key === "riskTier") state.riskCode = "all";
      render(push); return true;
    };
    if (mapClick("data-se-tab", "seTab", true)) return;
    if (mapClick("data-mx-display", "mxDisplay")) return;
    if (mapClick("data-rtm-filter", "rtmFilter")) return;
    if (mapClick("data-dec-filter", "decFilter")) return;
    if (mapClick("data-risk-tier", "riskTier")) return;
    if (mapClick("data-risk-code", "riskCode")) return;

    if (t.closest("#mx-toggle-compact")) { state.mxCompact = !state.mxCompact; render(false); return; }
    if (t.closest("#mx-clear-impact")) { state.mxImpactDp = null; render(false); return; }
    if (t.closest("#rtm-export-csv")) { exportRtmCsv(); return; }
    if (t.closest("#export-json-btn")) { exportModelJson(); return; }
    if (t.closest("#print-btn")) { window.print(); return; }

    // Drawer
    if (t.closest("#drawer-close") || t.id === "drawer-backdrop") { closeInspector(); return; }
    if (t.closest("#drawer-back") && state.drawerStack.length > 1) { state.drawerStack.pop(); openInspector(state.drawerStack[state.drawerStack.length - 1], false); return; }

    // Command palette & guide
    if (t.closest("#open-cmd") || t.closest("#open-cmd-mobile")) { state.cmdOpen = true; state.cmdIndex = 0; document.getElementById("cmd-modal").hidden = false; const inp = document.getElementById("cmd-input"); inp.value = ""; renderCmdResults(); inp.focus(); return; }
    if (t.id === "cmd-modal") { closeCmd(); return; }
    const pick = t.closest("[data-cmd-pick]");
    if (pick) { pickCmd(pick.dataset.cmdPick); return; }
    if (t.closest("#open-guide") || t.closest("#open-guide-top")) { state.guideOpen = true; document.getElementById("guide-modal").hidden = false; return; }
    if (t.closest("#close-guide") || t.id === "guide-modal") { state.guideOpen = false; document.getElementById("guide-modal").hidden = true; return; }
    if (t.closest("#menu-btn")) { document.getElementById("rail").classList.toggle("open"); return; }
  });

  document.getElementById("cmd-input").addEventListener("input", () => { state.cmdIndex = 0; renderCmdResults(); });
  document.addEventListener("keydown", (e) => {
    const inField = ["INPUT", "TEXTAREA", "SELECT"].includes(document.activeElement?.tagName);
    if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === "k") {
      e.preventDefault();
      if (state.cmdOpen) closeCmd();
      else { state.cmdOpen = true; state.cmdIndex = 0; document.getElementById("cmd-modal").hidden = false; const inp = document.getElementById("cmd-input"); inp.value = ""; renderCmdResults(); inp.focus(); }
      return;
    }
    if (e.key === "Escape") {
      if (state.cmdOpen) { closeCmd(); return; }
      if (state.guideOpen) { state.guideOpen = false; document.getElementById("guide-modal").hidden = true; return; }
      if (state.drawerStack.length) { closeInspector(); return; }
    }
    if (state.cmdOpen) {
      const hits = state.cmdHits || [];
      if (e.key === "ArrowDown" && hits.length) { e.preventDefault(); state.cmdIndex = (state.cmdIndex + 1) % hits.length; renderCmdResults(); }
      else if (e.key === "ArrowUp" && hits.length) { e.preventDefault(); state.cmdIndex = (state.cmdIndex - 1 + hits.length) % hits.length; renderCmdResults(); }
      else if (e.key === "Enter" && hits[state.cmdIndex]) { e.preventDefault(); pickCmd(hits[state.cmdIndex].id); }
      return;
    }
    if (!inField) {
      if (e.key === "/") { e.preventDefault(); state.cmdOpen = true; document.getElementById("cmd-modal").hidden = false; const inp = document.getElementById("cmd-input"); inp.value = ""; renderCmdResults(); inp.focus(); }
      else if (e.key === "?") { e.preventDefault(); state.guideOpen = true; document.getElementById("guide-modal").hidden = false; }
      else if (/^[1-9]$/.test(e.key) && Number(e.key) <= VIEWS.length) {
        state.view = VIEWS[Number(e.key) - 1].id;
        window.scrollTo(0, 0); render(true);
      }
    }
  });

  window.addEventListener("hashchange", () => { applyHash(); render(false); });
  window.addEventListener("popstate", () => { applyHash(); render(false); });

  // -------------------------------------------------------------------------
  // 9. Right Slide-Out Source Panel (raw .ad.hcl text from payload source_texts)
  // -------------------------------------------------------------------------
  const SOURCE_TEXTS = new Map((Array.isArray(DATA.source_texts) ? DATA.source_texts : []).map((s) => [s.file, s.text]));
  const srcPanel = { open: false, file: "", start: 0, end: 0, opener: null };

  // Draw the shown file as numbered lines. The text goes in through text nodes only, never as markup.
  function renderSource() {
    const code = document.getElementById("src-code");
    const text = SOURCE_TEXTS.get(srcPanel.file);
    document.getElementById("src-file").value = srcPanel.file;
    document.getElementById("src-range").textContent = !srcPanel.start ? "" : (srcPanel.end > srcPanel.start ? `Lines ${srcPanel.start}–${srcPanel.end}` : `Line ${srcPanel.start}`);
    if (text === undefined) {
      const note = document.createElement("div");
      note.className = "src-empty";
      note.textContent = `This page holds no source text for ${srcPanel.file || "this record"}.`;
      code.replaceChildren(note);
      return;
    }
    const lines = text.split("\n");
    if (lines.length > 1 && lines[lines.length - 1] === "") lines.pop();
    const frag = document.createDocumentFragment();
    lines.forEach((line, i) => {
      const el = document.createElement("span");
      el.className = i + 1 >= srcPanel.start && i + 1 <= srcPanel.end ? "src-line hl" : "src-line";
      el.textContent = line.endsWith("\r") ? line.slice(0, -1) : line;
      frag.append(el);
    });
    code.replaceChildren(frag);
    const first = code.querySelector(".src-line.hl");
    document.getElementById("src-body").scrollTop = first ? Math.max(0, first.offsetTop - 48) : 0;
  }

  function openSource(file, start, end, opener) {
    srcPanel.file = file;
    srcPanel.start = start > 0 ? start : 0;
    srcPanel.end = Math.max(end > 0 ? end : 0, srcPanel.start);
    srcPanel.opener = opener;
    srcPanel.open = true;
    const panel = document.getElementById("src-panel");
    panel.inert = false;
    panel.classList.add("open");
    panel.setAttribute("aria-hidden", "false");
    renderSource();
    document.getElementById("src-close").focus({ preventScroll: true });
  }

  function closeSource() {
    srcPanel.open = false;
    const panel = document.getElementById("src-panel");
    panel.classList.remove("open");
    panel.setAttribute("aria-hidden", "true");
    panel.inert = true;
    const back = srcPanel.opener;
    srcPanel.opener = null;
    if (back && back.isConnected) back.focus({ preventScroll: true });
  }

  document.getElementById("src-file").replaceChildren(...[...SOURCE_TEXTS.keys()].map((file) => {
    const option = document.createElement("option");
    option.value = file;
    option.textContent = file;
    return option;
  }));
  if (SOURCE_TEXTS.size === 0) document.getElementById("open-source-top").style.display = "none";
  document.getElementById("src-file").addEventListener("change", (e) => { srcPanel.file = e.target.value; srcPanel.start = srcPanel.end = 0; renderSource(); });
  document.addEventListener("click", (e) => {
    const link = e.target.closest("[data-src-file]");
    if (link) { openSource(link.dataset.srcFile, Number(link.dataset.srcLine), Number(link.dataset.srcEnd), link); return; }
    const top = e.target.closest("#open-source-top");
    if (top) { openSource(srcPanel.file || SOURCE_TEXTS.keys().next().value, srcPanel.start, srcPanel.end, top); return; }
    if (e.target.closest("#src-close")) closeSource();
  });
  // Capturing, so that Escape closes the panel before the shell sees it.
  document.addEventListener("keydown", (e) => {
    if (srcPanel.open && e.key === "Escape") { e.preventDefault(); e.stopImmediatePropagation(); closeSource(); }
  }, true);

  // -------------------------------------------------------------------------
  // 10. Color Theme (light and dark token sets, saved choice, top-bar switch)
  // -------------------------------------------------------------------------
  const THEME_KEY = "adhcl.workbench.theme";
  const darkScheme = window.matchMedia ? window.matchMedia("(prefers-color-scheme: dark)") : null;
  let printTheme = "";

  // Browser storage can be unavailable, for example in a sandboxed frame; then the choice lasts for the open page.
  function savedTheme() {
    try { const v = localStorage.getItem(THEME_KEY); return v === "dark" || v === "light" ? v : ""; } catch { return ""; }
  }

  function applyTheme(theme) {
    document.documentElement.dataset.theme = theme;
    TOKEN_VALUES.clear();
    document.getElementById("theme-toggle").setAttribute("aria-pressed", String(theme === "dark"));
  }

  function toggleTheme() {
    const next = document.documentElement.dataset.theme === "dark" ? "light" : "dark";
    try { localStorage.setItem(THEME_KEY, next); } catch { /* the choice lasts for the open page */ }
    applyTheme(next);
    render(false);
  }

  applyTheme(savedTheme() || (darkScheme && darkScheme.matches ? "dark" : "light"));
  document.getElementById("theme-toggle").addEventListener("click", toggleTheme);
  if (darkScheme && darkScheme.addEventListener) {
    darkScheme.addEventListener("change", (e) => { if (!savedTheme()) { applyTheme(e.matches ? "dark" : "light"); render(false); } });
  }
  // Printing uses the light theme, including the token colors that SVG drawings resolved.
  window.addEventListener("beforeprint", () => {
    if (document.documentElement.dataset.theme !== "dark") return;
    printTheme = "dark";
    applyTheme("light");
    render(false);
  });
  window.addEventListener("afterprint", () => {
    if (!printTheme) return;
    applyTheme(printTheme);
    printTheme = "";
    render(false);
  });

  paintShell();
  applyHash();
  render(false);
})();
