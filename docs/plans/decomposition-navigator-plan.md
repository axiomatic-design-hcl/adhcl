# Decomposition navigator plan

This plan proposes how the `adhcl diagram` workbench can show the functional decomposition of a large model: needs, functional requirements (FRs), and design parameters (DPs). The reader must be able to follow any branch without long pan and zoom.

Status: proposal. No design change and no code change is made. [AGENTS.md](../../AGENTS.md) requires that the design in `design/*.ad.hcl` changes first and that `make check-design` passes before any code. Section 9 lists that work.

## Terms

- A focus node is the FR, DP, or need that the reader works on now.
- An overview is a view that shows the whole hierarchy in one pane, without scroll.
- An icicle plot is a space-filling tree. Each level is one band. The width of a node is in proportion to the number of leaves below it.
- An outline is an indented list that the reader can expand and collapse, like a file tree.
- A rollup is a count over a subtree, for example "4 FRs below this node have no scenario".
- A landmark is a node that the page must keep visible, for example a node in a coupling cycle.

## 1. Problem

The Requirements Tree view and the D5 Functional Decomposition diagram draw the whole hierarchy as one node-link tree on a pan and zoom canvas. All nodes are open, and each node is drawn at full size. The drawing grows with the number of FRs.

Measured on 2026-12-14 at commit `6cd4cac`, in Chromium at 1440 × 900:

