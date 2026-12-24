/* The reading panel: what the design says about the selected record or matrix pair. */
const infLine = (i, who) => {
  const id = who === "fr" ? i.to_fr : i.from_dp;
  const pair = i.from_dp + ">" + i.to_fr;
  return `${ref(id)} ${
    inLoop(i.from_dp, i.to_fr)
      ? '<span class="tag bad">part of a loop</span>'
      : ""
  }${trial === pair ? '<span class="tag warn">set aside</span>' : ""}<p>${
    prose(i.mechanism || i.because || "")
  }${
    i.mechanism_source === "inferred"
      ? ' <span class="muted">(inferred by the author)</span>'
      : ""
  }</p>${arr(i.holds_if).map((a) => `<p>Holds if: ${ref(a)}</p>`).join("")}${
    i.under ? `<p>Only under ${ref(i.under)}</p>` : ""
  }`;
};
const sortBy = (l, t, k) =>
  l.slice().sort((a, b) => rank[t][a[k]] - rank[t][b[k]]);
function zeros(list, who) { // same reason for many pairs: say it once
  const g = new Map();
  for (const i of list) {
    const k = i.file + i.line;
    (g.get(k) || g.set(k, []).get(k)).push(i);
  }
  return ul(
    [...g.values()].map((v) =>
      `${v.map((i) => ref(who === "fr" ? i.to_fr : i.from_dp)).join(", ")}<p>${
        prose(v[0].because)
      }</p>`
    ),
  );
}
/* A scenario without steps, or for another context, names a criterion but does not check it. */
const noCheck = (c) => {
  const [other] = checkedElsewhere([c]);
  if (other) {
    return `<p><span class="tag">Checked only in the context</span> ${
      link(`data-ctx="${esc(other.key)}"`, esc(contextName(other.key)))
    }</p>`;
  }
  const named = T.scenario.filter((s) => s.verifies.includes(c));
  return `<p><span class="tag warn">No scenario checks this</span></p>${
    named.length
      ? `<p class="muted">${
        named.map((s) => ref(s.id)).join(", ")
      } names it, but has no steps or does not apply in this context.</p>`
      : ""
  }`;
};
const P = {
  fr(r) {
    const own = dpsFor(r.id),
      inc = sortBy(
        INFLUENCES.filter((i) => i.to_fr === r.id && live(i.from_dp)),
        "dp",
        "from_dp",
      );
    const mat = inc.filter((i) =>
        i.effect === "material" && !own.includes(i.from_dp)
      ),
      no = inc.filter((i) => i.effect === "none"),
      un = inc.filter((i) => i.effect === "unknown");
    const n = needsOf(r.id);
    return `<h2>${esc(r.statement)}</h2>` +
      sec(
        "Why it is needed",
        n.list.map((x) =>
          `<p>${ref(x)}</p><p class="muted">${esc(R[x].why || "")}</p>`
        ).join("") + (n.from !== r.id && n.list.length
          ? `<p class="muted">Carried down from ${ref(n.from)}</p>`
          : ""),
      ) +
      sec(
        "Controlled by",
        own.map((d) => {
          const i = written(d, r.id)[0];
          return `<p>${ref(d)}</p>${i ? `<p>${prose(i.mechanism)}</p>` : ""}`;
        }).join(""),
      ) +
      sec(
        "Other parameters that can change it",
        mat.length
          ? ul(mat.map((i) => infLine(i, "dp")))
          : '<p class="muted">None. Only its own parameter affects it.</p>',
        mat.length ? String(mat.length) : "",
      ) +
      sec(
        "Effect not known",
        un.length ? ul(un.map((i) => infLine(i, "dp"))) : "",
      ) +
      (no.length
        ? `<details><summary>${
          plural(no.length, "parameter")
        } that cannot change it, and why</summary>${zeros(no, "dp")}</details>`
        : "") +
      sec(
        "Accepted when",
        ul(r.criteria.map((c) => {
          const v = verifiedBy(c.id);
          return `${esc(critText(c))}<p>${
            v.length
              ? "Checked by " + v.map((s) => ref(s.id)).join(", ")
              : noCheck(c.id)
          }</p>`;
        })),
      ) +
      sec("Must stay within", refs(r.bounded_by));
  },
  dp(r) {
    const out = sortBy(
      INFLUENCES.filter((i) => i.from_dp === r.id),
      "fr",
      "to_fr",
    );
    const mat = out.filter((i) =>
        i.effect === "material" && !r.controls.includes(i.to_fr)
      ),
      no = out.filter((i) => i.effect === "none"),
      un = out.filter((i) => i.effect === "unknown");
    const k = kids(r.id),
      m = modulesOf(r.id),
      pv = pvsOf(r.id);
    return `<h2>${esc(name(r.id))}</h2><p>${prose(r.responsibility)}</p>${
      live(r.id) && !(S.tab === "whatif" && S.start === r.id)
        ? `<button class="act" data-whatif="${r.id}">What if this changes?</button>`
        : ""
    }` +
      sec(
        live(r.id) ? "Chosen to control" : "Would have controlled",
        r.controls.map((f) => {
          const i = written(r.id, f)[0];
          return `<p>${ref(f)}</p>${i ? `<p>${prose(i.mechanism)}</p>` : ""}`;
        }).join(""),
      ) +
      sec(
        live(r.id) ? "Why this choice" : "Why it was rejected",
        whyOf(r.id).map((w) =>
          `<p>${prose(w.text)}</p>${
            w.from
              ? `<p class="muted">From the decision ${ref(w.from)}</p>`
              : ""
          }`
        ).join("") ||
          '<p class="muted">Not written. The design has no <code>why</code> for this parameter.</p>',
      ) +
      sec(
        "Considered instead",
        ul(
          decisionsFor(r.id).flatMap((x) =>
            x.candidates.filter((c) => !arr(c.dps).includes(r.id)).flatMap(
              (c) =>
                c.dps.map((d) =>
                  `${ref(d)}${
                    c.label === x.selected
                      ? ' <span class="tag">selected</span>'
                      : ""
                  }${R[d].why ? `<p>${prose(R[d].why)}</p>` : ""}`
                ),
            )
          ),
        ),
      ) +
      sec(
        "If you change it, these outcomes also move",
        !live(r.id)
          ? ""
          : mat.length
          ? ul(mat.map((i) => infLine(i, "fr")))
          : '<p class="muted">None. It affects only its own outcome.</p>',
        mat.length ? String(mat.length) : "",
      ) +
      sec(
        "Effect not known",
        un.length ? ul(un.map((i) => infLine(i, "fr"))) : "",
      ) +
      (no.length
        ? `<details><summary>${
          plural(no.length, "outcome")
        } it does not affect, and why</summary>${zeros(no, "fr")}</details>`
        : "") +
      sec(
        "Opens into",
        k.length
          ? `${
            ul(scope(r.id).frs.map((f) => ref(f)), "tight")
          }<button class="act" data-focus="${r.id}">Show this branch</button>`
          : "",
      ) +
      sec(
        "Holds only if",
        ul(
          arr(r.holds_if).map((a) => ref(a) + " " + stat(R[a].status)),
          "tight",
        ),
      ) +
      sec(
        "State",
        ul([
          ...arr(r.owns_state).map((s) => "Owns " + ref(s)),
          ...arr(r.reads_state).filter((s) => !arr(r.owns_state).includes(s))
            .map((s) => "Reads " + ref(s)),
        ], "tight"),
      ) +
      sec(
        "Built as",
        ul([
          ...m.map((x) => "Module " + ref(x.id)),
          ...pv.map((p) =>
            `${ref(p.id)}${
              p.address ? ` <code>${esc(p.address)}</code>` : ""
            }<p>${esc(p.note || "")}</p>`
          ),
        ], "tight"),
      ) +
      sec("Must stay within", refs(r.bounded_by));
  },
  need(r) {
    const fs = T.fr.filter((f) => arr(f.direct_needs).includes(r.id));
    return `<h2>${esc(r.statement)}</h2>${
      r.why ? `<p class="reason">${esc(r.why)}</p>` : ""
    }` +
      sec(
        "Who needs it",
        r.stakeholder
          ? `<p>${ref(r.stakeholder)}: ${esc(R[r.stakeholder].role)}</p>`
          : "",
      ) +
      sec(
        "Outcomes that serve it",
        ul(
          fs.map((f) =>
            `${ref(f.id)}<p>Controlled by ${
              dpsFor(f.id).map((d) => ref(d)).join(", ")
            }</p>`
          ),
        ),
      );
  },
  stakeholder(r) {
    return `<h2>${esc(name(r.id))}</h2><p>${esc(r.role)}</p>` +
      sec(
        "Needs",
        refs(T.need.filter((n) => n.stakeholder === r.id).map((n) => n.id)),
      );
  },
  constraint(r) {
    return `<h2>${esc(r.statement)}</h2><p class="muted">${
      esc(r.kind || "")
    }</p>` + sec(
      "Limits these outcomes",
      refs(
        T.fr.filter((f) => arr(f.bounded_by).includes(r.id)).map((f) => f.id),
      ),
    ) + sec(
      "Limits these parameters",
      refs(
        T.dp.filter((f) => live(f.id) && arr(f.bounded_by).includes(r.id)).map(
          (f) => f.id,
        ),
      ),
    );
  },
  assumption(r) {
    const ds = T.dp.filter((d) => arr(d.holds_if).includes(r.id)),
      is = D.influences.filter((i) => arr(i.holds_if).includes(r.id)),
      cs = T.context.filter((c) => arr(c.assumes).includes(r.id));
    return `<h2>${esc(r.statement)}</h2><p>${stat(r.status)}</p>${
      S.tab === "whatif" && S.start === r.id
        ? ""
        : `<button class="act" data-whatif="${r.id}">What if this is false?</button>`
    }` + sec(
      "If it is wrong, look again at",
      ul([
        ...ds.map((d) =>
          `${ref(d.id)}<p>which controls ${
            d.controls.map((f) => ref(f)).join(", ")
          }</p>`
        ),
        ...is.map((i) =>
          `<button class="ref" data-go="${i.from_dp}>${i.to_fr}">The effect of ${
            esc(R[i.from_dp].alias || "")
          } ${esc(name(i.from_dp))} on ${
            esc(R[i.to_fr].alias || name(i.to_fr))
          }</button>`
        ),
      ]),
    ) + sec(
      "Taken as true in",
      refs(cs.map((c) => c.id)),
    );
  },
  context(r) {
    return `<h2>${esc(name(r.id))}</h2><p>${esc(r.description)}</p>` +
      sec(
        "Takes as true",
        ul(
          arr(r.assumes).map((a) => ref(a) + " " + stat(R[a].status)),
          "tight",
        ),
      ) + sec("Excludes", refs(r.excludes)) + sec(
        "Workload",
        r.workload
          ? `<p>${ref(r.workload)}: ${esc(R[r.workload].description)}</p>`
          : "",
      ) + sec(
        "Scenarios that run here",
        refs(T.scenario.filter((s) => s.under === r.id).map((s) => s.id)),
      );
  },
  workload(r) {
    return `<h2>${esc(name(r.id))}</h2><p>${esc(r.description)}</p>` +
      sec(
        "Used by",
        refs(T.context.filter((c) => c.workload === r.id).map((c) => c.id)),
      );
  },
  state(r) {
    const o = (t) =>
      T[t].filter((d) => arr(d.owns_state).includes(r.id)).map((d) => d.id);
    return `<h2>${esc(name(r.id))}</h2><p>${esc(r.description)}</p>` +
      sec("Owned by", refs([...o("dp"), ...o("module")])) +
      sec(
        "Read by",
        refs(
          T.dp.filter((d) =>
            arr(d.reads_state).includes(r.id) &&
            !arr(d.owns_state).includes(r.id)
          ).map((d) => d.id),
        ),
      );
  },
  source(r) {
    return `<h2>${esc(r.title)}</h2><p>${
      esc([r.url, r.doi, r.pages].filter(Boolean).join(", "))
    }</p>`;
  },
  pv(r) {
    return `<h2>${esc(name(r.id))}</h2><p>${
      esc(r.note || "")
    }</p><p class="muted">${esc((r.kind || "").replace(/_/g, " "))} <code>${
      esc(r.address || "")
    }</code></p>` + sec("Realizes", refs(r.realizes));
  },
  criterion(r) {
    return `<h2>${esc(critText(r))}</h2>` +
      sec("Belongs to", `<p>${ref(r.fr)}</p>`) +
      sec(
        "Checked by",
        refs(verifiedBy(r.id).map((s) => s.id)) || noCheck(r.id),
      ) +
      sec("Allocated from", r.allocated_from ? refs(r.allocated_from) : "") +
      sec(
        "Allocated to",
        refs(
          T.fr.flatMap((f) => f.criteria).filter((c) =>
            c.allocated_from === r.id
          ).map((c) => c.id),
        ),
      ) +
      sec("Only under", r.under ? refs(r.under) : "");
  },
  module(r) {
    const used = T.module.filter((m) => arr(m.dependencies).includes(r.id)).map(
      (m) => m.id,
    );
    const pv = T.pv.filter((p) =>
      arr(p.realizes).some((d) => arr(r.realizes).includes(d))
    );
    return `<h2>${esc(name(r.id))}</h2>` +
      sec(
        "Realizes",
        ul(
          arr(r.realizes).map((d) =>
            `${ref(d)}<p>so that: ${
              R[d].controls.map((f) => ref(f)).join(", ")
            }</p>`
          ),
        ),
      ) + sec("Contains", refs(arr(r.contains))) +
      sec("Takes in", ul(arr(r.inputs).map(esc), "tight")) +
      sec("Gives out", ul(arr(r.outputs).map(esc), "tight")) +
      sec("Always true", ul(arr(r.invariants).map(prose), "tight")) +
      sec(
        "When it fails",
        r.failure_behavior ? `<p>${prose(r.failure_behavior)}</p>` : "",
      ) +
      sec("Depends on", refs(r.dependencies)) + sec("Used by", refs(used)) +
      sec("Owns state", refs(r.owns_state)) +
      sec(
        "Lives in",
        ul(
          pv.map((p) =>
            `<code>${esc(p.address || "")}</code> <p>${esc(p.note || "")}</p>`
          ),
        ),
      ) + sec("Accepted by", refs(r.acceptance_checks));
  },
  flow(r) {
    return `<h2>${esc(name(r.id))}</h2>` +
      sec("Starts with", r.input ? `<p>${esc(r.input)}</p>` : "") +
      sec(
        "Steps, in running order",
        `<ol class="steps">${
          r.steps.map((s) =>
            `<li>${arr(s).map((x) => ref(x)).join(" and ")}</li>`
          ).join("")
        }</ol>`,
      ) + sec("Ends with", r.output ? `<p>${esc(r.output)}</p>` : "") +
      sec("Owned by", r.owner ? `<p>${ref(r.owner)}</p>` : "") +
      sec("Runs after", refs(r.after));
  },
  scenario(r) {
    return `<h2>${esc(name(r.id))}</h2><p>${
      esc(r.description || "")
    }</p><p class="muted">${esc(r.kind)} scenario${
      r.under ? ", under " + ref(r.under) : ""
    }</p>` +
      sec("Change", refs(r.vary)) +
      sec("Should move", refs(r.expect_affected)) +
      sec("Should stay as it is", refs(r.expect_unaffected)) +
      sec(
        "Steps",
        arr(r.steps).length
          ? `<ol class="steps">${
            r.steps.map((s) => `<li>${esc(s)}</li>`).join("")
          }</ol>`
          : "",
      ) +
      sec(
        "Checks",
        ul(arr(r.verifies).map((c) => `${ref(c)}<p>for ${ref(R[c].fr)}</p>`)),
      );
  },
  coupling(r) {
    return `<h2>${esc(name(r.id))}</h2><p class="reason">${
      prose(r.reason)
    }</p>` + sec("Decision", r.decision ? `<p>${prose(r.decision)}</p>` : "") +
      sec(
        "Risk that remains",
        r.residual_risk ? `<p>${prose(r.residual_risk)}</p>` : "",
      ) +
      [
        "condition",
        "convergence",
        "stopping",
        "failure_behavior",
        "iteration_bound",
      ].map((k) =>
        sec(
          k.replace(/_/g, " ").replace(/^./, (c) => c.toUpperCase()),
          r[k] != null ? `<p>${esc(r[k])}</p>` : "",
        )
      ).join("") +
      sec("Between", refs(arr(r.affects))) +
      (R[r.scope]?.type === "dp"
        ? `<button class="act" data-focus="${r.scope}">Show it in the matrix</button>`
        : "");
  },
  decision(r) {
    const c = chosen(r);
    return `<h2>${esc(name(r.id))}</h2><p class="reason">${
      prose(r.why || "No reason is written.")
    }</p>` + sec("Decides how to", refs(r.addresses)) +
      sec(
        "Selected",
        c ? refs(c.dps) : '<p class="muted">Nothing is selected yet.</p>',
      ) + sec(
        "Rejected",
        ul(
          r.candidates.filter((x) => x !== c).flatMap((x) =>
            x.dps.map((d) =>
              `${ref(d)}<p>${prose(R[d].why || "No reason is written.")}</p>`
            )
          ),
        ),
      ) +
      sec(
        "How firm it is",
        `<p>${r.provisional ? "Provisional." : "Final."} ${
          r.candidates.every((x) => !measured(x))
            ? "No candidate has measured evidence."
            : ""
        }</p>`,
      );
  },
  candidate(r) {
    return `<h2>${esc(name(r.id))}</h2>` + sec("Made of", refs(r.dps)) +
      sec("Part of", refs(r.decision));
  },
  expect(r) {
    return `<h2>Expected to be ${esc(r.classification)}</h2>` +
      sec("Applies to", refs(r.scope)) + sec("In this order", refs(r.order));
  },
  cells(r) {
    return `<h2>Every pair that is not listed has ${
      r.unlisted === "none" ? "no effect" : "an unknown effect"
    }</h2>${r.because ? `<p class="reason">${prose(r.because)}</p>` : ""}` +
      sec("Applies to", refs(r.scope));
  },
  design(r) {
    return `<h2>${esc(name(r.id))}</h2><p>${esc(r.boundary)}</p>`;
  },
};
function cellPanel(d, f) {
  const w = written(d, f),
    own = controls(d, f),
    loop = inLoop(d, f),
    pair = d + ">" + f,
    up = above(d, f),
    dn = below(d, f),
    e = effect(d, f);
  const verb = {
    material: `<span class="verb ${loop ? "back" : ""}">affects</span>`,
    none: '<span class="verb no">does not affect</span>',
    unknown: '<span class="verb">may affect</span>',
  };
  const first = w[0];
  let h = trial === pair
    ? `<div class="kind">Trial</div><h2>What if ${
      esc(low(d))
    } did not affect “${esc(R[f].statement.replace(/\.$/, ""))}”?</h2>${
      homeOf(d) === parentDp(f)
        ? `<p class="reason">Then ${
          parentDp(f) ? esc(low(parentDp(f))) : "the top level"
        } would be <b>${
          scope(parentDp(f)).kind
        }</b>. To get there, a different mechanism would have to remove this effect:</p>`
        : ""
    }`
    : `<div class="kind">Influence</div><h2>${esc(name(d))} ${
      own
        ? '<span class="verb">controls</span>'
        : first
        ? verb[e]
        : '<span class="verb no">and</span>'
    } “${esc(R[f].statement.replace(/\.$/, ""))}”</h2>`;
  if (first) {
    h += w.map((i) =>
      `<p class="reason">${
        prose(i.mechanism || i.because || "No reason is written.")
      }</p>${
        i.mechanism_source === "inferred"
          ? '<p class="muted">The author inferred this mechanism.</p>'
          : ""
      }${
        i.byDefault
          ? `<p class="muted">This is the default for every pair at this level that the spec does not list: ${
            ref(i.byDefault)
          }.</p>`
          : ""
      }${
        i.under
          ? `<p>Under ${ref(i.under)}: ${
            ({
              material: "it has an effect",
              none: "it has no effect",
              unknown: "the effect is not known",
            })[i.effect]
          }.${
            applies(i)
              ? ""
              : ' <span class="muted">This condition is not part of the operating context that the page shows, so it does not count in the matrix.</span>'
          }</p>`
          : ""
      }${
        arr(i.holds_if).map((a) =>
          `<p>Holds if: ${ref(a)} ${stat(R[a].status)}</p>`
        ).join("")
      }`
    ).join("");
  } else {h +=
      `<p class="reason">The design writes nothing about this exact pair.</p>` +
      (up
        ? `<p>One level up, <button class="ref" data-go="${up.d}>${up.f}">${
          esc(R[up.d].alias || name(up.d))
        } ${
          effect(up.d, up.f) === "material" ? "affects" : "does not affect"
        } ${esc(R[up.f].alias || name(up.f))}</button>: ${
          prose(
            written(up.d, up.f)[0].mechanism || written(up.d, up.f)[0].because,
          )
        }</p>`
        : "");}
  if (hasTrial(d, f)) {
    h += `<button class="act" data-trial="${esc(pair)}">${
      trial === pair ? "Put this influence back" : "Try without this influence"
    }</button>`;
  }
  if (own && e !== "material") {
    h += `<p><span class="tag warn">${
      e === "none"
        ? "The spec says that it has no effect on its own requirement"
        : "The effect on its own requirement is not known or not written"
    }</span></p>`;
  }
  h += sec(
    "The two ends",
    `<div class="pair"><div class="h">${ref(d)}<p class="muted">${
      prose(R[d].responsibility)
    }</p></div><div class="w">${ref(f)}</div></div>`,
  );
  if (!own) {
    for (const o of dpsFor(f)) {
      for (const g of R[d].controls) {
        const b = written(o, g);
        if (b.length) {
          h += sec(
            loop ? "It also runs the other way" : "The other direction",
            `<p><button class="ref" data-go="${o}>${g}">${esc(name(o))} ${
              b[0].effect === "material"
                ? "affects"
                : b[0].effect === "none"
                ? "does not affect"
                : "may affect"
            } “${esc(R[g].statement.replace(/\.$/, ""))}”</button></p><p>${
              prose(b[0].mechanism || b[0].because || "")
            }</p>`,
          );
        }
      }
    }
  }
  if (loop) {
    const c = T.coupling.filter((c) =>
      arr(c.affects).includes(d) && arr(c.affects).includes(f)
    );
    h += sec("Recorded as a coupling", refs(c.map((x) => x.id)));
  }
  h += sec(
    "Written at a deeper level",
    ul(
      dn.map((i) =>
        `<button class="ref" data-go="${i.from_dp}>${i.to_fr}"><b>${
          esc(R[i.from_dp].alias)
        }</b> ${esc(name(i.from_dp))} affects <b>${
          esc(R[i.to_fr].alias)
        }</b></button><p>${prose(i.mechanism)}</p>`
      ),
    ),
  );
  if (first) {
    if (first.source_locator) {
      h += sec(
        "Where this comes from",
        `<p>${esc(first.source_locator)}</p><p>${
          arr(first.cites).map((x) => ref(x)).join(", ")
        }</p>`,
      );
    } else h += origin(first);
    h += written_as(first);
  }
  return h;
}
/* a mark in one of these two matrices */
function linkPanel(a, b) {
  const A = R[a], B = R[b], need = B.type === "need";
  const own = need
      ? arr(A.direct_needs).includes(b)
      : arr(A.realizes).includes(b),
    down = need && !own && needsOf(a).list.includes(b);
  const verb = need
    ? own || down ? "answers" : "does not claim to answer"
    : own
    ? "realizes"
    : "does not realize";
  const t = (x) =>
    R[x].type === "need" || R[x].type === "fr"
      ? `“${esc(R[x].statement.replace(/\.$/, ""))}”`
      : esc(name(x));
  return `<div class="kind">Link</div><h2>${t(a)} <span class="verb ${
    own || down ? "" : "no"
  }">${verb}</span> ${t(b)}</h2>${
    need && (own || down) && B.why ? `<p class="reason">${esc(B.why)}</p>` : ""
  }${A.note && own ? `<p class="reason">${esc(A.note)}</p>` : ""}${
    down ? `<p>Carried down from ${ref(needsOf(a).from)}.</p>` : ""
  }${own || down ? "" : "<p>The spec writes no link between these two.</p>"}` +
    sec(
      "The two ends",
      `<div class="pair"><div class="${A.type === "fr" ? "w" : "h"}">${ref(a)}${
        A.address ? `<p><code>${esc(A.address)}</code></p>` : ""
      }</div><div class="${need ? "" : "h"}">${ref(b)}</div></div>`,
    ) + (own ? written_as(A) : "");
}

