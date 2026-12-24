/* The guide: the method in short, each idea with an example from this design. */
const mini = (m, t, d) =>
  `<figure><div class="mini">${
    m.flat().map((x) =>
      `<span>${
        x ? `<i class="mk ${["", "ctrl", "material", "back"][x]}"></i>` : ""
      }</span>`
    ).join("")
  }</div><figcaption><b>${t}</b> ${d}</figcaption></figure>`;
function guide() {
  const f =
      top().frs.find((f) =>
        arr(R[f].direct_needs).length && dpsFor(f).some((d) => pvsOf(d).length)
      ) || top().frs.find((f) => arr(R[f].direct_needs).length) ||
      top().frs[0],
    d = f && dpsFor(f)[0],
    n = f && arr(R[f].direct_needs)[0],
    pv = d && pvsOf(d)[0],
    m = d && modulesOf(d)[0],
    c = T.constraint[0],
    big = byRank("dp", LIVE).find((x) => !isLeaf(x)),
    k = big && scope(big).frs[0];
  const eg = (t) =>
    t ? `<p class="eg"><small>In this design</small>${t}</p>` : "";
  const row = (id, t, a, x, e) =>
    `<div class="term" id="g-${id}"><h4>${t} <small>${a}</small></h4><p>${x}</p>${
      eg(e)
    }</div>`;
  const A = (x) => x && R[x].alias ? `<b>${esc(R[x].alias)}</b> ` : "";
  return `<div class="gh"><h2>How to read this design</h2><button data-gclose>Close</button></div>
  <p>This page describes a system with a method called Axiomatic Design. You do not need to know the method to use the page. The method asks the same two questions at every level: <b class="t-fr">what must be true?</b> and <b class="t-dp">what do we choose to make it true?</b></p>
  <h3>The four links in the chain</h3><div class="terms">
  ${
    row(
      "need",
      "Need",
      "CN, customer need",
      "What people want from the system, in their own words.",
      n && esc(R[n].statement),
    )
  }
  ${
    row(
      "fr",
      "Functional requirement",
      "FR",
      "What the system must do to meet a need. It says what, never how.",
      f && A(f) + esc(R[f].statement),
    )
  }
  ${
    row(
      "dp",
      "Design parameter",
      "DP",
      "The design choice that makes one requirement true. In software it is often a component, a rule, or a mechanism.",
      d && A(d) + esc(name(d)),
    )
  }
  ${
    row(
      "pv",
      "Process variable",
      "PV",
      "What makes a design parameter real. In software it is usually a package, a file, or a function.",
      pv &&
        esc(name(pv.id)) +
          (pv.address ? ` <code>${esc(pv.address)}</code>` : ""),
    )
  }</div>
  <div class="terms">${
    row(
      "constraint",
      "Constraint",
      "C",
      "A limit that every solution must respect, such as a standard or a deadline.",
      c && esc(c.statement),
    )
  }
  ${
    row(
      "module",
      "Module",
      "",
      "A part of the system with clear inputs, outputs, and rules. It realizes one or more design parameters.",
      m && esc(name(m.id)),
    )
  }</div>
  <h3 id="g-zigzag">Zigzag: from big to small</h3><p>A choice raises new, smaller requirements. So the design goes from a requirement to its design parameter, then down to the next requirements, until each part is simple enough to build.</p>${
    eg(
      big &&
        `${A(big)}${esc(name(big))} opens into ${
          plural(kids(big).length, "smaller requirement")
        }. One of them is ${A(k)}${esc(R[k].statement)}`,
    )
  }
  <h3 id="g-axioms">The two rules</h3><div class="terms">${
    row(
      "independence",
      "Independence Axiom",
      "rule 1",
      "Keep the requirements independent. You can then adjust one design parameter without breaking another requirement.",
    )
  }${
    row(
      "information",
      "Information Axiom",
      "rule 2",
      "Among the designs that follow rule 1, prefer the one that is most likely to succeed. The method calls this the design with the least information content.",
    )
  }</div>
  <h3 id="g-matrix">How to read a matrix</h3><p>Each row is a requirement. Each column is a design parameter. A mark means that a change to the parameter changes the result for the requirement.</p>
  <div class="minis">${
    mini(
      [[1, 0, 0], [0, 1, 0], [0, 0, 1]],
      "Uncoupled.",
      "Each choice affects only its own requirement. Change them in any order.",
    )
  }${
    mini(
      [[1, 0, 0], [2, 1, 0], [2, 2, 1]],
      "Decoupled.",
      "Effects run one way. Settle the choices from left to right.",
    )
  }${
    mini(
      [[1, 0, 0], [2, 1, 3], [0, 2, 1]],
      "Coupled.",
      "Two choices disturb each other. No order settles both, so look for a different choice.",
    )
  }</div>
  <p>A design is <b>unresolved</b> when some effects are not known or not written yet.</p>
  <div class="key"><span><i class="mk ctrl"></i>controls</span><span><i class="mk material"></i>also affects</span><span><i class="mk back"></i>runs back against the order</span><span><i class="mk unknown"></i>effect not known</span><span><i class="mk none"></i>no effect, with a written reason</span><span><i class="mk wsh"></i>effect written one level up</span><span><i class="deep"></i>more written deeper</span></div>
  <h3>Read more</h3><ul class="more">${
    [[
      "https://axiomatic-design-hcl.github.io/learn.html#lesson-1-the-idea-behind-axiomatic-design",
      "Learn .ad.hcl, lesson 1",
      "Start here. The idea of the method, step by step, with the language of this spec.",
    ], [
      "https://en.wikipedia.org/wiki/Axiomatic_design",
      "Axiomatic design, Wikipedia",
      "A short summary of the method and its history.",
    ], [
      "https://scispace.com/papers/design-of-software-systems-based-on-axiomatic-design-1cll9pq68v",
      "Kim, Suh, and Kim (1991), Design of software systems based on axiomatic design",
      "The first use of the method for software.",
    ], [
      "https://scispace.com/papers/axiomatic-design-theory-for-systems-2ew81efl0d",
      "Suh (1998), Axiomatic design theory for systems",
      "Both axioms, from the author of the method.",
    ], [
      "https://scispace.com/papers/axiomatic-design-advances-and-applications-41lnfhtghu",
      "Suh (2001), Axiomatic Design: Advances and Applications",
      "The book. It covers the full method, with software examples.",
    ], [
      "https://github.com/axiomatic-design-hcl/spec/blob/main/docs/language.md",
      "The .ad.hcl language reference",
      "For people who want to read or write the spec files.",
    ]].map(([u, t, x]) =>
      `<li><a href="${u}" target="_blank" rel="noopener noreferrer">${t}</a><p>${x}</p></li>`
    ).join("")
  }</ul><p class="muted">The links open websites. The rest of this page works offline.</p>`;
}
function openGuide(at) {
  const g = $("#guide");
  if (!g.innerHTML) g.innerHTML = guide();
  if (!g.open) g.showModal();
  g.scrollTop = 0;
  if (at) $("#g-" + at)?.scrollIntoView({ block: "start" });
}

ACTIONS.guide = openGuide;
ACTIONS.gclose = () => $("#guide").close();
$("#guide").addEventListener("click", (e) => {
  if (e.target.id === "guide") e.target.close();
});
