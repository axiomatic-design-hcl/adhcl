/* Requirement to code: the traceability table and its CSV file. */
view("trace", {
  label: "Requirement to code",
  has: () => LIVE.length,
  mark: markSel,
  draw() {
    const ds = rowsOf(),
      leaf = ds.filter(isLeaf),
      home = leaf.filter((d) => pvsOf(d).some((p) => p.address)).length;
    const none = '<span class="muted">Not written</span>';
    $("#view").innerHTML =
      `<div class="lead"><h2>From requirement to code</h2><p>Start from a requirement and find the part that answers it, where that part lives, and what checks it. ${home} of ${
        plural(leaf.length, "smallest part")
      } name a place in the code.</p>${otherChecks(CRIT.map((c) => c.id))}${
        about("trace")
      }</div>${branchChips()}<p class="csv">${
        link("data-csv", "Save as CSV")
      }</p>
  <table class="tb tr"><colgroup><col style="width:30%"><col style="width:17%"><col style="width:13%"><col style="width:24%"><col style="width:16%"></colgroup><thead><tr><th>Requirement</th><th>Design parameter</th><th>Module</th><th>Where it lives</th><th>Checked by</th></tr></thead><tbody>${
        ds.map((d) => {
          const f = R[d].controls,
            dep = dpLine(d).length - 1 - (S.br ? dpLine(S.br).length - 1 : 0),
            c = f.flatMap((x) => criteriaOf(x)),
            v = uniq(c.flatMap((x) => verifiedBy(x).map((s) => s.id))),
            k = !isLeaf(d),
            ms = modulesOf(d),
            pv = pvsOf(d);
          return `<tr class="${k ? "par" : ""}"><td style="padding-left:${
            12 + dep * 20
          }px">${
            f.map((x) =>
              `<button class="nm k-fr" data-go="${x}"><b>${
                esc(R[x].alias || "")
              }</b> ${esc(R[x].statement)}</button>`
            ).join("")
          }</td><td>${ref(d)}</td>${
            k && !ms.length && !pv.length
              ? `<td colspan="2" class="muted">In its ${
                plural(kids(d).length, "part")
              } below</td>`
              : `<td>${ms.map((m) => ref(m.id)).join(", ") || none}</td><td>${
                pv.map((p) =>
                  `<button class="ref" data-go="${p.id}"><code>${
                    esc(p.address || name(p.id))
                  }</code></button>`
                ).join("<br>") || none
              }</td>`
          }<td>${v.map((s) => ref(s)).join("<br>")}${
            c.length > checked(c)
              ? `${v.length ? "<br>" : ""}<span class="tag warn">${
                c.length - checked(c)
              } unchecked</span>`
              : c.length
              ? ""
              : none
          }</td></tr>`;
        }).join("")
      }</tbody></table>`;
    markSel();
  },
});

/* One row for each criterion of the shown requirements, and one for a requirement without any. */
function traceCsv() {
  const ids = (l) => l.join("; ");
  const rows = [[
    "Stakeholders",
    "Needs",
    "Requirement",
    "Alias",
    "Statement",
    "Criterion",
    "Accepted when",
    "Design parameters",
    "Modules",
    "Code",
    "Checked by",
    "Has a check",
  ]];
  const frs = D.active_fr_ids.filter((f) =>
    !S.br || dpsFor(f).some((d) => dpLine(d).includes(S.br))
  );
  for (const f of byRank("fr", frs)) {
    const needs = needsOf(f).list, ds = dpsFor(f);
    const cs = R[f].criteria.filter(applies);
    for (const c of cs.length ? cs : [null]) {
      const by = c ? verifiedBy(c.id).map((s) => s.id) : [];
      rows.push([
        ids(uniq(needs.map((n) => R[n].stakeholder).filter(Boolean))),
        ids(needs),
        f,
        R[f].alias || "",
        R[f].statement,
        c ? c.id : "",
        c ? critText(c) : "",
        ids(ds),
        ids(uniq(ds.flatMap(modulesOf).map((m) => m.id))),
        ids(uniq(ds.flatMap(pvsOf).map((p) => p.address).filter(Boolean))),
        ids(by),
        c ? (by.length ? "yes" : "no") : "no criterion",
      ]);
    }
  }
  const cell = (s) => `"${s.replace(/"/g, '""')}"`;
  return rows.map((r) => r.map(cell).join(",")).join("\r\n") + "\r\n";
}
ACTIONS.csv = () =>
  saveText("traceability.csv", "text/csv;charset=utf-8", traceCsv());
ACTIONS.br = (dp) => {
  S.br = dp || null;
  render();
};