function startPanel() {
  const q = [],
    go = (id, b, s, w) =>
      q.push(
        `<button data-${
          w ? "whatif" : "go"
        }="${id}"><b>${b}</b><span>${s}</span></button>`,
      );
  for (const c of T.coupling) {
    go(
      c.id,
      `Can ${
        esc(
          arr(c.affects).filter((x) => R[x].type === "dp").map((x) => name(x))
            .join(" and ").toLowerCase() ||
            "this coupling: " + name(c.id).toLowerCase() + ",",
        )
      } be separated?`,
      esc(c.decision || "They affect each other, and no decision is written."),
    );
  }
  const load = T.assumption.filter((a) => unproven(a)).map((
    a,
  ) => [a, LIVE.filter((d) => arr(R[d].holds_if).includes(a.id)).length])
    .sort((a, b) => b[1] - a[1])[0];
  if (load && load[1]) {
    go(
      load[0].id,
      "What if this premise is false?",
      `${esc(load[0].statement)} ${
        plural(load[1], "design parameter")
      } depend on it, and it is still to validate.`,
      1,
    );
  }
  const reach = ROOT.map(
    (d) => [
      R[d],
      affects(d).length,
    ],
  ).sort((a, b) => b[1] - a[1])[0];
  if (reach && reach[1]) {
    go(
      reach[0].id,
      "Which choice reaches furthest?",
      `${esc(name(reach[0].id))} also affects ${
        plural(reach[1], "other outcome")
      } directly.`,
      1,
    );
  }
  const gap = CRIT.filter((c) => !verifiedBy(c.id).length);
  if (gap.length) {
    q.push(
      `<button data-tab="scenarios"><b>How would you know?</b><span>${gap.length} of ${CRIT.length} acceptance criteria have no scenario that checks them.</span></button>`,
    );
  }
  const prov = T.decision.filter((x) => x.provisional);
  if (prov.length) {
    q.push(
      `<button data-tab="decisions"><b>What would settle the open decisions?</b><span>${provisional()} provisional, and ${
        noEvidence() ? "no candidate has" : "some candidates lack"
      } measured evidence.</span></button>`,
    );
  }
  const nowhy = LIVE.filter((d) => !whyOf(d).length).length;
  return `<h2>Questions to think about</h2><p class="muted">Each one comes from what the design says, or leaves out. Select anything on the page to read its reasons here.</p><h3>Start with</h3><ul class="think">${
    q.map((x) => `<li>${x}</li>`).join("")
  }</ul>` +
    (nowhy
      ? sec(
        "Reasons still missing",
        `<p>${nowhy} of the ${LIVE.length} selected design parameters ${
          nowhy === 1 ? "has" : "have"
        } no written reason for the choice (<code>why</code>), and no decision that gives one.</p>`,
      )
      : "");
}

