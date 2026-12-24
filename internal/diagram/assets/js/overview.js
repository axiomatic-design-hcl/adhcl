/* The overview: what the system is for, how it answers, and where the design stands. */
function standing() {
  const o = [];
  const bad = SCOPES.filter((p) => scope(p).kind === "coupled"),
    open = SCOPES.filter((p) => scope(p).kind === "unresolved"),
    n = SCOPES.length;
  if (LIVE.length) {
    const loops = SCOPES.flatMap((p) => scope(p).loops).map((l) =>
      l.map((d) => ref(d)).join(" and ")
    );
    o.push([
      "Can the design choices be settled one at a time?",
      [n - bad.length - open.length, n],
      bad.length || open.length
        ? `${
          n === 1
            ? "Not yet."
            : `${
              n - bad.length - open.length
            } of ${n} levels of the design can be settled in an order where a later choice never undoes an earlier one.`
        }${
          loops.length
            ? ` ${n > 1 ? "The exception: " : ""}${
              loops.join("; ")
            } affect each other.`
            : ""
        }${
          open.length
            ? ` ${
              n === 1
                ? "The design has"
                : open.length === 1
                ? "One level has"
                : open.length + " levels have"
            } effects that are not known or not written yet.`
            : ""
        }`
        : `Yes. ${
          n === 1 ? "The design" : `Each of the ${n} levels`
        } can be settled in an order where a later choice never undoes an earlier one.`,
      "design",
      "See the matrix",
    ]);
  }
  if (CRIT.length) {
    const c = checked(CRIT.map((x) => x.id));
    o.push([
      "How would we know that it works?",
      [c, CRIT.length],
      `${c} of ${
        plural(CRIT.length, "acceptance criterion", "acceptance criteria")
      } ${c === 1 ? "has" : "have"} a scenario that checks ${
        c === 1 ? "it" : "them"
      }. The spec describes checks. It does not say whether anyone ran them.${
        otherChecks(CRIT.map((x) => x.id), "span")
      }`,
      "scenarios",
      "See the scenarios",
    ]);
  }
  if (T.assumption.length) {
    const v = T.assumption.filter(unproven).length;
    o.push([
      "What does the design take for granted?",
      [T.assumption.length - v, T.assumption.length],
      `${plural(T.assumption.length, "premise")}. ${
        v
          ? `${v} ${
            v === 1 ? "is" : "are"
          } still to validate, or already found false.`
          : "None is waiting for validation."
      }`,
      "premises",
      "See the premises",
    ]);
  }
  if (T.decision.length) {
    const f = T.decision.filter((d) => !d.provisional).length;
    o.push([
      "Are the choices final?",
      [f, T.decision.length],
      `${provisional()} provisional${
        noEvidence() ? ", and no option has measured evidence yet" : ""
      }.`,
      "decisions",
      "See the options",
    ]);
  }
  if (LIVE.length) {
    const w = LIVE.filter((d) => whyOf(d).length).length;
    o.push([
      "Are the reasons written down?",
      [w, LIVE.length],
      `${w} of ${plural(LIVE.length, "design parameter")} ${
        w === 1 ? "says" : "say"
      } why ${w === 1 ? "it was" : "they were"} chosen.`,
      "zigzag",
      "See the design parameters",
    ]);
  }
  if (T.module.length || T.pv.length) {
    const l = LIVE.filter(isLeaf),
      h = l.filter((d) => modulesOf(d).length || pvsOf(d).length).length;
    o.push([
      "Do we know where each part lives?",
      [h, l.length],
      `${h} of the ${plural(l.length, "smallest part")} name${
        h === 1 ? "s" : ""
      } a module or a place in the code.`,
      "trace",
      "Trace requirements to code",
    ]);
  }
  return o;
}
const DOORS = [[
  "product",
  "Product",
  "What people get, for whom, and what was decided.",
], [
  "eng",
  "Engineering",
  "What to build, in which order, where it lives, and what a change touches.",
], [
  "ad",
  "Axiomatic Design",
  "The full method: zigzag, the matrices between the domains, and the premises.",
]];
view("overview", {
  label: "Overview",
  mark: () => markOv(),
  draw() {
    const g = D.design,
      fs = Object.keys(FILES),
      roots = top().frs;
    const groups = [
      ...T.stakeholder.map((s) => [
        s,
        T.need.filter((n) => n.stakeholder === s.id),
      ]),
      [null, T.need.filter((n) => !n.stakeholder)],
    ].filter((x) => x[1].length);
    const ppl = groups.filter((x) => x[0]).length;
    const tops = roots.map((f) => [f, dpsFor(f)]);
    const mods = T.module.filter((x) => !arr(x.contains).length).length;
    const absent = [
      ["stakeholder", "who needs it"],
      ["constraint", "constraints"],
      ["assumption", "premises"],
      ["decision", "decisions between options"],
      ["pv", "process variables"],
      ["module", "modules"],
      ["flow", "flows"],
      ["scenario", "scenarios"],
    ].filter(([t]) => !T[t].length).map((x) => x[1]);
    $("#view").innerHTML = `<div class="ov">
  <section class="hero"><h2>${esc(name(g.id))}</h2><p class="ver">${
      g.level ? `${esc(human(g.level))}. ` : ""
    }Written in <b>${esc(D.language)}</b>, ${
      plural(fs.length, "file")
    }, snapshot <code title="Made from the contents of the spec files. It changes when any of them changes.">${
      esc(D.fingerprint)
    }</code>. ${
      link("data-spec", S.src ? "Hide the spec" : "Show the spec")
    }</p>
  <p class="bound">${esc(g.boundary)}</p>
  <p class="tell">${
      ppl
        ? `${plural(ppl, "group")} of people ${ppl === 1 ? "has" : "have"}`
        : "The design starts from"
    } ${tabLink("needs", plural(T.need.length, "need"))}. To meet ${
      T.need.length === 1 ? "it" : "them"
    }, the system must do ${
      tabLink("zigzag", plural(roots.length, "main thing"))
    }. ${
      ROOT.length
        ? `${tabLink("design", plural(ROOT.length, "design choice"))} make${
          ROOT.length === 1 ? "s" : ""
        } that happen`
        : "No design choice is written yet"
    }${
      mods ? `, built as ${tabLink("modules", plural(mods, "module"))}` : ""
    }.</p></section>
  <h2 class="sec">The system at a glance</h2><p class="sub">Point at a need to see which parts of the system answer it. Select anything to read more.</p>
  <div class="glance"><div class="ppl"><h3>What people need <small>needs</small></h3>${
      groups.map(([s, ns]) =>
        `<div class="grp">${s ? `<p class="who2">${ref(s.id)}</p>` : ""}${
          ns.map((n) =>
            `<button class="card" data-go="${n.id}">${
              esc(n.statement)
            }</button>`
          ).join("")
        }</div>`
      ).join("")
    }</div>
  <div class="sys"><h3>What ${
      esc(name(g.id))
    } must do, and how <small>functional requirements and their design parameters</small></h3><div class="blocks">${
      tops.map(([f, ds]) =>
        `<button class="card blk k-fr" data-go="${f}"><span class="st">${
          esc(R[f].statement)
        }</span>${
          ds.map((d) =>
            `<small class="how"><b>${esc(R[d].alias || "")}</b> ${
              esc(name(d))
            }${
              kids(d).length
                ? `, with ${plural(kids(d).length, "part")} inside`
                : ""
            }</small>`
          ).join("") || '<small class="how">No design choice yet</small>'
        }</button>`
      ).join("")
    }</div></div></div>
  <h2 class="sec">Where the design stands</h2><p class="sub">Counted from the spec. Each bar shows the share that is settled.</p>
  <ul class="stand">${
      standing().map(([q, [a, b], t, tab, l]) =>
        `<li><b>${q}</b><div><span class="bar" role="img" aria-label="${a} of ${b}"><i style="width:${
          b ? a / b * 100 : 0
        }%"></i></span><span class="num">${a} of ${b}</span></div><p>${t} ${
          hasTab(tab) ? link(`data-tab="${tab}"`, l) : ""
        }</p></li>`
      ).join("")
    }</ul>
  <p class="flags">${flags()}</p>
  <h2 class="sec">Read on</h2><p class="sub">The same design, seen from three sides. New to the method? ${
      link('data-guide=""', "Read the short guide")
    }.</p>
  <div class="doors">${
      DOORS.map(([k, t, d]) =>
        `<div class="door"><button class="dh" data-sec="${k}">${t}</button><p>${d}</p><ul>${
          tabsOf(k).map((id) =>
            `<li>${link(`data-tab="${id}"`, VIEWS[id].label)}</li>`
          ).join("")
        }</ul></div>`
      ).join("")
    }</div>
  <h2 class="sec">Where this page comes from</h2><p class="sub">adhcl ${
      esc(D.nav.tool_version)
    } generated it from the files below, with the review profile “${
      esc(D.nav.profile)
    }”. Every design fact on this page comes from them.${
      absent.length ? ` The spec does not describe: ${absent.join(", ")}.` : ""
    }</p>
  <div class="about"><div><h3>Spec files</h3><ul>${
      fs.map((f) =>
        `<li>${
          link(`data-file="${esc(f)}"`, `<code>${esc(f)}</code>`)
        } <span class="muted">${
          plural(FILES[f].replace(/\n$/, "").split("\n").length, "line")
        }</span></li>`
      ).join("")
    }</ul></div>${
      T.source.length
        ? `<div><h3>Sources that the spec cites</h3><ul>${
          T.source.map((s) => `<li>${ref(s.id)}</li>`).join("")
        }</ul></div>`
        : ""
    }<div><h3>Take it with you</h3><ul><li>${
      link("data-json", "Save the assessed design as JSON")
    }</li><li>${
      link("data-print", "Print this page")
    }</li></ul></div></div></div>`;
    markOv();
  },
});
function markOv(hover) {
  const at = hover || S.sel, r = R[at];
  let on = null;
  if (r?.type === "need") on = new Set([at, ...frsServing(at)]);
  else if (r?.type === "stakeholder") {
    const ns = T.need.filter((n) => n.stakeholder === at).map((n) => n.id);
    on = new Set([...ns, ...ns.flatMap(frsServing)]);
  } else if (r?.type === "fr" || r?.type === "dp") {
    const f = frLine(r.type === "fr" ? at : r.controls[0]).at(-1);
    on = new Set([f, ...arr(R[f]?.direct_needs)]);
  }
  $$(".glance .card").forEach((c) => {
    c.classList.toggle("dim", !!on && !on.has(c.dataset.go));
    c.classList.toggle("sel", c.dataset.go === S.sel);
  });
}

/* What the tool still flags, in the words of its own counts. */
const findingsIn = (tier) =>
  Object.entries(SNAP.finding_counts).filter(([code]) =>
    (D.guide.codes[code]?.tier || "design") === tier
  ).reduce((n, [, count]) => n + count, 0);
function flags() {
  const design = findingsIn("design"), evidence = findingsIn("evidence");
  const said = [
    design && plural(design, "gap in the design", "gaps in the design"),
    evidence &&
    plural(evidence, "claim without evidence", "claims without evidence"),
  ].filter(Boolean).join(" and ");
  return said
    ? `adhcl also reports ${said}. ${tabLink("findings", "See the findings")}`
    : "adhcl reports no findings.";
}
ACTIONS.json = () =>
  saveText(
    D.design.label + "-assessment.json",
    "application/json",
    JSON.stringify(D, (key, value) => key === "type" ? undefined : value, 2),
  );
ACTIONS.print = () => print();
$("#view").addEventListener("mouseover", (e) => {
  if (S.tab !== "overview") return;
  markOv(e.target.closest(".glance .card")?.dataset.go);
});
