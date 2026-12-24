/* Shared drawing tools of the box-and-edge diagrams: two layouts, the SVG markup, and a
   viewport with pan, zoom, fit, and PNG export. */

/* ---------- layouts ---------- */
const BOX = { w: 236, h: 62, gap: 16, step: 66, pad: 24 };

/* An outline tree: a parent sits level with its first child, so that a large tree reads from
   its corner. across: roots at the left. */
function layoutTree(root, across) {
  const nodes = [], edges = [];
  const along = across ? BOX.w + BOX.step : BOX.h + BOX.step;
  const side = (across ? BOX.h : BOX.w) + BOX.gap;
  let next = 0;
  (function place(node, depth) {
    const below = arr(node.children).map((c) => place(c, depth + 1));
    const at = below.length ? below[0].at : next++ * side;
    const x = BOX.pad + (across ? depth * along : at);
    const y = BOX.pad + (across ? at : depth * along);
    const placed = { ...node, at, x, y, w: BOX.w, h: BOX.h };
    nodes.push(placed);
    below.forEach((b) => edges.push({ from: placed, to: b, across }));
    return placed;
  })(root, 0);
  return { nodes, edges, start: nodes.at(-1), ...extent(nodes) };
}

/* Columns of boxes, one under the other, joined by the given links. */
function layoutLanes(lanes, links) {
  const nodes = [], heads = [], at = {};
  let x = BOX.pad;
  for (const lane of lanes.filter((l) => l.items.length)) {
    heads.push({ x, y: BOX.pad + 4, text: lane.title });
    lane.items.forEach((item, i) => {
      const y = BOX.pad + 22 + i * (BOX.h + BOX.gap);
      nodes.push(at[item.id] = { ...item, x, y, w: BOX.w, h: BOX.h });
    });
    x += BOX.w + BOX.step + 24;
  }
  const edges = links.filter((l) => at[l.from] && at[l.to]).map((l) => ({
    ...l,
    from: at[l.from],
    to: at[l.to],
    curved: true,
  }));
  return { nodes, edges, heads, start: nodes[0], ...extent(nodes) };
}
const extent = (nodes) => ({
  width: Math.max(320, ...nodes.map((n) => n.x + n.w)) + BOX.pad,
  height: Math.max(160, ...nodes.map((n) => n.y + n.h)) + BOX.pad,
});

/* ---------- markup ---------- */
/* Colors are resolved here, so that an exported picture keeps them. */
const TONE = {
  plain: ["--sheet", "--line2", "--ink"],
  what: ["--what-bg", "--what", "--what"],
  how: ["--how-bg", "--how", "--how"],
  warn: ["--prem-bg", "--prem", "--prem"],
  bad: ["--back-bg", "--back", "--back"],
};
const cut = (s, n) => s.length > n ? s.slice(0, n - 1).trimEnd() + "…" : s;
const svgText = (x, y, size, weight, fill, s) =>
  `<text x="${x}" y="${y}" font-family="system-ui,sans-serif" font-size="${size}" font-weight="${weight}" fill="${
    tok(fill)
  }">${esc(s)}</text>`;