function panel() {
  if (S.src) return showSource();
  const p = parts(S.sel), r = R[S.sel];
  let h = "";
  h += `<div class="pbar">${
    S.depth > 0 ? "<button data-back>Back</button>" : "<span></span>"
  }${S.sel ? "<button data-go-clear>Close</button>" : ""}</div>`;
  if (p) {
    h += R[p[0]].type === "dp" && R[p[1]].type === "fr"
      ? cellPanel(...p)
      : linkPanel(...p);
  } else if (r) {
    const g = {
      need: "need",
      fr: "fr",
      dp: "dp",
      pv: "pv",
      module: "module",
      constraint: "constraint",
      coupling: "matrix",
      expect: "matrix",
    }[r.type];
    h += `<div class="kind">${
      g
        ? `<button class="what" data-guide="${g}" title="What does this mean?">${
          KIND[r.type]
        }</button>`
        : KIND[r.type]
    }${r.alias ? ` <b class="t-${r.type}">${esc(r.alias)}</b>` : ""}${
      r.type === "dp" ? `, ${esc(r.decision)}` : ""
    }</div>${P[r.type](r)}`;
    if (r.type !== "dp" || live(r.id)) {
      h += homesOf(r.type).filter((x) => x !== S.tab).map((x) =>
        `<button class="act" data-show="${x}">Show in ${
          VIEWS[x].label
        }</button>`
      ).join("");
    }
    h += origin(r) + written_as(r);
  } else h += startPanel();
  $("#panel").innerHTML = h;
  $("#panel").scrollTop = 0;
}