| Model | FRs | Tree canvas (units) | Screens tall | Nodes visible when the view opens |
|---|---|---|---|---|
| `design/` (adhcl's own design) | 36 | 2092 × 2504 | about 3 | 7 |
| Synthetic model, 6 branches, 3 to 4 levels | 276 | 1742 × 15880 | about 19 | 2, and one is the empty synthetic root |
| `se/fdecomp` (D5) on the same model | 276 | 1552 × 14442 | about 17 | 2 |

These defects add to the problem:

1. The view opens on the root at the center of the canvas, and most of the screen is empty.
2. The minimap is 170 px wide. For 276 FRs it shows a thin line, so it cannot guide the reader.
3. The list on the left is a flat list of cards with no indentation. It repeats the tree but does not show its shape.
4. The synthetic root over several root FRs has no text.
5. Labels are readable only near 100% zoom. At "Fit all" the text is far below 12 px.

The synthetic model comes from a 40-line generator. Section 8 asks to add it to `testdata/` so that the measurements can be repeated.

## 2. What the research says

A SciSpace literature search on 2026-12-14 found these results. Each one maps to a decision in section 5.

| Finding | Source | Decision |
|---|---|---|
| A tree that expands one path at a time, rescales branches to fit the screen, and shows a small preview icon for each closed branch helps readers go back to visited nodes and estimate the shape of the tree. | Plaisant, Grosjean, Bederson 2002, [SpaceTree](https://scispace.com/papers/spacetree-supporting-exploration-in-large-node-link-tree-48t1mfmhm6?utm_source=claude&utm_medium=tool) | The focus pane (DP-N4) |
| A degree-of-interest (DOI) tree fits the whole tree in a fixed area with no scroll. It gives space to nodes near the focus and shrinks the others. | Card and Nation, [DOI tree](https://scispace.com/papers/system-and-method-for-browsing-hierarchically-based-node-4xbvbsx69j?utm_source=claude&utm_medium=tool) | Default expansion of the outline (DP-N3) |
| "Search, show context, expand on demand" is better than one large overview when readers have a specific question. | van Ham and Perer 2009, [Search, show context, expand on demand](https://scispace.com/papers/search-show-context-expand-on-demand-supporting-large-graph-48gdzwrdy3?utm_source=claude&utm_medium=tool) | Search opens the path to the result (DP-N3) |
| Icicle plots are as effective as organization charts. Treemaps are slower and less preferred for navigation and for understanding the hierarchy. | Barlow and Neville 2001, [A comparison of 2-D visualizations of hierarchies](https://scispace.com/papers/a-comparison-of-2-d-visualizations-of-hierarchies-1lhmyjc7a0?utm_source=claude&utm_medium=tool); Woodburn et al. 2019, [Interactive visualisation of hierarchical quantitative data](https://scispace.com/papers/interactive-visualisation-of-hierarchical-quantitative-data-3gb8uickee?utm_source=claude&utm_medium=tool) | Icicle overview (DP-N2), not a treemap |
| Radial tree layouts are slower than traditional and orthogonal layouts. | Burch et al. 2011, [Evaluation of traditional, orthogonal, and radial tree diagrams](https://scispace.com/papers/evaluation-of-traditional-orthogonal-and-radial-tree-vc8bh1bsow?utm_source=claude&utm_medium=tool) | No sunburst and no hyperbolic view |
| Users prefer an indented tree view, and its performance is similar to other hierarchy browsers. | Andrews and Kasanicka 2007, [A comparative study of four hierarchy browsers](https://scispace.com/papers/a-comparative-study-of-four-hierarchy-browsers-using-the-7doz5csz39?utm_source=claude&utm_medium=tool); Fu et al. 2013, [Indented tree or graph?](https://scispace.com/papers/indented-tree-or-graph-a-usability-study-of-ontology-38f54eycyb?utm_source=claude&utm_medium=tool) | Outline as the main navigation (DP-N3) |
| For nodes with many children, a multi-column layout is faster to browse than a node-link tree or a scrolled list. | Song et al. 2010, [Tree visualization methods for large fan-outs](https://scispace.com/papers/a-comparative-evaluation-on-tree-visualization-methods-for-5amghhzp1j?utm_source=claude&utm_medium=tool) | Children in columns when the fan-out is large (DP-N4) |
| In requirements modeling tools, navigation with several foci beats zoom and scroll on time, mistakes, cognitive load, and satisfaction. | Ghazi and Glinz 2018, [Two navigation techniques for requirements modeling tools](https://scispace.com/papers/an-experimental-comparison-of-two-navigation-techniques-for-7ld2yoe8pm?utm_source=claude&utm_medium=tool) | Linked panes instead of one canvas |
| A collapsible tree with links across design domains (stakeholders, requirements, functions, structure) improves traceability in product architecture models. | Idrissov et al. 2019, [Tracing paths and connecting multiple design domains](https://scispace.com/papers/tracing-paths-and-connecting-multiple-design-domains-an-3ubhasmf6y?utm_source=claude&utm_medium=tool) | Needs are linked by highlights, not by edges (DP-N5) |
| Highlighted nodes must stay visible at every zoom level ("guaranteed visibility"). | Munzner et al. 2003, [TreeJuxtaposer](https://scispace.com/papers/treejuxtaposer-scalable-tree-comparison-using-focus-context-z9nqzqaxt6?utm_source=claude&utm_medium=tool) | Landmarks in the overview (DP-N2) |

These studies use file systems, ontologies, and decision trees, not AD models. They support the choice of techniques. They do not measure how well these techniques work for `adhcl` readers. Section 7 proposes that measurement.

## 3. Need and requirements

**Need (proposed).** `need.navigable_large_models`: A reviewer of a large model can find, follow, and understand any branch of the decomposition from needs to FRs and DPs, without long pan and zoom. Why: the reviewer reports that large models "kill UX", and the measurements in section 1 confirm it.

Workload for the criteria: 1440 × 900 viewport, models of 36, 276, and 1000 FRs with a fan-out of up to 12, light and dark themes.

| ID | FR | Proposed criterion |
|---|---|---|
| FR-N1 | Keep one focus that every pane of the view shows, and keep it in the URL. | Each pane shows the same focus node. A reload of `#decomp/<id>` restores it. |
| FR-N2 | Show the whole hierarchy of the selected domain in one pane, with the issue rollups. | With 1000 FRs, every FR has a mark in the overview pane with no scroll. Each landmark is at least 4 px wide. |
| FR-N3 | Let the reader reach any node by keyboard, by click, or by search. | Any node can be reached in 3 actions or fewer: search, then Enter, or 3 clicks in the outline. The outline follows the ARIA tree pattern. |
| FR-N4 | Show the focus node, its ancestors, its paired DP, and its children with their full text, so that it can be read without zoom. | At 100% scale, the focus pane shows the full statements of the focus, of its paired DP, and of up to 12 children, with no horizontal scroll. Text is 12 px or larger. |
| FR-N5 | Show which needs a branch serves and which branches serve a need, with no edges drawn across the tree. | When a need is selected, the overview and the outline mark every FR that serves it, directly or by inheritance. The page draws no edge between the need list and the tree. |
| FR-D | Give each node of the FR and DP hierarchies its derived rollups, under each operating context. | For each node and each snapshot, the payload holds the subtree FR count, the leaf count, the depth, and the counts of the issue kinds in section 4. The values equal the counts made from the leaf facts. |

FR-D is a payload requirement. It sits under `dp.diagram_view_builder` (FR3.3), next to the other payload FRs, because `constraint.no_derived_logic_in_presentation` forbids the page to compute design facts. FR-N1 to FR-N5 are the children of a new DP, `dp.decomposition_navigator`. Section 5 describes it.

## 4. Payload additions (FR-D)

DP-D, `dp.hierarchy_digest_builder`: a pure Go function in `internal/diagram`. It walks the FR, DP, and need hierarchies of each snapshot and writes one digest record for each node.

| Field | Meaning |
|---|---|
| `subtree_frs` | Number of active FRs in the subtree, the node included. |
| `leaves` | Number of active leaf FRs in the subtree. The icicle uses it as the width. |
| `depth` | Level of the node. Level 1 is a root FR. |
| `issues` | One count for each issue kind: `no_criterion`, `no_scenario`, `no_module`, `unknown_cells`, `in_cycle`, `inactive_dp`. Each count comes from facts that the snapshot already holds: findings, matrix cells, and cycles. |
| `serves_needs` | Needs that the subtree serves, direct and inherited, from `assessment.EffectiveNeeds`. |

The digest goes in `snapshots[ctx].digest`, keyed by node ID, because `unknown_cells` and `in_cycle` change with the operating context. The digest repeats no authored fact. It only adds counts. Its size is about 6 numbers for each node and each context.

Influences, to be stated in `design/`:

- `dp.context_snapshot_builder` → FR-D: material. The rollups count unknown cells and cycles of each snapshot, so DP-D runs after the snapshot builder. The scope `dp.diagram_view_builder` stays decoupled. Its order becomes: records, snapshots, digest, navigation, source texts.
- DP-D → the existing payload FRs: none. DP-D writes only the new `digest` key and reads the other outputs.

## 5. Design parameters of the navigator

`dp.decomposition_navigator` (proposed DP3.4.7, under `dp.embedded_html_renderer`): one workbench view, "Decomposition". It replaces the Requirements Tree view and has three linked panes and one shared focus.

```
┌─────────────────────────────────────────────────────────────────────────┐
│ Domain [FR ▾]  Search [............]    Needs: ● n_billing  ○ n_sync …  │
├──────────────┬──────────────────────────────────────────────────────────┤
│ OUTLINE      │ OVERVIEW (icicle: one band for each level, width = leaves)│
│ ▾ 1 Billing ⚠3 ├──────────────────────────────────────────────────────────┤
│   ▸ 1.1 …    │ FOCUS                                                    │
│   ▾ 1.2 …    │  1 Billing › 1.2 Invoicing                (ancestor path) │
│     1.2.1 …  │  ┌ FR 1.2.3 ────────────┐  ┌ DP 1.2.3 ────────────┐        │
│ ▸ 2 Search   │  │ full statement       │  │ full responsibility  │        │
│ ▸ 3 Catalog  │  └──────────────────────┘  └──────────────────────┘        │
│              │  Children (5)                         [list] [columns]    │
│              │  1.2.3.1 FR … │ DP … │ ▸ 8 FRs · 2 levels · ⚠1            │
└──────────────┴──────────────────────────────────────────────────────────┘
```

| DP | Mechanism | Controls |
|---|---|---|
| DP-N1 `decomposition_focus_state` | One state record: the domain, the focus ID, the selected need, and the open outline nodes. It is written only through `setFocus()`, which also writes `#decomp/<domain>/<id>`. The panes only read it. | FR-N1 |
| DP-N2 `icicle_overview` | A horizontal icicle in SVG. Its x positions come from `digest.leaves`, so 1000 FRs fit any width. A node shows its number and name only when it is 48 px wide or more. Otherwise it shows only a colored mark. Landmarks (cycle, unknown cells, gaps) have a minimum width of 4 px and a pattern, so they stay visible. A click calls `setFocus()`. | FR-N2 |
| DP-N3 `decomposition_outline` | An ARIA tree with hierarchy numbers, names, and rollup badges. By default it opens level 1 and level 2 and every path to a landmark. This is a fixed DOI rule. Search finds nodes by ID, alias, number, or text, and opens the path to each result. The arrow keys move through the tree. | FR-N3 |
| DP-N4 `focus_ladder` | An HTML pane, not a canvas. It shows the ancestor path as a breadcrumb, then the focus FR next to its paired DP with their full text, then the children as rows of FR and DP pairs. Each child with its own subtree shows a preview: FR count, depth, and issue count. More than 12 children switch to a two-column or three-column grid. Above 36 children, the pane shows the first 36 and a "show more" control. Each row is a link that calls `setFocus()`. | FR-N4 |
| DP-N5 `need_highlighter` | A need chip row. A selected need is written to the focus state. The overview and the outline mark the FRs in the need's set, which `digest.serves_needs` holds. The view draws no edges. | FR-N5 |

### Alternatives that were considered

| Alternative | Why it was not selected |
|---|---|
| Keep the tidy tree and add collapse and a larger minimap | It reduces the size but keeps pan and zoom as the main way to move. FR-N4 needs full text at 100% scale, so the tree must show few nodes. That is the focus ladder in a different form. |
| Fisheye or hyperbolic distortion | It distorts the layout, so the mental map is lost when the focus moves. Radial layouts are slower (Burch 2011). Text at the edge cannot be read. |
| Treemap overview | It is slower for navigation and harder for understanding the hierarchy than an icicle (Woodburn 2019). It also hides the levels. |
| Sunburst | It is radial and has the same weakness. |
| Edges from needs to FRs | Needs to FRs is a many-to-many relation. With hundreds of FRs, edges cross the tree and cannot be read. |

The selection is provisional. No measured probability of success exists for any alternative. Section 7 says how to get it.

## 6. Independence analysis

### 6.1 Children of `dp.decomposition_navigator`

Rows are FRs, columns are DPs, in the proposed design order.

| | DP-N1 focus state | DP-N2 overview | DP-N3 outline | DP-N4 focus ladder | DP-N5 need highlighter |
|---|---|---|---|---|---|
| FR-N1 shared focus | X | 0 | 0 | 0 | 0 |
| FR-N2 whole hierarchy | X | X | 0 | 0 | 0 |
| FR-N3 reach any node | X | 0 | X | 0 | 0 |
| FR-N4 readable focus | X | 0 | 0 | X | 0 |
| FR-N5 need coverage | X | 0 | 0 | 0 | X |

The matrix is triangular, so the scope is **decoupled**. Order: establish DP-N1 first, then the other four in any order.

Reasons for the entries:

- DP-N1 to FR-N2, FR-N3, FR-N4, and FR-N5: each pane draws the focus and the selected need from the focus state. A change to the state contract, for example the hash format or the meaning of "open nodes", changes what each pane shows.
- DP-N2 to FR-N3, and the other pairs between panes: **0**. Each pane reads the focus state and the payload digest only. No pane reads the DOM, the layout, or the state of another pane. This zero holds only while panes write the focus through `setFocus()` and never through another pane. Record that rule as an assumption, `assumption.panes_share_only_focus_state`, and test it.
- DP-N5 to FR-N2 and FR-N3: **0**. The need set comes from `digest.serves_needs` in the payload, not from the need chip code. The chips only write the selected need ID to the focus state.

### 6.2 Effect on the parent scope `dp.embedded_html_renderer`

The scope is decoupled today, with the order: embedder, shell, views, SE diagrams, source panel, theme. Add FR3.4.7 and DP3.4.7 after the shell, because the shell routes the new view and owns the rail. The navigator reads the payload and the shell state, as every view does. It owns `state.decomposition_focus_state`. The theme switcher changes its colors through the same tokens as the other views. That is the same influence that the other views already have.

The scope stays decoupled. It must not become coupled. `expect "level3b_..."` gains the new DP in its order.

### 6.3 A hidden cross-branch influence found during this review

`design/cross_branch.ad.hcl:329-337` states that `dp.se_layout_engines` has **no** effect on `fr.render_workbench_views`. The reason given: the views "never" read "the SE diagram code".

The code contradicts this. `pv.pv_se_layout_engines` is at `workbench.js:layoutTree`. `renderTreeView`, part of `pv.pv_workbench_views`, calls the same `layoutTree` and `renderTreeSvgMarkup` at `workbench.js:1230-1231`. So the D4, D5, D13, and D14 diagrams and the Requirements Tree view share one layout mechanism. A change to the tree layout, which is the fix that this problem asks for, changes both branches. This is a real material influence, and the design states a zero for it.

Two ways to fix it:

1. **Recommended: separate the mechanisms.** The navigator replaces the Requirements Tree view and has its own layouts: an icicle and HTML rows. After the cutover, no workbench view calls `layoutTree`, and the stated zero becomes true. Only the SE diagrams use the SE layout engines.
2. Keep the shared function and change the claim to `material`, with the mechanism "renderTreeView calls layoutTree". Then run `make check-design` to check that `dp.embedded_html_renderer` stays decoupled.

Do not choose option 2 only to avoid work. The AGENTS rules forbid a zero that the code does not support.

### 6.4 D5 Functional Decomposition

D5 stays an SE diagram for print and PNG export. Its builder lives in `dp.se_diagram_builders`. That scope is **uncoupled** and must stay uncoupled. So D5 must not call the navigator or read its state.

D5 gets two changes, both inside its own builder:

- A branch selector. One figure shows one level-1 branch, which matches how an SE document prints a decomposition: one figure for each subsystem.
- A depth limit, default 3. A closed subtree shows "+N FRs".

Each D5 figure gets an "Open in Decomposition" link. The link only writes a URL hash, so it creates no design influence.

## 7. Information Axiom and validation

No probability of success is known for any alternative. Do not give an information score. Measure instead:

1. **Automated layout checks** in the browser smoke test (`internal/diagram/browser_test.go`), on models of 36, 276, and 1000 FRs:
   - The overview and focus panes have a `scrollWidth` that is not more than their `clientWidth`.
   - The focus pane at 100% scale has no text smaller than 12 px.
   - Every landmark node in the overview has a box at least 4 px wide.
   - The view opens with the focus on the first level-1 FR, not on an empty root.
2. **Task scripts**, with a Playwright action count for each task:
   - T1: open FR 3.2.1 and read its parent chain.
   - T2: name the level-1 branch with the most `no_scenario` gaps.
   - T3: read the statements of all children of a given DP.
   - T4: list the FRs that serve a given need.

   Target: 3 actions or fewer for each task and no pan. Record the same counts for the current Requirements Tree view as the baseline.
3. **Optional reader trial** with 5 or more people: completion time and errors for T1 to T4, on the current view and on the new one. Store the result as `evidence` in `design/` only if it meets the evidence rules of the spec: joint trials, a named candidate version, a context, a workload, and a horizon. Until then, `decision.decomposition_view_strategy` stays provisional.

## 8. Work slices

Each slice follows the design-first rule in AGENTS.md.

| Slice | Work | Gate |
|---|---|---|
| 0 | Add `testdata/large/gen` (the synthetic model generator) and the three measured models. Record the baseline counts of section 7. | The baseline is committed. |
| 1 | Design: in `design/`, add the need, FR-D with DP-D, FR3.4.7 with DP3.4.7, the five child FRs and DPs, the decision with the alternatives of section 5, the new state, the assumption, and the `expect` blocks. Fix the `se_layout_engines` claim (section 6.3). | `make check-design` passes. `dp.se_diagram_builders` and `design.adhcl` stay uncoupled. |
| 2 | FR-D: the Go digest builder, with table tests. | The rollups equal counts made by hand on the fixtures. The payload stays byte-deterministic. |
| 3 | DP-N1 and DP-N3: focus state and outline, routed as `#decomp`. | Keyboard and search tests pass. |
| 4 | DP-N4: the focus ladder. | The text and width checks pass on 1000 FRs. |
| 5 | DP-N2 and DP-N5: the overview and the need highlights. | The landmark check passes. T1 to T4 need 3 actions or fewer. |
| 6 | Cutover: remove the Requirements Tree view, update the rail, the shortcut keys, and the guide. Add the D5 branch selector and depth limit. | No workbench view calls `layoutTree`. `make verify` passes. The changelog has an entry. |

## 9. Open decisions

| ID | Decision | Proposed default |
|---|---|---|
| Q1 | Replace the Requirements Tree view, or keep both views | Replace it, so that the hidden influence goes away (6.3) |
| Q2 | The domains in the first release | FR and DP. Need and module domains come later. |
| Q3 | Default expansion of the outline | Levels 1 and 2, plus every path to a landmark |
| Q4 | Fan-out limits of the focus ladder | Columns above 12 children, "show more" above 36 |
| Q5 | Whether to run the reader trial | Run the automated checks first, and decide after them |
