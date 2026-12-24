/* The explanations of the six systems engineering diagrams, and the three of them that are
   box-and-edge drawings: requirement diagram, measures tree, and module junctions. */
const ABOUT = {
  requirements: [
    "The requirements of one part of the design, with everything that is linked to them: who asks, which limits apply, what satisfies them, and what checks them. Systems engineers call this a requirement diagram.",
    "Follow an arrow from a box to the thing that it supports. A dashed box marks a missing link.",
    "Systems engineers, testers, and people who review one requirement at a time.",
  ],
  measures: [
    "Every acceptance criterion, under the requirement that declares it. When a criterion is allocated from a larger one, it hangs under that one instead.",
    "Read from a requirement to its criteria. A red box has no check yet. “Not measurable” means that the criterion has no number to test.",
    "Testers and product people who agree on when a requirement is met.",
  ],
  junctions: [
    "How the parts of each level combine. S (summation): the parts are independent. C (control): settle the parts in the design order. F (feedback): the parts adjust each other. A question mark means that the matrix of that level is unresolved.",
    "Start at the design and follow the lines to its parts. Each part that has a level of its own leads to the next junction.",
    "Architects and leads who plan how parts come together.",
  ],
  zigzag: [
    "The functional decomposition of the design. Systems engineers call this a functional decomposition tree.",
    "Read a row from left to right: a requirement and the parameter that answers it. Then follow the line down and back to the left, to the smaller requirements that the parameter raises.",
    "Anyone who wants the whole design in one place.",
  ],
  trace: [
    "A requirements traceability matrix. It links each requirement to the part that answers it, the place in the code, and the checks.",
    "Read one row at a time. “Not written” means that the spec has no such link. The CSV file has one row for each acceptance criterion.",
    "Engineers who look for code, and auditors who look for proof that nothing is missing.",
  ],
  modules: [
    "A module structure diagram. A box around modules is a larger module that contains them.",
    "An arrow points to what a module depends on. Select a module to see its inputs, outputs, and rules.",
    "Engineers who build, split, or change modules.",
  ],
};
const about = (key) => {
  const [what, how, who] = ABOUT[key];
  return `<details class="abt"><summary>About this diagram</summary><dl><dt>What it shows</dt><dd>${what}</dd><dt>How to read it</dt><dd>${how}</dd><dt>Who uses it</dt><dd>${who}</dd></dl></details>`;
};
const alias = (id) => R[id].alias || "";
const kindLine = (t, id) => t + (alias(id) ? " " + alias(id) : "");
Object.assign(S, { req: null, one: null, down: false, unchecked: false });

