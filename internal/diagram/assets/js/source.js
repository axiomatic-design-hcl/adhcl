/* The source panel: the text of the .ad.hcl files, with the lines of the selection. */
function written_as(r) {
  const f = FILES[r.file];
  if (!f || !r.line) return "";
  const src = f.split("\n").slice(r.line - 1, r.end_line).join("\n").replace(
    /^  (?=criterion)/,
    "",
  );
  return `<details><summary>As written in ${
    esc(r.file)
  }, line ${r.line}</summary><pre>${
    esc(src)
  }</pre><button class="act" data-source>Open in the full spec</button></details>`;
}
const TOK =
  /(#[^\n]*|\/\/[^\n]*)|("(?:\\.|[^"\\\n])*")|\b((?:source|stakeholder|need|constraint|assumption|context|workload|state|fr|dp|pv|module|flow|scenario|coupling|decision|design)\.\w+(?:\.\w+\.\w+)?)\b|^([a-z_]+)( +"(\w+)")?(?=[^=\n]*\{)|^([ \t]+[a-z_]+)(?=\s*=|[ "\w]*\{)|\b(true|false|null|\d+(?:\.\d+)?)\b/gm;
const paint = (t) => {
  let o = "", i = 0;
  for (const m of t.matchAll(TOK)) {
    o += esc(t.slice(i, m.index));
    i = m.index + m[0].length;
    const [all, cm, st, rf, bk, lb, ln, at] = m;
    o += cm
      ? `<i class="c">${esc(cm)}</i>`
      : st
      ? `<i class="s">${esc(st)}</i>`
      : rf
      ? (R[rf] ? `<button class="ref" data-go="${rf}">${rf}</button>` : esc(rf))
      : bk
      ? (R[bk + "." + ln]
        ? `<button class="blk0" data-go="${bk}.${ln}"><b>${bk}</b><i class="s">${
          esc(lb)
        }</i></button>`
        : `<b>${bk}</b><i class="s">${esc(lb || "")}</i>`)
      : at
      ? `<i class="a">${at}</i>`
      : `<i class="n">${esc(all)}</i>`;
  }
  return o + esc(t.slice(i));
};
const painted = {};
let shownFile = null;
function specPane() {
  const p = parts(S.sel);
  const r = p
    ? (R[p[0]].type === "dp" && R[p[1]].type === "fr"
      ? written(...p)[0]
      : [...arr(R[p[0]].direct_needs), ...arr(R[p[0]].realizes)].includes(p[1])
      ? R[p[0]]
      : null)
    : R[S.sel];
  if (r?.file && FILES[r.file]) shownFile = r.file;
  shownFile ??= D.design.file;
  const source = FILES[shownFile].replace(/\n$/, "");
  const lines = (painted[shownFile] ??= paint(source)).split("\n"),
    hit = r?.file === shownFile && r.line;
  return `<div class="stick"><div class="pbar">${
    S.depth > 0 ? "<button data-back>Back</button>" : "<span></span>"
  }<button data-spec>Hide the spec</button></div>
  <div class="sph"><label for="file">Spec file</label><select id="file">${
    Object.keys(FILES).map((f) =>
      `<option ${f === shownFile ? "selected" : ""}>${esc(f)}</option>`
    ).join("")
  }</select><p class="muted">${
    S.sel && !hit
      ? "The spec has no block for this selection."
      : hit
      ? `Lines ${r.line} to ${r.end_line} describe your selection. Select a name to follow it.`
      : "Select anything on the page to jump to its lines, or a name here to follow it."
  }</p></div></div>
  <div class="code">${
    lines.map((l, i) =>
      `<div class="ln ${
        hit && i + 1 >= r.line && i + 1 <= r.end_line ? "cur" : ""
      }"><span>${i + 1}</span><code>${l}</code></div>`
    ).join("")
  }</div>`;
}

function showSource() {
  const pane = $("#panel");
  pane.innerHTML = specPane();
  const line = $(".cur", pane);
  pane.scrollTop = line
    ? line.offsetTop - $(".stick", pane).offsetHeight - 24
    : 0;
}
function toggleSource(on) {
  S.src = on;
  redrawInPlace();
  if (!on) $("#spec").focus({ preventScroll: true });
}
ACTIONS.spec = () => toggleSource(!S.src);
ACTIONS.source = () => toggleSource(true);
ACTIONS.file = (file) => {
  shownFile = file;
  S.sel = null;
  toggleSource(true);
};
CHANGES.file = (file) => {
  shownFile = file;
  S.sel = null;
  render();
};