function edgePath(e) {
  const a = e.from, b = e.to;
  if (e.curved) {
    const right = a.x < b.x;
    const x1 = right ? a.x + a.w : a.x, x2 = right ? b.x - 5 : b.x + b.w + 5;
    const y1 = a.y + a.h / 2, y2 = b.y + b.h / 2, m = (x1 + x2) / 2;
    return `M${x1} ${y1}C${m} ${y1} ${m} ${y2} ${x2} ${y2}`;
  }
  if (e.across) {
    const x1 = a.x + a.w, x2 = b.x - 5, m = (x1 + x2) / 2;
    return `M${x1} ${a.y + a.h / 2}H${m}V${b.y + b.h / 2}H${x2}`;
  }
  const y1 = a.y + a.h, y2 = b.y - 5, m = (y1 + y2) / 2;
  return `M${a.x + a.w / 2} ${y1}V${m}H${b.x + b.w / 2}V${y2}`;
}
function nodeMarkup(n) {
  const [fill, stroke, ink] = TONE[n.tone || "plain"];
  const go = n.go
    ? `class="node" data-go="${esc(n.go)}" tabindex="0" role="button"`
    : "";
  const box =
    `<rect x="${n.x}" y="${n.y}" width="${n.w}" height="${n.h}" rx="7" fill="${
      tok(fill)
    }" stroke="${tok(stroke)}" stroke-width="1.3" ${
      n.stub ? 'stroke-dasharray="5 4"' : ""
    }/>`;
  if (n.sign) {
    const c = n.x + n.h / 2;
    return `<g ${go}><title>${
      esc(n.title)
    }</title>${box}<circle cx="${c}" cy="${n.y + n.h / 2}" r="17" fill="${
      tok(stroke)
    }"/><text x="${c}" y="${
      n.y + n.h / 2 + 6
    }" text-anchor="middle" font-family="system-ui,sans-serif" font-size="17" font-weight="700" fill="${
      tok("--on")
    }">${esc(n.sign)}</text>${
      svgText(n.x + n.h, n.y + 27, 13, 650, "--ink", cut(n.title, 23))
    }${svgText(n.x + n.h, n.y + 45, 12, 400, "--ink2", cut(n.note, 28))}</g>`;
  }
  return `<g ${go}><title>${esc(n.full || n.title)}</title>${box}${
    svgText(n.x + 11, n.y + 18, 11, 650, ink, cut(n.kind, 36))
  }${svgText(n.x + 11, n.y + 35, 13, 600, "--ink", cut(n.title, 30))}${
    svgText(n.x + 11, n.y + 51, 11.5, 400, "--ink2", cut(n.note || "", 34))
  }</g>`;
}
const drawing = (l) =>
  arr(l.heads).map((h) => svgText(h.x, h.y, 12, 650, "--ink2", h.text)).join(
    "",
  ) + l.edges.map((e) =>
    `<path d="${edgePath(e)}" fill="none" stroke="${
      tok(e.color || "--line2")
    }" stroke-width="1.4" ${
      e.curved ? 'stroke-dasharray="5 3"' : ""
    } marker-end="url(#cv-arrow)"/>`
  ).join("") + l.nodes.map(nodeMarkup).join("");