/* ---------- requirement diagram ---------- */
const requirementFocus = () => {
  const out = [];
  const loop = SCOPES.map(scope).find((s) => s.loops.length);
  if (loop) {
    out.push({
      key: "loop",
      label: "The loop",
      frs: loop.frs.filter((f) =>
        dpsFor(f).some((d) => loop.loops[0].includes(d))
      ),
    });
  }
  for (const b of D.nav.branches) {
    out.push({
      key: b.fr,
      label: `${esc(alias(b.fr))} ${esc(name(b.fr))}`,
      frs: b.frs,
    });
  }
  const one = S.one || D.nav.default_single_fr;
  if (one) out.push({ key: "one", label: "One requirement", frs: [one] });
  return out;
};
function requirementDrawing(frs) {
  const lanes = {
    who: [],
    why: [],
    what: [],
    how: [],
    check: [],
  };
  const links = [], seen = new Set();
  const put = (lane, item) => {
    if (!seen.has(item.id)) lanes[lane].push(item);
    seen.add(item.id);
  };
  const box = (id, kind, title, tone, note) => ({
    id,
    go: id,
    kind,
    title,
    tone,
    note,
    full: text(R[id]),
  });
  const stub = (lane, f, title) => {
    put(lane, {
      id: f + lane,
      kind: "Missing",
      title,
      tone: "bad",
      stub: true,
    });
    links.push({ from: f + lane, to: f, color: "--back" });
  };
  for (const f of frs) {
    const cs = R[f].criteria;
    put(
      "what",
      box(f, kindLine("«requirement»", f), name(f), "what", R[f].statement),
    );
    const needs = needsOf(f).list;
    for (const n of needs) {
      put("why", box(n, "«deriveReqt» need", name(n), "plain", R[n].statement));
      links.push({ from: n, to: f, color: "--ink3" });
      const s = R[n].stakeholder;
      if (s) {
        put("who", box(s, "«trace» stakeholder", name(s), "plain", R[s].role));
        links.push({ from: s, to: n, color: "--line2" });
      }
    }
    if (!needs.length) stub("why", f, "No need is linked");
    for (const c of R[f].bounded_by) {
      put(
        "why",
        box(c, "«bounded_by» constraint", name(c), "warn", R[c].statement),
      );
      links.push({ from: c, to: f, color: "--prem" });
    }
    for (const d of dpsFor(f)) {
      put(
        "how",
        box(d, kindLine("«satisfy»", d), name(d), "how", R[d].responsibility),
      );
      links.push({ from: d, to: f, color: "--how" });
    }
    if (!dpsFor(f).length) stub("how", f, "No design parameter");
    for (const c of cs) {
      const by = verifiedBy(c.id);
      put(
        "how",
        box(
          c.id,
          "«refine» criterion",
          name(c.id),
          by.length ? "plain" : "bad",
          critText(c),
        ),
      );
      links.push({ from: c.id, to: f, color: "--what" });
      for (const s of by) {
        put(
          "check",
          box(
            s.id,
            "«verify» scenario",
            name(s.id),
            "plain",
            s.description || s.kind,
          ),
        );
        links.push({ from: s.id, to: c.id, color: "--ink3" });
      }
      if (!by.length) {
        put("check", {
          id: c.id + "check",
          kind: "Missing",
          title: "No scenario checks this",
          tone: "bad",
          stub: true,
        });
        links.push({ from: c.id + "check", to: c.id, color: "--back" });
      }
    }
  }
  return layoutLanes([
    { title: "People", items: lanes.who },
    { title: "Needs and limits", items: lanes.why },
    { title: "Requirements", items: lanes.what },
    { title: "Parameters and criteria", items: lanes.how },
    { title: "Checks", items: lanes.check },
  ], links);
}
view("requirements", {
  label: "Requirement diagram",
  has: () => D.active_fr_ids.length,
  fixed: true,
  mark: markCanvas,
  draw() {
    const list = requirementFocus();
    const at = list.find((p) => p.key === S.req) || list[0];
    const pickOne = at.key === "one"
      ? `<div class="pickr"><label for="one">Requirement</label><select id="one">${
        byRank("fr", D.active_fr_ids).map((f) =>
          `<option value="${f}" ${f === at.frs[0] ? "selected" : ""}>${
            esc(alias(f))
          } ${esc(cut(R[f].statement, 90))}</option>`
        ).join("")
      }</select></div>`
      : "";
    $("#view").innerHTML =
      `<div class="lead"><h2>What each requirement is linked to</h2><p>Where a requirement comes from, what satisfies it, and what checks it.</p>${
        about("requirements")
      }</div>${
        chips(
          "Part of the design",
          list.map((p) => [`data-req="${p.key}"`, p === at, p.label]),
        )
      }${pickOne}${
        canvasView(
          "Requirement diagram",
          requirementDrawing(at.frs),
          "requirement-diagram.png",
        )
      }`;
    wireCanvas();
    markCanvas();
  },
});
ACTIONS.req = (key) => {
  S.req = key;
  render();
};
CHANGES.one = (id) => {
  S.one = id;
  render();
};

/* ---------- measures tree ---------- */
function measuresDrawing() {
  const under = {};
  for (const c of CRIT) {
    if (R[c.allocated_from]) (under[c.allocated_from] ??= []).push(c);
  }
  const keep = (n) => !S.unchecked || n.gap || n.children.length;
  const criterion = (c) => {
    const n = verifiedBy(c.id).length;
    return {
      go: c.id,
      gap: !n,
      kind: `${c.predicate ? "Measure" : "Not measurable"}, ${
        n ? plural(n, "check") : "no check"
      }`,
      title: name(c.id),
      note: critText(c),
      full: critText(c),
      tone: n ? "plain" : "bad",
      children: arr(under[c.id]).map(criterion).filter(keep),
    };
  };
  const requirement = (f) => ({
    go: f,
    kind: kindLine("Requirement", f),
    title: name(f),
    note: R[f].statement,
    full: R[f].statement,
    tone: "what",
    children: [
      ...R[f].criteria.filter((c) => applies(c) && !R[c.allocated_from])
        .map(criterion).filter(keep),
      ...dpsFor(f).flatMap((d) => scope(d).frs).map(requirement).filter((n) =>
        n.children.length
      ),
    ],
  });
  const roots = top().frs.map(requirement).filter((n) => n.children.length);
  if (!roots.length) return null;
  return layoutTree(
    roots.length === 1 ? roots[0] : {
      go: D.design.id,
      kind: "Design",
      title: name(D.design.id),
      note: plural(CRIT.length, "criterion", "criteria"),
      children: roots,
    },
    !S.down,
  );
}
const turnChips = (extra = []) =>
  chips("Drawing", [
    ['data-down=""', !S.down, "Left to right"],
    ['data-down="1"', S.down, "Top to bottom"],
    ...extra,
  ]);