/* ---------- viewport ---------- */
const CV = { x: 0, y: 0, k: 1, layout: null };
const canvasView = (label, layout, file) => {
  CV.next = { layout, file };
  const b = (act, t, title) =>
    `<button data-cv="${act}" aria-label="${title}" title="${title}">${t}</button>`;
  return `<div class="canvas"><div class="cvbar" role="toolbar" aria-label="Diagram controls">${
    b("in", "+", "Zoom in")
  }${b("out", "−", "Zoom out")}<span id="cv-zoom"></span>${
    b("one", "100%", "Show at full size")
  }${b("fit", "Fit", "Fit the whole diagram")}${
    b("png", "Save as PNG", "Save the diagram as a PNG picture")
  }</div><div class="cvport" id="cv-port" tabindex="0" role="group" aria-label="${
    esc(label)
  }. Drag or use the arrow keys to move, scroll or use + and − to zoom."><svg id="cv-svg"><defs><marker id="cv-arrow" viewBox="0 0 10 10" refX="8" refY="5" markerWidth="7" markerHeight="7" orient="auto"><path d="M0 1.5L9 5L0 8.5z" fill="${
    tok("--ink3")
  }"/></marker></defs><g id="cv-g">${drawing(layout)}</g></svg></div></div>`;
};
function moveCanvas() {
  $("#cv-g").setAttribute(
    "transform",
    `translate(${CV.x.toFixed(1)},${CV.y.toFixed(1)}) scale(${
      CV.k.toFixed(3)
    })`,
  );
  $("#cv-zoom").textContent = Math.round(CV.k * 100) + "%";
}
function zoomCanvas(k, px, py) {
  const port = $("#cv-port"), next = Math.min(2.5, Math.max(0.1, k));
  const x = px ?? port.clientWidth / 2, y = py ?? port.clientHeight / 2;
  CV.x = x - (x - CV.x) * next / CV.k;
  CV.y = y - (y - CV.y) * next / CV.k;
  CV.k = next;
  moveCanvas();
}
/* Fit everything. When that is too small to read, start at the first box instead. */
function fitCanvas(readable) {
  const port = $("#cv-port"), { width, height, start } = CV.layout;
  const w = port.clientWidth, h = port.clientHeight;
  CV.k = Math.min(w / width, h / height, 1);
  CV.x = (w - width * CV.k) / 2;
  CV.y = Math.max(0, (h - height * CV.k) / 2);
  if (readable && CV.k < 0.6 && start) {
    CV.k = 0.85;
    CV.x = width * CV.k < w
      ? (w - width * CV.k) / 2
      : Math.min(0, 20 - start.x * CV.k);
    CV.y = height * CV.k < h || start.y * CV.k < h / 2
      ? 0
      : h / 2 - (start.y + start.h / 2) * CV.k;
  }
  moveCanvas();
}
function wireCanvas() {
  const port = $("#cv-port");
  if (!port) return;
  Object.assign(CV, CV.next);
  fitCanvas(true);
  let from = null, moved = false;
  port.addEventListener("pointerdown", (e) => {
    from = [e.clientX - CV.x, e.clientY - CV.y, e.clientX, e.clientY];
    moved = false;
  });
  port.addEventListener("pointermove", (e) => {
    if (!from) return;
    if (!moved && Math.hypot(e.clientX - from[2], e.clientY - from[3]) < 4) {
      return;
    }
    if (!moved) port.setPointerCapture(e.pointerId);
    moved = true;
    CV.x = e.clientX - from[0];
    CV.y = e.clientY - from[1];
    moveCanvas();
  });
  const drop = () => from = null;
  port.addEventListener("pointerup", drop);
  port.addEventListener("pointercancel", drop);
  /* The end of a drag is not a click on the box under the pointer. */
  port.addEventListener("click", (e) => {
    if (moved) e.stopPropagation();
    moved = false;
  }, true);
  port.addEventListener("wheel", (e) => {
    e.preventDefault();
    const r = port.getBoundingClientRect();
    zoomCanvas(
      CV.k * (e.deltaY < 0 ? 1.12 : 0.89),
      e.clientX - r.left,
      e.clientY - r.top,
    );
  }, { passive: false });
  port.addEventListener("keydown", (e) => {
    const step = {
      ArrowLeft: [60, 0],
      ArrowRight: [-60, 0],
      ArrowUp: [0, 60],
      ArrowDown: [0, -60],
    }[e.key];
    if (step) {
      CV.x += step[0];
      CV.y += step[1];
      moveCanvas();
    } else if (e.key === "+" || e.key === "=") zoomCanvas(CV.k * 1.2);
    else if (e.key === "-") zoomCanvas(CV.k / 1.2);
    else if (e.key === "0") fitCanvas();
    else if ((e.key === "Enter" || e.key === " ") && e.target.dataset.go) {
      pick(e.target.dataset.go);
    } else return;
    e.preventDefault();
  });
}
const markCanvas = () =>
  $$("#cv-g .node").forEach((n) =>
    n.classList.toggle("sel", n.dataset.go === S.sel)
  );
ACTIONS.cv = (act) => {
  if (act === "in") zoomCanvas(CV.k * 1.2);
  if (act === "out") zoomCanvas(CV.k / 1.2);
  if (act === "one") zoomCanvas(1);
  if (act === "fit") fitCanvas();
  if (act === "png") exportPng();
};

function exportPng() {
  const { width, height } = CV.layout;
  const ns = "http://www.w3.org/2000/svg";
  const svg = document.createElementNS(ns, "svg");
  svg.setAttribute("width", width);
  svg.setAttribute("height", height);
  svg.append(
    $("#cv-svg defs").cloneNode(true),
    $("#cv-g").cloneNode(true),
  );
  svg.lastChild.removeAttribute("transform");
  const text = new XMLSerializer().serializeToString(svg);
  const url = URL.createObjectURL(new Blob([text], { type: "image/svg+xml" }));
  const image = new Image();
  image.onload = () => {
    const k = Math.min(2, 8192 / Math.max(width, height));
    const canvas = document.createElement("canvas");
    canvas.width = Math.round(width * k);
    canvas.height = Math.round(height * k);
    const c = canvas.getContext("2d");
    c.fillStyle = tok("--sheet");
    c.fillRect(0, 0, canvas.width, canvas.height);
    c.scale(k, k);
    c.drawImage(image, 0, 0);
    URL.revokeObjectURL(url);
    save(CV.file, canvas.toDataURL("image/png"));
  };
  image.src = url;
}