ACTIONS.down = (on) => {
  S.down = !!on;
  render();
};
view("measures", {
  label: "Measures",
  has: () => CRIT.length,
  fixed: true,
  mark: markCanvas,
  draw() {
    const gaps = CRIT.length - checked(CRIT.map((c) => c.id));
    const layout = measuresDrawing();
    $("#view").innerHTML =
      `<div class="lead"><h2>How success is measured</h2><p>${
        plural(CRIT.length, "acceptance criterion", "acceptance criteria")
      }. ${gaps ? `${gaps} without a check.` : "Every one has a check."}</p>${
        otherChecks(CRIT.map((c) => c.id))
      }${about("measures")}</div>${
        turnChips(
          gaps
            ? [[
              "data-unchecked",
              S.unchecked,
              `Only without a check (${gaps})`,
            ]]
            : [],
        )
      }${
        layout
          ? canvasView("Measures tree", layout, "measures-tree.png")
          : gapCard("No criterion is left to show.")
      }`;
    wireCanvas();
    markCanvas();
  },
});
ACTIONS.unchecked = () => {
  S.unchecked = !S.unchecked;
  render();
};

/* ---------- module junctions ---------- */
const JUNCTION_TONE = { S: "what", C: "how", F: "bad", "?": "warn" };
const signOf = (m) => m.junction_provisional ? "?" : m.junction;
function junctionDrawing() {
  const level = (p) => {
    const m = matrixOf(p), sign = signOf(m);
    return {
      go: p || D.design.id,
      sign,
      title: p ? name(p) : name(D.design.id),
      note: sign === "?"
        ? `unresolved, so far ${m.junction}`
        : m.classification,
      tone: JUNCTION_TONE[sign],
      children: m.ordered_dps.map(part),
    };
  };
  const part = (d) => {
    if (SNAP.matrices[d]) return level(d);
    const mods = modulesOf(d);
    return mods.length
      ? {
        go: mods[0].id,
        kind: `Module for ${alias(d) || name(d)}`,
        title: mods.map((m) => name(m.id)).join(", "),
        note: name(d),
      }
      : {
        go: d,
        kind: kindLine("Parameter", d),
        title: name(d),
        note: "No module is written",
        stub: true,
      };
  };
  return layoutTree(level(null), !S.down);
}
view("junctions", {
  label: "Junctions",
  has: () => SCOPES.length && ROOT.length,
  fixed: true,
  mark: markCanvas,
  draw() {
    const row = (p) => {
      const m = matrixOf(p), sign = signOf(m);
      return `<tr><td><b>${sign}</b></td><td>${
        p ? ref(p) : ref(D.design.id)
      }</td><td>${human(m.classification)}</td><td>${
        esc(
          sign === "?"
            ? D.guide.classifications.unresolved
            : D.guide.junctions[sign],
        )
      } ${link(`data-focus="${p || ""}"`, "See the matrix")}</td></tr>`;
    };
    $("#view").innerHTML =
      `<div class="lead"><h2>How the parts combine</h2><p>The matrix of each level decides how its parts come together.</p>${
        about("junctions")
      }</div>${turnChips()}${
        canvasView(
          "Module junctions",
          junctionDrawing(),
          "module-junctions.png",
        )
      }<table class="tb jt"><thead><tr><th>Junction</th><th>Level</th><th>Class</th><th>What it means</th></tr></thead><tbody>${
        SCOPES.map(row).join("")
      }</tbody></table>`;
    wireCanvas();
    markCanvas();
  },
});
