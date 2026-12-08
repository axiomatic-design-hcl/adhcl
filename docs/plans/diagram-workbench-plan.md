# adhcl diagram workbench plan

This plan records the work to replace the page that `adhcl diagram` writes. The new page is an interactive workbench. It looks and behaves like the hand-made reference page `design.redesign.v2.html`, but it works for any valid model.

Design source: `source.workbench_plan` ("Diagram workbench plan", `../docs/plans/diagram-workbench-plan.md`) in `design/*.ad.hcl`.

Status: planned. The CLI contract in [diagram-implementation-plan.md](diagram-implementation-plan.md) does not change, except for the points in section 6.

## Terms

- The reference page is `design.redesign.v2.html` in the repository root. It was made for the six `.ad.hcl` files in `event-modeling-hcl/spec/design`. Line numbers in this plan point into that file.
- A payload is the one JSON document that Go embeds in the page. It holds every design fact.
- The app is the generic JavaScript in `workbench.js`. It reads the payload and draws the views in the browser.
- A snapshot is the assessment of the design under one operating context. The unconditional snapshot has no context.
- A sibling scope is the FR and DP matrix of one sibling set. The master scope is the matrix of all active leaf FRs and leaf DPs.
- A hard-code is a literal in the reference that is true only for the Event Modeling HCL model.
- FR, DP, PV, and the other record terms have the meaning in [diagram-implementation-plan.md](diagram-implementation-plan.md).

## 1. Scope and decisions

The user made these decisions. This plan does not reopen them.

1. **Architecture "json_js".** Go computes every design fact into one embedded JSON payload. The facts are the records, the matrices, the classifications, the cycles, the junction kinds S, C, and F, the design orders, the cell counts, the impacts, the verified criteria, the findings, the finding counts, the inherited needs, and the hierarchy numbers. An embedded generic JavaScript app, ported from the reference, draws the views in the browser. The page needs JavaScript and shows a `<noscript>` notice without it. Printing uses the print stylesheet. The page is self-contained: it makes no network request, its output is byte-deterministic, and it has inline CSS and JavaScript.
2. **Operating context switcher.** The page embeds one assessment snapshot for "unconditional" and one snapshot for each declared `context`. `--context` selects the snapshot that is active when the page opens.
3. **Clean cutover.**
   - Delete the nine reader tabs: start, business, product, architecture, engineering, trace, risks, guide, and systems.
   - Delete the SVG trace map.
   - Delete these SE diagrams: D1 DMM (it moves into the Design Matrix view), D2 DSM, D3 MDM, D7 VCRM, D8 Allocation, D10 N2, D11 Change propagation (impact moves into the matrix view and the inspector), and D12 Trade study (it moves into the Decisions view).
   - Keep six SE diagrams: Module Junction (D14), Measures Tree (D13), Module Structure (D9), Traceability Matrix RTM (D6), Functional Decomposition (D5), and Requirement Diagram (D4).
4. **Views.** Overview, Domain Board, Requirements Tree, Design Matrix (modes `fr_dp`, `ca_fr`, `dp_mod`, with scope, depth, display, row filter, and impact DP), SE Diagrams (six segmented tabs, a pan and zoom canvas, PNG export), Decisions, and Risks and Findings. Also the inspector drawer with a back stack, the ⌘K command palette, the guide modal, the operating-context switcher, "Export assessed JSON", RTM CSV export, print, the keyboard shortcuts (1–7, ⌘K, /, ?, Esc), and URL hash routing.
5. **Generalize the hard-codes of the reference.**
   - The tree branch filter (rfc4, rfc7, pattern, policy) becomes one option for each top-level FR branch.
   - The requirement-diagram focus presets become "Coupled cycle" (only if a cycle exists), one preset for each top-level branch, and "Single FR".
   - The decision filter by file name becomes a filter by source file.
   - `SCOPE_ORDER` and the literal `dp.explicit_controls` become sibling scopes in hierarchy order and the actual root DP.
   - The RFC alias shortening becomes the alias verbatim, truncated.
   - The brand is the design label and the design ID.
   - Drop "Bangsi-inspired" and other model-specific copy, for example "RFC 0007 leaf DPs". Fixed counts such as "54 Acceptance Criteria" come from data.

Choices that this plan makes where the decisions leave room:

- **Default snapshot.** Without `--context`, the page opens on "unconditional". This is the same default as `adhcl validate`. The reference opens on its first context. Change `nav.default_context` in section 2.6 to change this.
- **Additions to the payload.** The payload adds `pvs`, `modules[].contains`, `modules[].within`, and a few optional record fields. Each one has a reason in section 2.
- **Active DP set.** The app uses `active_dp_ids` where the reference tests `decision === "selected"`. The two are equal for the default snapshot, because `selection` activates exactly the DPs with lifecycle `selected`. They differ when `--candidate` activates the DPs of a candidate whose lifecycle is `rejected` or `proposed`. See section 3.16.

## 2. JSON payload contract

### 2.1 Rules

| Rule | Meaning |
|---|---|
| Source | `internal/diagram` fills `Payload` (`records.go`). `Payload` is one Go struct with JSON tags. The field order of the struct is the key order of the JSON. |
| Maps | Go `map` values (`snapshots`, `matrices`, `impacts`, `finding_counts`, `guide.codes`) use `encoding/json`, which sorts map keys. Nothing else uses a map. |
| Lists | Every list is in authored order unless a rule below names another order. No list is built by ranging over a map. |
| Encoding | `json.Marshal` with its default HTML escaping. It writes `<`, `>`, `&`, U+2028, and U+2029 as `\u003c`, `\u003e`, `\u0026`, `\u2028`, and `\u2029`. The payload never contains `</script`. Do not call `SetEscapeHTML(false)`. |
| Numbers | The payload holds integers only. A model number (an iteration bound) is a string made with `Text('g', -1)`, the form that `criterionValue` uses. |
| Absent values | An optional string or list uses `omitempty`. The exceptions are the lists that the app indexes without a guard. They are always emitted, as `[]`: `frs[].criteria`, `frs[].direct_needs`, `frs[].inherited_needs`, `frs[].bounded_by`, `dps[].controls`, `dps[].children_frs`, `modules[].realizes`, `modules[].dependencies`, `decisions[].candidates`, `decisions[].candidates[].dps`, `decisions[].addresses`, and `scenarios[].verifies`. |
| Presence | `modules[].owns_state` and `dps[].owns_state` are omitted when the model omits the list, and are `[]` when the model declares an empty list. The app tests `"owns_state" in m` (reference lines 1853, 1983, 2516, 3129). The Go source is `Optional[T].Present`. |
| Client keys | The app adds `_kind` to the records at load (reference lines 940, 942, 959, 960). The payload never has `_kind`. "Export assessed JSON" removes `_kind` with a replacer. |
| Embedding | `render.go` writes the bytes as `template.JS` inside `<script id="model-data" type="application/json">`. It does not pass the payload as a string, because `html/template` would encode a string a second time. |
| Determinism | The payload has no time, no random value, no absolute path, and no map iteration. `file` and `loc` use the path text that `adhcl` received, as `b.files()` and `location()` do today. |

### 2.2 Common record header

Every authored record below starts with the header fields. The Go type is `Header` in `records.go`. It is embedded, so its fields appear inline.

| JSON | Type | Meaning | Go source |
|---|---|---|---|
| `block_type` | string | The block kind: `design`, `source`, `workload`, `assumption`, `context`, `stakeholder`, `need`, `constraint`, `fr`, `dp`, `decision`, `coupling`, `state`, `module`, `flow`, `scenario`, `pv`. | Fixed per record type. |
| `file` | string | Source file of the block. | `model.Header.File` |
| `line` | int | Start line of the block. | `Header.Range.Start.Line` |
| `end_line` | int | Last line of the block, the line of its closing brace. The source panel highlights `line` to `end_line`. | `Header.Range.End.Line` |
| `loc` | string | `file:line`. Empty when the range has no file. | `location(Header.Range)` (`lists.go`, kept) |
| `id` | string | Global ID, for example `fr.chapter_grouping`. | `Header.ID` |
| `label` | string | The label part of the ID. The app turns it into a title with `humanLabel`. | NEW `labelOf(id model.ID)`: the text after the last dot of the ID (`fr.chapter_grouping` gives `chapter_grouping`; a criterion or candidate ID gives its last segment). |
| `alias` | string, optional | Author alias, for example `FR3`. | `Header.Alias` |
| `origin` | string, optional | `source`, `user`, `proposed`, or `inferred`. | `Header.Origin` |
| `cites` | list of string, optional | Source IDs. | `Header.Cites[].Target` |

Criteria, candidates, influences, and couplings follow their own rows. A criterion and a candidate are nested records with a `Header` of their own, so they carry `id`, `file`, `line`, and `loc`. An influence has the `Unlabeled` position (`file`, `Range`, `Cites`, `Origin`) and no ID.

### 2.3 Top-level keys

| Key | Type | Meaning | Go source |
|---|---|---|---|
| `files` | list of string | Distinct file names of the authored records, sorted. | `(*builder).files()` (`build.go`, kept) |
| `design` | object | The selected design record. | See 2.4.1 |
| `sources` | list | Source records. | `core.Sources` |
| `workloads` | list | Workload records. | `core.Workloads` |
| `assumptions` | list | Assumption records. | `core.Assumptions` |
| `contexts` | list | Operating-context records. | `core.Contexts` |
| `stakeholders` | list | Stakeholder records. | `core.Stakeholders` |
| `needs` | list | Need records. | `core.Needs` |
| `constraints` | list | Constraint records. | `core.Constraints` |
| `frs` | list | FR records. | `core.FRs`, see 2.4.2 |
| `dps` | list | DP records. | `core.DPs`, see 2.4.3 |
| `active_fr_ids` | list of string | FRs that the selected candidate keeps active. | `snapshot.ActiveFRs`, in `core.FRs` order. |
| `active_dp_ids` | list of string | DPs that the selected candidate keeps active. | `snapshot.ActiveDPs`, in `core.DPs` order. |
| `leaf_fr_ids` | list of string | Active leaf FRs. They are the rows of the master matrix. | NEW export `assessment.LeafFRs(snapshot)`. It wraps the unexported `leafFRs` in `hierarchy.go`. |
| `leaf_dp_ids` | list of string | Active leaf DPs. They are the columns of the master matrix. | NEW export `assessment.LeafDPs(snapshot)`. It wraps `leafDPs`. |
| `decisions` | list | Decision records. | `core.Decisions`, see 2.4.4 |
| `couplings` | list | Coupling records. | `core.Couplings`, see 2.4.5 |
| `states` | list | State records. | `core.States` |
| `modules` | list | Module records. | `core.Modules`, see 2.4.6 |
| `flows` | list | Flow records. | `core.Flows`, see 2.4.7 |
| `scenarios` | list | Scenario records. | `core.Scenarios`, see 2.4.8 |
| `pvs` | list | PV records. **Addition.** The Domain Board column "Process and Modules" shows PVs, and the model can declare them. The reference hard-codes "0 PVs" (lines 1846, 1900). | `core.PVs`, see 2.4.9 |
| `influences` | list | One record for each influence and each active source DP, in authored order. | See 2.4.10 |
| `inactive_influences` | list | The same records for source DPs that are not active. The DP inspector lists them for an inactive DP. | See 2.4.10 |
| `snapshots` | object | One snapshot for each operating context, keyed by `unconditional` or by the context ID. | See 2.5 |
| `nav` | object | Presets that replace the hard-codes of the reference. | See 2.6 |
| `guide` | object | Meaning and action text of the finding codes, junctions, and classifications. | See 2.7 |
| `source_texts` | list | One `{file, text}` record for each selected core file, sorted by `file`. `text` is the file as validation admitted it; `file` is the name that the records of that file carry. Manifests and attachments have none. | `validate.Result.Sources`, `(*builder).sourceTexts()` (`sources.go`) |

The Go struct `Payload` lists the keys in the order of this table.

### 2.4 Record fields

Fields marked "(ref)" are read by the reference script. Fields marked "(add)" are additions with a reason.

#### 2.4.1 design, sources, workloads, assumptions, contexts, stakeholders, needs, constraints, states

| Record | Field | Type | Meaning | Go source |
|---|---|---|---|---|
| design | `boundary` (ref 1646) | string | Design boundary text. | `Design.Boundary` |
| design | `level` (ref 1657) | string | Design level. | `*Design.Level` |
| design | `workload` | string | Workload ID. | `Design.Workload.Target` |
| source | `title` (ref 1108) | string | Title. | `SourceRecord.Title` |
| source | `url` (ref 3160) | string | Document path or URL. | `*SourceRecord.URL` |
| source | `doi`, `pages` (add) | string | Shown in the inspector. | `SourceRecord.DOI`, `.Pages` |
| workload | `description` | string | Workload text. | `Workload.Description` |
| assumption | `statement` (ref 2974) | string | Premise. | `Assumption.Statement` |
| assumption | `status` (ref 2974) | string | `assumed`, `to_validate`, `validated`, `invalidated`. | `*Assumption.Status` |
| context | `description` (ref 2973) | string | Context text. | `Context.Description` |
| context | `assumes`, `excludes` | list | Assumption IDs. | `Context.Assumes`, `.Excludes` |
| context | `workload` | string | Workload ID. | `Context.Workload` |
| stakeholder | `role` (ref 3148) | string | Role text. | `Stakeholder.Role` |
| need | `statement` (ref 1787), `why`, `stakeholder` (ref 1785) | string | Need text, rationale, and stakeholder ID. | `Need.Statement`, `.Why`, `.Stakeholder.Target` |
| constraint | `statement`, `kind` (ref 1800) | string | Constraint text and kind. | `Constraint.Statement`, `.Kind` |
| state | `description` (ref 1859) | string | State text. | `State.Description` |

#### 2.4.2 frs

| Field | Type | Meaning | Go source |
|---|---|---|---|
| `statement` | string | FR text. | `FR.Statement` |
| `need` | list or absent | Needs that the FR authored. Absent when the FR omitted `need`. | `FR.Need` (`Optional`) |
| `parent` | string, absent for a root FR | The DP that parents the FR. | `FR.Parent.Target` |
| `bounded_by` | list | Constraint IDs. | `FR.BoundedBy` |
| `criteria` | list | Criteria, see below. | `FR.Criteria` |
| `direct_needs` | list | Needs that the FR states. | `FR.Need.Items` targets. Equal to `assessment.EffectiveNeeds(core)[fr].Needs` when `!Inherited()`. |
| `inherited_needs` | list | Needs inherited from the nearest ancestor FRs. Empty when the FR states its own. | `EffectiveNeeds(core)[fr].Needs` when `trace.Inherited()`, else `[]`. |
| `inherited_from` (add) | list | The FRs that state the inherited needs. The inspector says where a need comes from. | `EffectiveNeeds(core)[fr].From` |
| `is_leaf` | bool | True when the FR is an active leaf. | `fr.id ∈ leaf_fr_ids` |
| `number` (add) | string | Hierarchy number, for example `1.2`. | `builder.numbers[fr]` (`build.go`, kept) |

Criterion fields:

| Field | Type | Meaning | Go source |
|---|---|---|---|
| `id`, `label`, `fr`, `file`, `line`, `loc`, `origin`, `cites` | | Header fields. `fr` is the owning FR. | `FR.Criteria[].Header`, `builder.criterionFR` (kept) |
| `statement` | string | Criterion text. | `*Criterion.Statement` |
| `predicate` (add) | string, optional | `metric op value unit`. Empty when the criterion has no metric, operator, or value. The Measures Tree uses it to separate "measurable" from "qualitative" (reference line 2460 says "QUALITATIVE" for every criterion). | `criterionPredicate(*Criterion)` (`sections.go`, kept, with `criterionValue` and `scalarValue`) |
| `under` (add) | string, optional | Context or workload that the criterion holds under. | `*Criterion.Under` |
| `allocated_from` (add) | string, optional | Parent criterion. | `*Criterion.AllocatedFrom` |

#### 2.4.3 dps

| Field | Type | Meaning | Go source |
|---|---|---|---|
| `controls` | list | FR IDs that the DP controls. | `DP.Controls` |
| `responsibility` | string | Mechanism text. | `DP.Responsibility` |
| `decision` | string | Lifecycle: `proposed`, `selected`, `rejected`, `superseded`. | `string(DP.Decision)` |
| `why` | string | Selection or rejection rationale. | `*DP.Why` |
| `role` (add) | string | DP role. | `*DP.Role` |
| `owns_state` | list, absent when omitted | State IDs. | `DP.OwnsState` (`Optional`) |
| `reads_state` (add) | list | State IDs that the DP reads. | `DP.ReadsState` |
| `bounded_by` | list | Constraint IDs. | `DP.BoundedBy` |
| `holds_if` | list | Assumption IDs. | `DP.HoldsIf` |
| `children_frs` | list | FRs that this DP parents, in authored order. Not filtered by activity. | `graph.Children[dp]` |
| `is_leaf` | bool | True when the DP is an active leaf. | `dp.id ∈ leaf_dp_ids` |
| `number` (add) | string, optional | Hierarchy number. Inactive DPs have none. | `builder.numbers[dp]` |

#### 2.4.4 decisions

| Field | Type | Meaning | Go source |
|---|---|---|---|
| `addresses` | list | FR IDs. | `Decision.Addresses` |
| `selected` | string | Label of the selected candidate. | `*Decision.Selected` |
| `provisional` | bool | The decision is provisional. | `*Decision.Provisional` |
| `why` | string | Rationale. | `*Decision.Why` |
| `context`, `workload`, `horizon` (add) | string | Conditions. | `Decision.Context`, `.Workload`, `.Horizon` |
| `candidates` | list | Candidates, see below. | `Decision.Candidates` |

Candidate fields: header fields (`id`, `label`, `file`, `line`, `loc`, with `decision` meaning the parent decision ID), `dps` (list, `Candidate.DPs`), `information` (object `{basis, evidence}`, `Candidate.Information`; the reference shows `{"basis":"unknown"}`), `version` (add, `*Candidate.Version`), and `feasibility` (add, string; `assessment.CandidateResult.Feasibility` from `res.Candidates` for the candidate ID). The Decisions view replaces the dropped D12 trade study, and it needs the feasibility.

#### 2.4.5 couplings

`scope` (`Coupling.Scope.Target`), `affects` (`Coupling.Affects`), `reason`, `condition`, `decision`, `residual_risk` (`Reason`, `*Condition`, `*Decision`, `*ResidualRisk`), and the feedback contract fields `iteration_bound` (string, `IterationBound.Text('g', -1)`), `convergence`, `stopping`, `failure_behavior`, and `normal_practice` (bool). The risks view reads the four contract fields to show "present" or "Missing" (reference lines 2930 and 2946). The reference payload has no contract fields, so every field showed "Missing". The new payload carries them.

#### 2.4.6 modules

| Field | Type | Meaning | Go source |
|---|---|---|---|
| `realizes` | list | DP IDs. Always emitted. | `Module.Realizes.Items` |
| `contains` (add) | list | Module IDs of a composite module. The module structure diagram draws a frame around them. | `Module.Contains.Items` |
| `within` (add) | string | Parent composite module. | `*Module.Within` |
| `inputs`, `outputs`, `invariants` | list of string | Contract text. | `Module.Inputs.Items`, `.Outputs.Items`, `.Invariants.Items` |
| `owns_state` | list, absent when omitted | State IDs. | `Module.OwnsState` |
| `dependencies` | list | Module IDs. | `Module.Dependencies.Items` |
| `failure_behavior` | string | Failure text. | `*Module.FailureBehavior` |
| `acceptance_checks` | list | Criterion and scenario IDs. | `Module.AcceptanceChecks.Items` |

#### 2.4.7 flows

`owner` (`*Flow.Owner`), `input`, `output` (`*Flow.Input`, `*Flow.Output`), `after` (`Flow.After`), and `loops` (list of `{after, back_to, when, bound}` from `Flow.Loops`). `steps` is a list built from `Flow.Steps`. A step with one ref is a string. A step with more than one ref is a list of strings, which means "any order". Use `[]any` for the field. The reference reads `flows` only for the index and the search. The module structure diagram now reads `steps` to draw frames (section 3.6.3).

#### 2.4.8 scenarios

`kind` (`Scenario.Kind`), `verifies` (`Scenario.Verifies.Items`), `vary` (`Scenario.Vary`), `expect_affected`, `expect_unaffected` (`ExpectAffected`, `ExpectUnaffected`), `steps` (`Scenario.Steps.Items`), `description` (`*Scenario.Description`), and `under` (`*Scenario.Under`).

#### 2.4.9 pvs

`realizes` (`PV.Realizes`), `kind` (`*PV.Kind`), `address` (`*PV.Address`), and `note` (`*PV.Note`).

#### 2.4.10 influences and inactive_influences

Each core `Influence` record is expanded to one record for each source DP in `Influence.From`. A record whose DP is in `active_dp_ids` goes to `influences`. Any other record goes to `inactive_influences`. The source is `snapshot.Influences[].Record`, `.From`, `.To` of the active run, with the applicability ignored. The applicability depends on the context, and the app computes it with `infApplicable` (reference lines 1139–1143). That function equals `selection.Snapshot.Applies` for `under` references to a context or workload, which are the only kinds the model allows.

| Field | Type | Meaning | Go source |
|---|---|---|---|
| `from_dp` | string | Source DP. | `AppliedInfluence.From` |
| `to_fr` | string | Target FR. | `AppliedInfluence.To` |
| `effect` | string | `material`, `none`, or `unknown`. | `Influence.Effect` |
| `mechanism` | string | Mechanism text. | `*Influence.Mechanism` |
| `because` | string | Reason for a zero or unknown. | `*Influence.Because` |
| `mechanism_source` | string | `source` or `inferred`. | `*Influence.MechanismSource` |
| `under` | string | Context or workload the claim holds under. | `*Influence.Under` |
| `holds_if` | list | Assumption IDs. | `Influence.HoldsIf` |
| `cites` | list | Source IDs. | `Influence.Cites` |
| `file`, `line`, `end_line` | string, int, int | Source file and first and last line of the influence block. | `Influence.File`, `Influence.Range` |
| `loc` | string | `file:line`. | `location(Influence.Range)` |
| `idx` | int | Position in `influences`. `inactive_influences` has none. | Index at build time. |

### 2.5 snapshots

`snapshots` has one entry for `unconditional` and one for each declared context, keyed by context ID. `unconditional` is a literal key. A context ID always has a dot, so no ID equals it. Each entry is a `Snapshot` (`snapshots.go`) built from one `validate.Result`.

| Field | Type | Meaning | Go source |
|---|---|---|---|
| `context_id` | string, omitted when none | Effective context. | `res.Snapshot.Context` |
| `workload_id` | string, omitted when none | Effective workload. | `res.Snapshot.Workload` |
| `horizon` (add) | string, optional | Effective horizon. | `res.Snapshot.Horizon` |
| `error_count`, `warning_count` (add) | int | Counts of findings by severity. They replace the literal "0 Errors" (reference lines 1649 and 2969). | Count `res.Findings` by `Severity`. |
| `finding_counts` | object, code → int | Findings for each code, including the influence support gaps. | Count `res.Findings` by `Code`. |
| `findings` | list | Findings, see below. Influence support gaps are not in this list. | `res.Findings`, in their sorted order. |
| `support_gap_inf` | list of int | `idx` of every influence that has a `support_gap` finding. | NEW rule: see below. |
| `verified_criteria` | list of string | Criteria that an applicable scenario with steps verifies. | NEW export `assessment.VerifiedCriteria(snapshot) []model.ID`. It uses the rule of `profileChecker.hasCoveringScenario` for one criterion: a scenario with `len(Steps.Items) > 0` and `snapshot.Applies(scenario.Under) == applies`, whose `Verifies` names the criterion, and the criterion itself applies. |
| `matrix_order` | list of string | Sibling scope IDs in hierarchy order. The master is not in the list. This replaces `SCOPE_ORDER`. | `(*builder).orderedScopes()` (`matrix.go`, kept in `snapshots.go`) without the master. |
| `matrices` | object, scope → matrix | The sibling scopes. | See below. |
| `master` | matrix | The master scope. | See below. |
| `impacts` | object, DP → impact | One impact for each active DP. | See below. |

Finding fields: `code`, `tier` (NEW rule below), `severity` (`Finding.Severity`), `subject` (`Finding.Subject`), `message` (`Finding.Message`), and `loc` (`location(*Finding.Range)`, empty without a range).

- **Tier rule (NEW).** `tier` is `evidence` for `support_gap`, `unresolved_feasibility`, `infeasible_candidate`, `invalid_evidence`, and `incomparable_evidence`. It is `design` for every other code. The table lives in `guide.codes[code].tier` (section 2.7), so the reference lists `designCodes` and `evidenceCodes` (lines 2908 and 2909) are not repeated in JavaScript.
- **Support gaps (NEW).** `assessment.SupportGaps` gives an influence gap the subject `file:startLine-endLine` of the authored block (`profileInfluenceGap`). The builder keeps `idx` of every influence whose subject text equals `Influence.File:Range.Start.Line-Range.End.Line`, and it puts that `idx` in `support_gap_inf`. It does not put these findings in `findings`. The app makes a row with the message `The claimed influence from <from_dp> to <to_fr> has no reviewed support.` This is the text of `profileInfluenceGap`, so the page and `adhcl validate` agree. The reference message (line 2917) differs. The reason for the split is size: a design can have hundreds of these findings.

Matrix fields:

| Field | Type | Meaning | Go source |
|---|---|---|---|
| `scope` | string | Scope ID: the design ID for the root set, a DP ID for a child set, or `master`. | `ScopeResult.Matrix.Scope` |
| `label` (add) | string | Level text, for example `Level 2, under DP3`. | `(*builder).matrixLabel` (`matrix.go`, kept). It replaces `scopeDisplayName` (reference lines 1157–1162). |
| `classification` | string | `uncoupled`, `decoupled`, `coupled`, `unresolved`. | `ScopeResult.Classification` |
| `junction` | string | `S`, `C`, or `F`. | `assessment.Junction(classification)` when the scope is classified. For an unresolved scope: NEW rule. `F` when `Cycles` is not empty, else `C` when `off_diag_material_count > 0`, else `S`. |
| `junction_provisional` (add) | bool | True when the junction comes from the NEW rule. The app marks it. Without this field the page would state a junction that the tool did not classify. | `Classification == Unresolved` |
| `has_known_cycle` | bool | A known material cycle exists. | `len(ScopeResult.Cycles) > 0` |
| `cycles` | list of list | Cycles of DP IDs, members in authored order. | `ScopeResult.Cycles` |
| `ordered_dps` | list | DPs in design order. | NEW export `assessment.DisplayOrder(scope ScopeResult) []model.ID`. It returns `ScopeResult.Order` when that is not empty. Otherwise, with a pairing, it returns the order of Kahn's algorithm on the precedence edges of the paired cells, with each cycle placed as one unit at its first member and ties going to the lowest authored index (the same algorithm as `topologicalOrder` in `classify.go`, run on the condensation). Without a pairing it returns `Matrix.DPs`. |
| `ordered_frs` | list | FRs in the same order. The FR at position i is the FR paired with the DP at position i. | `Pairing` over `ordered_dps`. FRs without a paired DP follow in authored order. This is the logic of `designOrder` (`matrix.go`) with the new order. |
| `grid` | list of list of string | One row for each FR, one cell for each DP. Cell codes below. | NEW rule below. |
| `total_cells` | int | `len(ordered_frs) × len(ordered_dps)`. | Computed. |
| `material_count` | int | Cells `D`, `X`, `C`. | Computed. |
| `zero_count` | int | Cells `0`. | Computed. |
| `unknown_count` | int | Cells `?`. | Computed. |
| `off_diag_material_count` | int | Cells `X`, `C`. | Computed. |

Cell code rule (NEW). The cell for FR `f` and DP `d` is `scope.Matrix.Cell(f, d)`. Then:

- `D` when the effect is material and `scope.Pairing[f] == d`.
- `C` when the effect is material, the pair is not paired, and `d` and `scope.Pairing[f]` are in one cycle of `scope.Cycles`.
- `X` for any other material effect.
- `0` when the effect is `none`.
- `?` when the effect is `unknown`, unresolved, or in conflict. A conflict also adds one entry to the optional list `conflicts` (add): pairs `[fr, dp]`. This keeps the old " (conflict)" note of `matrixCell`.

Impact fields (`impacts[dp]`): `affected_frs`, `possible_frs`, `needs`, `scenarios`, `modules`, `pvs` (add, because `assessment.Impact` already has `PVs`). The source is `assessment.Impacts`. The new rule (NEW) covers every active DP, not only the master columns:

- If the DP is a column of the master matrix, use the master column. This is the existing behavior. It shows cross-branch effects.
- Otherwise (a DP that has child FRs), use the column of the sibling scope where the DP is a column.

`affected_frs` are material cells, and `possible_frs` are unknown cells. The `needs`, `scenarios`, `modules`, and `pvs` follow the existing code of `Impacts`. To avoid a copy, split `Impacts` into `Impacts(snapshot, scopes)` (unchanged result) and a new exported `ImpactOf(snapshot *selection.Snapshot, matrix Matrix, dp model.ID) Impact`, and add `ImpactsAll(snapshot, scopes) []Impact` that applies the rule above. The reference computed `possible_frs` for a parent DP in a wider way (for example, all 37 FRs for the root DP, reference data). The new rule is narrower and follows the assessed cells.

### 2.6 nav

`nav` holds what the app needs and cannot get from the payload without a hard-code. Go type `Nav` in `navigation.go`.

| Field | Type | Meaning | Rule |
|---|---|---|---|
| `title` | string | Page title: the design ID and `· adhcl workbench`. | The Go template writes `<title>`. |
| `tool_version` | string | Tool version. | `res.ToolVersion` |
| `profile` | string | `source` or `architecture`. | `res.Profile` |
| `candidate` | string | Selected candidate ID, or empty. | `res.Candidate` |
| `default_context` | string | Key of the snapshot that is active at load. | `request.Context` when set, else `unconditional`. |
| `contexts` | list | One entry for each snapshot, `unconditional` first, then the contexts in authored order. Fields: `key`, `id` (empty for unconditional), `label`, `available` (bool), `reason` (string, empty when available). | `available` is false when the run for that context was blocked. `reason` is the message of its first finding. |
| `default_scope` | string | Scope that the Design Matrix opens on. | The first scope of `matrix_order` with more than one FR, else the first scope. The FR and DP sets of a scope do not depend on the context, so this uses the active run. |
| `branches` | list | Top-level FR branches. Fields: `fr` (the branch FR ID), `frs` (focus targets: the FRs of the next level under the active DPs of `fr`, or `[fr]` when it has none). | NEW rule below. |
| `default_single_fr` | string | FR for the "Single FR" preset. | `leaf_fr_ids[0]`, or empty. |

Branch rule (NEW), `topBranches(graph, snapshot)` in `navigation.go`. Let `roots` be the FRs of `graph.SiblingSet(graph.Design)`. If `roots` has more than one FR, each root FR is a branch. If it has exactly one, each FR of the child sibling sets of its active DPs is a branch, but only when that FR has an active child sibling set (a leaf FR is not a branch). The tree filter makes the branch FR the root of the tree. The requirement diagram uses `frs`.

### 2.7 guide

| Field | Type | Meaning | Go source |
|---|---|---|---|
| `codes` | object, code → `{meaning, action, tier, bulk}` | Text for every finding code. `tier` follows the rule in 2.5. `bulk` is true for `incomplete_criterion` and `unresolved_refinement`, which count many rows with no single artifact to add. The rail risk badge counts design-tier findings that are not bulk (this replaces reference line 3276). | `codeGuides` (`presentation.go`, moved). Add `tier` and `bulk` fields to `CodeGuide`. |
| `junctions` | object, S/C/F → string | Meaning of each junction. | `junctionMeaning` (moved). |
| `classifications` | object, classification → string | Meaning of each classification. | `classificationMeaning` (moved). |

`TestEveryFindingCodeHasGuideText` stays and checks `result.Codes()` against `codeGuides` (see section 7).

## 3. Client app inventory

The app is one IIFE in `workbench.js`, ported from lines 929–3514 of the reference. Its structure does not change: indexes, `state`, `snap()`, renderers that return HTML strings, `render()`, `bindViewEvents()`, one document click handler, one keydown handler. The ported code keeps the names of the reference.

In each subsection, "Hard-codes" lists every literal that is true only for the Event Modeling HCL model. Each one has its line in `design.redesign.v2.html` and its replacement.

### 3.0 Boot, indexes, and shared helpers

State and inputs: `DATA` (the payload), `BY_ID`, `INF_BY_CELL`, `FR_TO_DPS`, `DP_TO_MODS`, `NEED_TO_FRS`, `DIRECT_NEED_TO_FRS`, `CON_TO_ITEMS`, `CRIT_TO_SCENARIOS`, `FR_TO_SCENARIOS`, `FR_TO_DECISION`, `DP_TO_DECISION`, `FR_CHILDREN_BY_PARENT`, `state.ctxKey`, and `snap() = DATA.snapshots[state.ctxKey]`.

New helpers: `ACTIVE_DP` (a `Set` of `DATA.active_dp_ids`), `cycleDpSet(snapshot)` (the union of `cycles` over `snapshot.matrices` and `snapshot.master`), `capabilityOf(fid)`, `brand()`, and `fileBase(path)`.

| Line | Hard-code | Replacement |
|---|---|---|
| 6 | `<title>Event Modeling HCL · Axiomatic Design Studio (v2)</title>` | `{{.Title}}`, from `nav.title`. |
| 1028, 1181, 1696, 1831, 1838, 1839, 2058, 2143 | The selected DP is the DP with `decision === "selected"` (or `!== "selected"` at 1696). Lines 1606, 2826, 2837, 2864, and 3078 test `decision === "proposed"` and stay. | `selectedDpOf(fid)` returns the DP of `FR_TO_DPS` that is in `ACTIVE_DP`. Every `d.decision === "selected"` filter becomes `ACTIVE_DP.has(d.id)`, and `d.decision !== "selected"` becomes `!ACTIVE_DP.has(d.id)`. |
| 1031 | `topLevelFrOf` stops at the literal `dp.explicit_controls`. | `capabilityOf(fid)`: climb while `cur.parent` exists. Let `ctrl = BY_ID[BY_ID[cur.parent].controls[0]]`. If `ctrl.parent` is empty, `cur` is the Level-1 FR, so stop. Else `cur = ctrl`. A root FR returns itself. |
| 1044 | `ctxKey: "context.accepted_edits"` | `DATA.nav.default_context`. |
| 1053, 1071 | The state comments name `rfc4 \| rfc7 \| pattern \| policy`. | `treeBranch: "all"` or a branch FR ID. `seReqFocus: "cycle" \| "branch:<fr>" \| "single"`. |
| 1072 | `seReqSingleId: "fr.pattern_behavior"` | `DATA.nav.default_single_fr`. |
| 1096 | `humanLabel` upper-cases `ir, fr, dp, rfc, adr, hcl, em, id, rtm, se`. | Keep `fr, dp, pv, id, rtm, se, ca`. Drop `ir, rfc, adr, hcl, em`. Literals that name schema kinds stay, because they are language constants: `stakeholder.` (lines 1785, 1948) and `state.` (1983, 2517). |
| 1098–1104 | `shortAlias` rewrites `RFC 0004 FR3` to `R4 FR3`, cuts `with`, and hides aliases longer than 14 characters. | The alias verbatim. `shortAlias(item)` returns `trunc(item.alias, 14)`. |
| 1149–1156 | `SCOPE_ORDER` (six literal scope IDs). Used at 1603, 1604, 1608, 1679, 2315. | `snap().matrix_order` (sibling scopes in hierarchy order). `[...matrix_order, "master"]` where the reference appends `"master"`. |
| 1158 | `"All Leaves (Master 32×32)"` | `` `All leaves (Master ${m.ordered_frs.length}×${m.ordered_dps.length})` ``, or `matrix.label` of the payload. |
| 1159 | `"Root (FR0 / DP0)"` | `matrix.label` of the payload (`Level 1`). |
| 1768, 1943, 2545, 2649, 3035 | `cycleSet` reads only `matrices["dp.explicit_controls"].cycles`. | `cycleDpSet(snap())`. |
| 3282 | The crumb root `<span>Event Modeling HCL</span>` | `brand().title`. |
| 3193 | Export file `event-modeling-hcl-assessment.json` | `` `${slug(DATA.design.label)}-assessment.json` ``. |
| 3214 | Export file `event-modeling-hcl-rtm.csv` | `` `${slug(DATA.design.label)}-rtm.csv` ``. |
| 2127 | PNG name `event-modeling-hcl-${domain}-tree.png` | `` `${slug(DATA.design.label)}-${domain}-tree.png` ``. |

`brand()` returns `{title: humanLabel(DATA.design.label), sub: DATA.design.id}`. `slug(s)` lower-cases and replaces non-alphanumerics with `-`.

### 3.1 Shell

State: none beyond `state.view` and `state.ctxKey`. Inputs: `nav.contexts`, `DATA.design`, the active snapshot. The shell is `workbench.html.tmpl` plus a boot function `paintShell()` in `workbench.js`.

| Line | Hard-code | Replacement |
|---|---|---|
| 786 | Brand title `Event Modeling HCL` | `paintShell()` writes `brand().title` into `#brand-title`. |
| 787 | Brand sub `design.event_modeling_hcl` | `paintShell()` writes `DATA.design.id` into `#brand-sub`. |
| 806 | Board badge `5` | `BOARD_COLS.length`. |
| 811 | Tree badge `37` | `DATA.frs.length`. |
| 816 | Matrix badge `Cycle` always shown | Shown only when `cycleDpSet(snap()).size > 0`. |
| 823 | SE badge `6` | `SE_TABS.length`. |
| 828 | Decisions badge `17` | `DATA.decisions.length`. |
| 833 | Risk badge `17` | Design-tier, non-bulk finding count of the active snapshot. Reference line 3276 already writes it at runtime. It uses `guide.codes[code].bulk` (section 2.7). |
| 841, 863 | `data-inspect="context.accepted_edits"`, pill text `context.accepted_edits` | The active context ID. For `unconditional`, the Info button is hidden and the pill reads "Unconditional". |
| 843–845 | Two fixed buttons (`accepted_edits`, `Unconditional`). | One button for each `nav.contexts` entry, built by `paintContextSwitch()`. A button is disabled when `available` is false, with `reason` as its title. The CSS rule `.ctx-seg { grid-template-columns: 1fr 1fr }` (reference CSS line 180) becomes `repeat(auto-fit, minmax(96px, 1fr))`. |
| 847, 3269 | Hint `Accepted-edit zeros active (consistent snapshot).` and `Context zeros inactive (412 sibling cells → ?).` | `ctxHint()`: for `unconditional`, `Context-scoped claims are inactive. ${N} sibling cells are unknown.`, with `N` the sum of `unknown_count` over `snap().matrices`. For a context, `${n} influence claim(s) are scoped to this context.`, with `n` the count of `DATA.influences` whose `under` equals the context ID. |
| 888 | Placeholder `Search FRs, DPs, aliases (FR7, DPA2), …` | `Search FRs, DPs, needs, decisions, modules, scenarios…` |
| 903 | Guide intro: "self-contained v2 workbench … RequirementsHCL core/1 … Bangsi-inspired … 6 focused Systems Engineering views" | "This page shows an Axiomatic Design assessment of one model. It has an overview, a domain board, a requirements tree, a design matrix, six systems engineering diagrams, decisions, and risks." No product or style names. |
| 3272 | Top pill text | Same rule as 841 and 863. |

The shell keeps lines 779–926 otherwise: the rail, the topbar, `#view-root`, the drawer, the command palette, and the guide modal. It adds one element, `<noscript>` (section 4).

### 3.2 Overview

State: none (`state.ctxKey` selects the snapshot). Inputs: `snap().matrix_order`, each matrix (`classification`, `junction`, `junction_provisional`, `has_known_cycle`, `cycles`, `ordered_frs`, `ordered_dps`, `grid`, counts), `snap().master`, `snap().finding_counts`, `snap().error_count`, `DATA.design`, `DATA.files`, `DATA.sources`, `DATA.decisions`, `DATA.dps`, `DATA.contexts`, `DATA.couplings`, and the lists for the domain strip.

| Line | Hard-code | Replacement |
|---|---|---|
| 1599, 1600 | `mMain = matrices["dp.explicit_controls"]`, `mPat = matrices["dp.pattern_grammar"]` | `unknownTotal(s)` = sum of `unknown_count` over `s.matrices`. The triage card uses the first two scopes of `matrix_order` that have unknown cells. |
| 1603, 1604, 1608, 1679 | `SCOPE_ORDER` | `matrix_order`. |
| 1605, 1652 | `activeCtx = DATA.contexts[0]` | `BY_ID[s.context_id]`. |
| 1644 | Kicker `Axiomatic Software Design · RequirementsHCL Core v1` | `Axiomatic Software Design · ` plus `nav.tool_version`. |
| 1645 | `<h1>Event Modeling HCL …` | `brand().title` and `DATA.design.id`. |
| 1649 | `0 Errors · Source Profile` | `` `${s.error_count} Errors · ${cap(nav.profile)} profile` ``. |
| 1667 | `1 cycle` | `` `${cycleCount} cycle(s)` ``, with the count over all matrices of `s`. The card is omitted when there is no cycle. |
| 1669 | Cycle text names `dp.explicit_controls`, `dp.pattern_grammar`, `dp.empty_history_mark`, `dp.dispatch_steps`, `coupling.scenario_table_extension`, and "4 architecture feedback safety fields". | Data-driven. The first matrix with `has_known_cycle` gives the scope, `cycles[0]` gives the DPs, `DATA.couplings.find(c => c.scope === scope)` gives the record, and the count of missing contract fields (`iteration_bound`, `convergence`, `stopping`, `failure_behavior`) gives the last clause. Without a coupling record the card says "No coupling record." |
| 1671 | `data-open-matrix="dp.explicit_controls"` | That cycle scope. |
| 1679 | `${uncoupledCount} / ${SCOPE_ORDER.length} uncoupled` | The same count over `matrix_order`. |
| 1682, 1683, 1687 | `context.accepted_edits`, "4 scopes (root + 3 sub-branches) are 100% uncoupled", `Apply accepted_edits` | Context buttons for each `nav.contexts` entry other than the active one (`data-set-ctx`). The text counts the uncoupled scopes of `s` and the unknown cells of the first two scopes with unknowns. |
| 1696 | "All selections remain provisional with 0 empirical trial evidence records." | `${provisionalCount}` of `DATA.decisions` where `provisional`, and `${evidenceCount}` of candidates whose `information.basis` is `measured`. |
| 1698 | `Review 17 decisions →` | `` `Review ${DATA.decisions.length} decisions →` `` |
| 1699 | `Open 5-Column Board` | `Open Domain Board` |
| 1708 | Two named FRs, "10 RFC 0007 leaf DPs have no module", "1 module omits owns_state" | The first two subjects of `missing_leaf_scenario` findings; the count of active leaf DPs with no module in `DP_TO_MODS`; the count of modules with no `owns_state` key. |
| 1720 | `context.accepted_edits` in the scorecard text | `s.context_id` or "no selected context". |
| 1740, 1741, 1756 | `1 · Customer Domain` / `5-Column Board`, `6 SE Diagrams` | `Domain Board`, and `` `${SE_TABS.length} SE Diagrams` ``. |
| 1747, 1752 | Counts of FRs, criteria, DPs | Already data-driven. The count of criteria sums `frs[].criteria.length`. |

Overview rule for the scorecard bar: `diagCount = D cells`, `cycCells = C cells`, `nonCycOff = off_diag_material_count - cycCells`. The reference computes `diagCount` as `ordered_frs.length`, which is wrong when a diagonal cell is not material. The port counts `D` cells in `grid`.

### 3.3 Domain Board

State: `boardHiddenCols` (Set), `boardSelectedId`, `boardLinkedOnly`, `boardShowAltDps`, `boardQuery`. Inputs: `DATA.needs`, `constraints`, `frs`, `dps`, `modules`, `states`, `pvs`, `leaf_fr_ids`, the indexes of 3.0, `snap().verified_criteria`, `cycleDpSet(snap())`, and `snap().impacts` (inside `computeBoardConnected`).

The board has columns `ca`, `con`, `fr`, `dp`, and `pv`. The `pv` column (title "Process and Modules") lists `DATA.pvs`, `DATA.modules`, and `DATA.states`.

| Line | Hard-code | Replacement |
|---|---|---|
| 1768 | Cycle set from `dp.explicit_controls` | `cycleDpSet(snap())` |
| 1831, 1838, 1839 | `d.decision === "selected"` | `ACTIVE_DP.has(d.id)` |
| 1846 | `sub: "0 PVs · 11 Modules · 10 States"` | `` `${DATA.pvs.length} PVs · ${DATA.modules.length} Modules · ${DATA.states.length} States` `` |
| 1900 | "Model declares 0 `pv` blocks; showing its 11 logical modules and 10 owned state stores." | `` `Model declares ${DATA.pvs.length} pv blocks; showing ${DATA.modules.length} modules and ${DATA.states.length} states.` `` |
| 1928 | `Filter all 5 columns…` | `` `Filter all ${BOARD_COLS.length} columns…` `` |
| 1929 | `Show rejected/proposed DPs (+42)` | `` `Show inactive DPs (+${DATA.dps.length - DATA.active_dp_ids.length})` `` |

### 3.4 Requirements Tree

State: `treeDomain` (`fr`, `dp`, `need`, `module`), `treeBranch` (`all` or a branch FR ID), `treeOrient` (`H`, `V`), `treeShowParams`, `treeShowCriteria`, `treeSearch`, `treeFocusId`. Inputs: `DATA.frs`, `dps`, `needs`, `stakeholders`, `modules`, `nav.branches`, `snap().verified_criteria`, `cycleDpSet`.

The layout engine is the tidy-tree function `layoutTree` (lines 1415–1495) and the SVG writer `renderTreeSvgMarkup` (1497–1550). Both are copied. The dead first pass in `layoutTree` (lines 1426–1459, replaced by `walk`) is dropped in the port.

| Line | Hard-code | Replacement |
|---|---|---|
| 1950 | Root title `Event Modeling HCL Needs` | `` `${brand().title} Needs` `` |
| 2037–2055 | The branch cases `pattern` (FR `fr.pattern_behavior`, 2040), `policy` (a synthetic node with `inspectId: "dp.explicit_controls"`, the text `Policy & Determinism (FR5 / FR9)`, and FRs `fr.team_policy`, `fr.determinism`, lines 2042–2046), and `rfc4`/`rfc7` (filter by the file names `00-language.ad.hcl` and `10-method-facts.ad.hcl`, 2047–2052, `FR_CHILDREN_BY_PARENT.get("dp.explicit_controls")`). | If `treeBranch !== "all"`, the root is `buildFrNode(BY_ID[treeBranch])`. Otherwise the code of line 2054: one root FR, or a synthetic root over several. |
| 2078–2086 | Select with the five fixed options and the counts `All branches (37)`, `RFC 0004 Core (10 + sub)`, `RFC 0007 Method Facts (10)`, `Pattern Grammar (FR7)`, `Policy & Determinism (FR5/9)` | `All branches (${DATA.frs.length})` and one `<option>` for each `nav.branches` entry: `${shortAlias(fr)} ${humanLabel(fr.label)} (${subtreeSize(fr)})`. |
| 2058 | `d.decision === "selected"` | `ACTIVE_DP.has(d.id)` |

### 3.5 Design Matrix

State: `mxMode` (`fr_dp`, `ca_fr`, `dp_mod`), `mxScope` (a scope ID), `mxDepth` (`direct`, `leaves`), `mxDisplay` (`symbols`, `focus`, `unknown`), `mxRowFilter` (`all`, `coupled`, `unknown`, `uncoupled`), `mxCompact`, `mxImpactDp`. Inputs: the active snapshot (`matrices`, `master`, `matrix_order`, `impacts`), `DATA.influences`, `DATA.couplings`, `DATA.needs`, `DATA.modules`, `nav.default_scope`.

The default `mxScope` is `nav.default_scope`. The mode `fr_dp` draws the matrix of `mxScope`, or the master when `mxDepth === "leaves"`. The cell codes are `D`, `X`, `C`, `0`, `?` as in section 2.5. The matrix cell inspector uses `getCellRecords(dp, fr)`. The hover ribbon text for a cell comes from the first applicable influence record.

| Line | Hard-code | Replacement |
|---|---|---|
| 1061 | `mxScope: "dp.explicit_controls"` | `DATA.nav.default_scope` |
| 2143 | Columns of `ca_fr` are the FRs with no parent or with parent `dp.explicit_controls`. Columns of `dp_mod` are the DPs with `decision === "selected"`. | `ca_fr` Level-1 columns are the FRs whose parent DP controls a root FR (`!BY_ID[BY_ID[f.parent].controls[0]].parent`), plus the root FRs. `dp_mod` filters with `ACTIVE_DP.has(d.id)`. |
| 2198 | `Leaves only (32)` | `` `Leaves only (${DATA.leaf_fr_ids.length})` `` |
| 2315 | `SCOPE_ORDER.map(...)` and the size label `${ordered_dps.length}×${ordered_dps.length}` (this is wrong for a matrix with more FRs than DPs) | `snap().matrix_order.map(...)` with `${ordered_frs.length}×${ordered_dps.length}` |
| 2321 | `All sub-levels (Master 32×32)` | `` `All sub-levels (Master ${master.ordered_frs.length}×${master.ordered_dps.length})` `` |
| 2249 | The sequence strip says `Independent (any order):` or `Triangular Order:` | Unchanged (generic). For `junction_provisional`, add "provisional". |

The impact selector marks `impacts[dp].affected_frs`. The old D11 change propagation matrix is gone. Its use now is `mxImpactDp`, and the DP inspector shows `needs`, `scenarios`, `modules`, and `pvs`.

### 3.6 SE Diagrams

State: `seTab` (`junction`, `measures`, `modstruct`, `rtm`, `fdecomp`, `reqdiag`), `seOrient`, `seMeasuresOnlyUncov`, `seReqFocus`, `seReqSingleId`, `rtmFilter`, `rtmQuery`. The canvas engine (`ACTIVE_CANVAS`, `applyCanvasTransform`, `fitCanvas`, `centerNodeOnCanvas`, `exportCanvasPng`, `wireCanvasViewport`, `wrapInteractiveCanvas`, lines 1239–1412 and 1552–1589) is copied without a change. The canvas has pan, wheel zoom, +, −, 100%, Fit, a minimap, and PNG export. PNG export builds a blob URL and an `Image`, so the page keeps the CSP `img-src blob: data:` (section 4).

Generic text of the view (reference lines 2733–2745 and 2804–2814) is kept, except:

| Line | Hard-code | Replacement |
|---|---|---|
| 2809 | `…derived directly from spec/design/*.ad.hcl` | `…derived from the model files (${DATA.files.length} files).` |

#### 3.6.1 Module Junction (D14), `buildJunctionDiagram` lines 2388–2445

Inputs: `snap().matrices`, `DP_TO_MODS`, `DATA.design.id`. The root is `buildScopeNode(DATA.design.id)`. A DP that has a matrix of its own (`s.matrices[did]`) recurses. A DP with a module shows the module. Any other leaf DP shows "No realization module declared".

| Line | Hard-code | Replacement |
|---|---|---|
| 2756 | Subtitle "Dashed amber nodes are unmapped RFC 0007 leaf DPs." | "Dashed amber nodes are leaf DPs that no module realizes." |
| 2436 | `Root` / `humanLabel(label)` and `(${classification})` | Add "provisional" when `junction_provisional`. |

The junction color table `jStyle` (S green, C amber, F red) stays.

#### 3.6.2 Measures Tree (D13), `buildMeasuresTree` lines 2447–2485

Inputs: `DATA.frs`, `criteria`, `CRIT_TO_SCENARIOS`, `snap().verified_criteria`, `seMeasuresOnlyUncov`.

| Line | Hard-code | Replacement |
|---|---|---|
| 2460 | Kicker `QUALITATIVE · n SCENARIOS` for every verified criterion | `` `${c.predicate ? "MEASURABLE" : "QUALITATIVE"} · ${n} SCENARIO(S)` `` |
| 2482 | Only the first root FR: `(FR_CHILDREN_BY_PARENT.get(DATA.design.id) \|\| [])[0]` | One synthetic root over all root FRs, as at line 2054, when there is more than one root FR. |
| 2762 | `Measures Tree (54 Acceptance Criteria)` | `` `Measures Tree (${criteriaCount} Acceptance Criteria)` `` |
| 2767 | `Uncovered only (2)` | `` `Uncovered only (${uncoveredCount})` `` |

#### 3.6.3 Module Structure (D9), `buildModuleStructureSvg` lines 2487–2541

Inputs: `DATA.modules`, `DATA.flows`, `DATA.states`. This is the one diagram with a fixed layout in the reference. The port computes the layout.

| Line | Hard-code | Replacement |
|---|---|---|
| 2489–2501 | A literal `pos` map for 11 module IDs | Layered layout. The layer of a module is the longest path through `dependencies` (the module with no dependency is layer 0). Layers become columns at x = 24 + layer × (box width + 70). Inside a layer, modules keep authored order, except that members of one frame stay adjacent. Box width is 196 for modules with ≤ 1 realized DP and 236 otherwise. Box height is 74. Row gap is 12. |
| 2502 | `width = 1084, height = 540` | The bounding box of the placed boxes plus 24 on each side. |
| 2534–2539 | Two literal frames: `S · SUMMATION (6 INDEPENDENT PROJECTIONS)` around six modules, and `INDEPENDENT FLOW (format_file)` | Frames come from data. (a) For each `flows[].steps` item that is a list with more than one module, draw one dashed blue frame `` `S · SUMMATION (${n} INDEPENDENT STEPS) · ${flow.label}` ``. (b) For each module with `contains`, draw one dashed green frame around the contained modules, titled with the module label. A frame whose members are not adjacent after layering is not drawn. |
| 2771 | `Module Structure Diagram (11 Modules · 10 Owned States)` | `` `Module Structure Diagram (${modules} Modules · ${states} Owned States)` ``, where owned states are the distinct IDs in `modules[].owns_state`. |
| 2772 | Subtitle "…the 6 order-independent S-junction projections from flow.core_load." | "Module boundaries, state ownership, dependency edges, and the independent step groups of each flow." |
| 2524 | `inv` abbreviation of invariants | Keep. |

#### 3.6.4 Traceability Matrix RTM (D6), `renderRtmTable` lines 2646–2730

Inputs: `DATA.leaf_fr_ids`, the indexes, `snap().verified_criteria`, `cycleDpSet`, `FR_TO_DECISION`. The RTM filters are `all`, `scgap`, `nomod`, `cycle`, and `decision`. The CSV export (`exportRtmCsv`, 3199–3218) keeps its columns.

| Line | Hard-code | Replacement |
|---|---|---|
| 2649 | Cycle set from `dp.explicit_controls` | `cycleDpSet(snap())` |
| 2655, 3204 | `topLevelFrOf` | `capabilityOf` (3.0) |
| 2680 | `Uncovered Criteria (2)` | The count of leaf FRs with an unverified criterion. |
| 2681 | `No Module (10)` | The count of leaf FRs whose DP has no module. |
| 2682 | `In Cycle (3)` | The count of leaf FRs whose DP is in a cycle. |

#### 3.6.5 Functional Decomposition (D5), `buildFunctionalDecompTree` lines 2543–2566

Inputs: `DATA.frs`, `FR_CHILDREN_BY_PARENT`, `selectedDpOf`, `cycleDpSet`.

| Line | Hard-code | Replacement |
|---|---|---|
| 2545 | Cycle set | `cycleDpSet(snap())` |
| 2564 | First root FR only | Synthetic root over all root FRs when there is more than one. |
| 2777 | `Functional Decomposition Tree (37 FRs · 32 Leaves)` | `` `(${DATA.frs.length} FRs · ${DATA.leaf_fr_ids.length} Leaves)` `` |
| 2778 | "…from root FR0 through Level-1, Level-2, and Level-3 branches" | "Pure FR decomposition from the root FRs down to the leaves. A red border marks FRs in a coupling cycle." |

#### 3.6.6 Requirement Diagram (D4), `buildRequirementDiagramSvg` lines 2568–2644

Inputs: `DATA.frs`, `needs`, `dps`, `scenarios`, `FR_TO_SCENARIOS`, `selectedDpOf`, `nav.branches`, `nav.default_single_fr`, the cycle DPs of the active snapshot.

The presets are `cycle` (only when the active snapshot has a known cycle), one `branch:<fr>` for each `nav.branches` entry, and `single`. When `seReqFocus` names a preset that the active snapshot does not offer (for example, after a context switch), the app falls back to the first preset.

| Line | Hard-code | Replacement |
|---|---|---|
| 2571–2572 | Focus `cycle` uses the FRs `fr.pattern_behavior`, `fr.empty_view_history`, `fr.dispatch_assertions`. | The FRs paired with the DPs of the first cycle of the first matrix with a cycle: for each DP of `cycles[0]`, the FR of `dp.controls` that is in that matrix's `ordered_frs`. |
| 2573–2576 | Presets `l1_rfc4` and `l1_rfc7` filter `FR_CHILDREN_BY_PARENT.get("dp.explicit_controls")` by file | Removed. One preset for each branch. |
| 2577–2580 | Presets `pattern` (`dp.pattern_grammar`) and `policy` (`dp.profile_policy` and `dp.canonical_order`) | Removed. `branch:<fr>` uses `nav.branches[i].frs`. |
| 2582 | `BY_ID[state.seReqSingleId] \|\| DATA.frs[1]` | `BY_ID[state.seReqSingleId] \|\| BY_ID[nav.default_single_fr]` |
| 2788 | `Coupled Cycle Focus (3 FRs)` | `` `Coupled cycle (${n} FRs)` `` |
| 2789–2792 | Options `RFC 0004 Level-1 (10 FRs)`, `RFC 0007 Method Facts (10 FRs)`, `Pattern Grammar Branch (8 FRs)`, `Policy & Determinism (4 FRs)` | One option for each branch: `` `${shortAlias(fr)} ${humanLabel(fr.label)} (${frs.length} FRs)` ``. |
| 2793 | `Single FR Focus…` | Keep. |

The four swim lanes (needs, FRs, DPs, scenarios) and the relation labels `«deriveReqt»`, `«satisfy»`, `«verify»` stay.

### 3.7 Decisions

State: `decFilter` (`all`, `proposed`, or a file name), `decQuery`. Inputs: `DATA.decisions`, `BY_ID` for DPs and FRs, `decision.candidates[].feasibility` and `.information`.

The Decisions view also carries the trade study of the dropped D12: each candidate shows its basis and feasibility.

| Line | Hard-code | Replacement |
|---|---|---|
| 2823–2825 | `dec.file !== "00-language.ad.hcl"`, `"10-method-facts.ad.hcl"`, `"20-pattern-grammar.ad.hcl"` | `decFilter === <file>` compares `dec.file`. |
| 2892–2896 | Chips `All (17)`, `RFC 0004 (4)`, `RFC 0007 (9)`, `RFC 0005/0006 (4)`, `Open Proposal (1)` | `` `All (${n})` ``, one chip for each distinct `dec.file` in `DATA.decisions` (`fileBase(file) (count)`), and `Open proposal (n)` only when `n > 0`. |
| 2856 | `${n} candidates · Info: unknown` | `` `${n} candidates · basis: ${basisSummary}` ``, with `basisSummary` from `information.basis` of the candidates. |
| 2886, 2887 | Counts | Already data-driven. |

### 3.8 Risks and Findings

State: `riskTier` (`design`, `evidence`, `all`), `riskCode`, `riskQuery`. Inputs: `snap().findings`, `finding_counts`, `support_gap_inf`, `error_count`, `DATA.couplings`, `DATA.contexts`, `DATA.assumptions`, `guide.codes`.

| Line | Hard-code | Replacement |
|---|---|---|
| 2908, 2909 | `designCodes` and `evidenceCodes` literal lists | `codesOfTier(tier)` = the codes of `finding_counts` with `guide.codes[code].tier === tier`, in `guide.codes` key order. |
| 2914–2918 | Support-gap rows built with the message "Claimed … effect has provenance citation(s) but no machine-assessed reviewed support." | The message of 2.5: `The claimed influence from X to Y has no reviewed support.` |
| 2958 | `codeCls` danger for `incomplete_feedback_contract` and `missing_leaf_scenario` | `severity === "error"` is `danger`. A design-tier warning is `warn`. An evidence-tier warning is `unk`. |
| 2969 | `0 Errors · n Warnings` | `` `${s.error_count} Errors · ${s.warning_count} Warnings` `` |
| 2930 | `safetyFields` list of four names | Keep: the four fields are part of the language (`iteration_bound`, `convergence`, `stopping`, `failure_behavior`). |

The code chips show `guide.codes[code].meaning` as the title and the `action` in the row.

### 3.9 Inspector drawer

State: `drawerStack` (a stack of `{type: "entity", id}` or `{type: "cell", fr, dp}`). Inputs: `BY_ID`, `snap()`, all indexes, `getCellRecords`. Functions: `openInspector`, `closeInspector`, `renderCellInspector`, `renderEntityInspector`. The back stack, the Esc handling, and the backdrop stay.

| Line | Hard-code | Replacement |
|---|---|---|
| 3035 | Cell inspector `inCycle` tests `matrices["dp.explicit_controls"].cycles` | Reads the cell code. A cell is a cycle cell when the grid code is `C`. The inspector finds the code with `cellCode(scopeId, fr, dp)`, which looks in `snap().master` first and then in each `snap().matrices`. |
| 3058 | `No applicable influence declared under ${state.ctxKey}.` | Keep. It uses the active key. |

New content (small): the DP inspector lists `inactive_influences` whose `from_dp` is the DP (title "Declared influences of an inactive DP"). The FR inspector shows `inherited_from`. The module inspector shows `contains` and `within`. The criterion inspector shows `predicate`.

### 3.10 Command palette

State: `cmdOpen`, `cmdIndex`, `cmdHits`. Inputs: `SEARCH_INDEX`, built from `BY_ID` (lines 3167–3170). The default list (no query) is the first 18 entries of kinds `coupling`, `fr`, `dp`, `decision`, `module` (line 3177). No hard-code. The input placeholder is in 3.1.

### 3.11 Guide modal

State: `guideOpen`. Static chrome (lines 895–926) plus the dynamic finding-code table: `guide.codes`, `guide.junctions`, `guide.classifications`. The matrix symbols (X diagonal, X off-diagonal, X cycle, justified zero, unknown, junctions S/C/F) are generic Axiomatic Design text and stay. The intro line is in 3.1.

### 3.12 Operating-context switcher

State: `state.ctxKey`. Inputs: `nav.contexts`, `DATA.snapshots`. Switching sets `state.ctxKey` and calls `render(false)`. If the active matrix scope or the active requirement-diagram preset does not exist in the new snapshot, the app resets it (`mxScope` to `nav.default_scope`, `seReqFocus` to the first preset). The hash does not hold the context. Hard-codes: lines 841–847, 863, 1044, 1682–1687, 3269, 3272 (see 3.1 and 3.2).

### 3.13 Exports and print

- Export assessed JSON, `exportModelJson` (3190–3197): writes `DATA` with a replacer that drops `_kind`. File name in 3.0.
- Export RTM CSV, `exportRtmCsv` (3199–3218): the columns of the reference. The text is built from the active snapshot.
- Export PNG: `exportCanvasPng` (1301–1343). No change.
- Print: `window.print()` and the print stylesheet (CSS lines 772–776). The print rule hides the rail, the topbar, drawers, modals, toolbars, and canvas controls. It stays.

### 3.14 Hash routing

State: `location.hash`. Functions: `syncHash`, `applyHash` (3233–3259). The routes are `#overview`, `#board`, `#tree/<domain>`, `#matrix/<scope>` (a scope ID or `master`), `#se/<tab>`, `#decisions`, `#risks`, `#inspect/<id>`, and `#<id>`. `applyHash` validates `<scope>` against the active snapshot. The route list is generic; there is no hard-code. The tree domain route (`#tree/<domain>`) is read at 3253.

### 3.15 Keyboard

`⌘K` and `Ctrl+K` toggle the palette. `/` opens it outside a field. `?` opens the guide. `1`–`7` switch views in the order overview, board, tree, matrix, se, decisions, risks. `Esc` closes the palette, then the guide, then the drawer. The handler is at lines 3478–3507. No hard-code.

### 3.16 Selected-DP semantics

Section 3.0 changes the reference rule "the selected DP is the DP with `decision === "selected"`" to "the active DP". With the default snapshot both are equal. With `--candidate`, `selection` activates the DPs of that candidate, whatever their lifecycle. The reference rule would then draw the rejected DPs of the unselected candidate and hide the DPs of the requested one. The active rule follows the assessment. The Go test in section 7.3 ("Active DP semantics") covers it.

## 4. Asset plan

Three embedded files replace the old 17.

| File | Derived from | Change |
|---|---|---|
| `assets/workbench.css` | Reference lines 7–777, verbatim | Two edits: `.ctx-seg` columns (line 180, see 3.1), and a rule for `.noscript-notice`. No other change. The file has no `@import`, no `url(`, no font file, and no network reference. |
| `assets/workbench.html.tmpl` | Reference lines 1–6 and 779–926 | The head, with `<title>{{.Title}}</title>`, a CSP `<meta>`, and `<style>{{.CSS}}</style>`. The body shell with the edits of 3.1. A `<noscript>` block directly after `<body>`. Then `<script id="model-data" type="application/json">{{.Payload}}</script>` and `<script>{{.Script}}</script>`. |
| `assets/workbench.js` | Reference lines 930–3513 | The generalizations of section 3. The script is wrapped in the same IIFE. It reads the payload with `JSON.parse(document.getElementById("model-data").textContent)`. |

Template data: `Title string`, `CSS template.CSS`, `Payload template.JS`, `Script template.JS`. `Payload` holds the bytes of `json.Marshal(payload)`. The CSS and the script are embedded constants, so they are trusted. Model text reaches the page only through the payload, which Go escapes (section 2.1).

`<noscript>` notice, shown at the top of the body: "This page needs JavaScript. It draws the design views in the browser. Enable JavaScript, or run `adhcl validate` for the text report." A `<style>` inside `<noscript>` is not used. The CSS class `.noscript-notice` styles it. The shell hides `#view-root` content because it is empty without JavaScript.

CSP (recommended): `<meta http-equiv="Content-Security-Policy" content="default-src 'none'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; img-src blob: data:">`. It makes "no network request" a browser rule. The browser smoke test (section 7) opens each view, runs one PNG export, and checks for CSP violations. If the export download is blocked, remove `img-src` limits for `blob:` only after the test shows the cause.

The reference `<script id="model-data">` is on line 928. The new template puts it before the app script, as the reference does.

## 5. Go file plan

### 5.1 Layout

```
internal/diagram/
  records.go        Payload, Header, record structs, Build-time helpers for lists
  snapshots.go      Snapshot, matrix record, impact, findings, per-context builder
  navigation.go     Nav, topBranches, Guide, finding-code table (tier, bulk)
  build.go          Run, Build(runs, active), builder (index, numbers)
  render.go         Render(w, Payload)
  assets/workbench.html.tmpl, workbench.css, workbench.js
```

Types the slices share:

```go
// Run is one assessment of the design under one operating context.
type Run struct {
	Key    string // "unconditional" or a context ID
	Result validate.Result
}

func Build(runs []Run, active string) (Payload, error) // runs[0] need not be active
func Render(w io.Writer, payload Payload) error
```

`Build` returns an error when the run with key `active` has a nil snapshot (the existing message "core assessment is blocked"). A run for another key with a nil snapshot is recorded in `nav.contexts` as not available and gets no entry in `snapshots`.

### 5.2 Existing files

| File | Action | Reason |
|---|---|---|
| `build.go` | Rewrite | Keep `builder`, `newBuilder`, `number`, `controls`, `files()` and the `aliases` index (used by `matrixLabel`). Drop `Page`, `Finding`, `Ref`, the `ref`, `refs`, `modelRefs` helpers, the `anchors` index, and `defaultImpact`. `Build` takes `[]Run`. |
| `presentation.go` | Rewrite | Keep `classificationMeaning`, `junctionMeaning`, `CodeGuide`, `codeGuides`. Move them to `navigation.go` as `guide` data. Delete `Tab`, `tabDefinitions`, the tab ID constants, the `label*` constants, and `openItemCodes`. File is then empty and is deleted. |
| `facts.go` | Delete | `Fact`, `Part`, `Health`, `OpenItem`, `FindingGroup`, `GuideExamples`, `plural`, `summary`, `openItems`, `nextStep`, `risks`, `groupFindings`, `guideExamples`, `tabs` serve the old tabs. The app computes the counts. |
| `lists.go` | Delete | The old tab rows. Reusable: `location`, `isLeafFR` (replaced by `assessment.LeafFRs`), `verifies`, `stringRefs`. Move `location` and `containsRef` into `records.go`. |
| `matrix.go` | Delete | Reusable: `orderedScopes`, `matrixLabel`, `masterScopeID`. Move them into `snapshots.go`. `designOrder` is replaced by `assessment.DisplayOrder`. `matrixCell`, `effectCell`, `cellReasons`, `joinReasons`, `countUnknown`, `scopeGrid`, `scopeCouplings` are replaced by the cell code rule. |
| `sections.go` | Delete | Reusable: `text`, `criterionPredicate`, `criterionValue`, `scalarValue`. Move them into `records.go`. `information` and `Cards` are dropped. |
| `views.go` | Delete | `decisions()` and `couplings()` become record builders in `records.go`. `junctions()`, `expects()`, `flows()` and their view types are dropped. Reuse the candidate-feasibility lookup from `decisions()` for `candidates[].feasibility`. |
| `render.go` | Rewrite | One template, three embedded files, `template.JS` payload. Drop the funcs (`wbr`, `ref`, `tag`, and so on). |
| `grid.go` | Delete | Size guard and grid HTML of the old tabs. |
| `layout.go`, `layout_graph.go`, `layout_tree.go` | Delete | Go layout of the trace map and the old SE SVG. The app lays out in the browser. |
| `systems.go` | Delete | Reusable: `topBranch` is not needed, `impactOf` is replaced by `assessment.ImpactsAll`. |
| `systems_allocation.go`, `systems_dsm.go`, `systems_graphs.go`, `systems_matrices.go`, `systems_mdm.go`, `systems_n2.go`, `systems_propagation.go`, `systems_tables.go`, `systems_text.go`, `systems_trees.go`, `systems_vcrm.go` | Delete | The fourteen SE diagrams in Go. The cutover keeps six diagrams, and the app draws them. |
| `assets/page.css`, `page.html.tmpl`, `page.js` | Delete | Replaced by the `workbench.*` files. |
| `assets/se_graphs.tmpl`, `se_matrices.tmpl`, `se_tables.tmpl`, `se_trees.tmpl` | Delete | Old SE sections. |
| `assets/tab_architecture.tmpl`, `tab_business.tmpl`, `tab_engineering.tmpl`, `tab_guide.tmpl`, `tab_product.tmpl`, `tab_risks.tmpl`, `tab_start.tmpl`, `tab_systems.tmpl`, `tab_trace.tmpl` | Delete | The nine reader tabs. |
| `testdata/inherit.ad.hcl`, `testdata/systems.ad.hcl` | Keep | Fixtures for the new tests (inherited need and numbering; nested scopes, composite DPs, a cycle, modules). |
| `build_test.go` | Rewrite | Tests `Build(runs, active)` and the payload (7.2). |
| `page_test.go` | Rewrite | The fixtures and the surviving checks move to payload tests (7.2). `TestPageLinksResolve` is dropped. |
| `matrix_test.go`, `unknown_test.go` | Rewrite | They test grid codes, orders, and `possible_frs` in the payload (7.2). |
| `render_test.go` | Rewrite | Escaping, determinism, and self-containment of the new page (7.3). |
| `browser_test.go` | Rewrite | The headless-browser probe of 7.5 replaces the tab-width and map-contrast probe. Keep `chromiumPath`, `runProbe`, and the iframe pattern. |
| `impact_test.go` | Move | It tests `assessment.Impacts` only. It moves to `internal/assessment`. |
| `grid_test.go`, `layout_graph_test.go`, `layout_tree_test.go` | Delete | Their code is deleted. |
| `systems_allocation_test.go`, `systems_dsm_test.go`, `systems_graphs_test.go`, `systems_matrices_test.go`, `systems_mdm_test.go`, `systems_n2_test.go`, `systems_propagation_test.go`, `systems_tables_test.go`, `systems_trees_test.go`, `systems_vcrm_test.go` | Delete | The Go diagrams are deleted. |

New files: `records.go`, `snapshots.go`, `navigation.go`, `assets/workbench.html.tmpl`, `assets/workbench.css`, `assets/workbench.js`.

Changes outside `internal/diagram` (all small):

| File | Change |
|---|---|
| `internal/assessment/leaves.go` (new) | `LeafFRs(snapshot) []model.ID`, `LeafDPs(snapshot) []model.ID` (export of `leafFRs`, `leafDPs`). |
| `internal/assessment/verified.go` (new) | `VerifiedCriteria(snapshot) []model.ID` (rule in 2.5). Reuse `profileChecker.applies` and `applicableCriteria`. |
| `internal/assessment/order.go` (new) | `DisplayOrder(scope ScopeResult) []model.ID` (rule in 2.5). |
| `internal/assessment/impact.go` | Add `ImpactOf` and `ImpactsAll`. `Impacts` keeps its result. |
| `cmd/adhcl/diagram.go` | Per-context runs (section 6). |
| `cmd/adhcl/systems_acceptance_test.go`, `cmd/adhcl/diagram_acceptance_test.go`, `cmd/adhcl/acceptance_test.go` | Section 7. |

### 5.3 Reusable helpers

| Need | Existing helper | Where it goes |
|---|---|---|
| Hierarchy numbers | `(*builder).number`, `numbers`, `depths` (`build.go`) | Stay in `build.go`. Fill `frs[].number` and `dps[].number`, and `matrix.label`. |
| Effective needs | `assessment.EffectiveNeeds`, `NeedTrace.Inherited` (`needs.go`) | `direct_needs`, `inherited_needs`, `inherited_from`. |
| Junction | `assessment.Junction` (`needs.go`) | `matrix.junction` for classified scopes. |
| Finding-code text | `codeGuides` (`presentation.go`) | `guide.codes`. |
| Classification sentences | `classificationMeaning` | `guide.classifications`. |
| Junction sentences | `junctionMeaning` | `guide.junctions`. |
| Scope order | `(*builder).orderedScopes` (`matrix.go`) | `matrix_order`. |
| Matrix label | `(*builder).matrixLabel` (`matrix.go`) | `matrix.label`. |
| Criterion predicate | `criterionPredicate`, `criterionValue`, `scalarValue` (`sections.go`) | `criteria[].predicate`. |
| Location text | `location` (`lists.go`) | All `loc` fields and `findings[].loc`. |
| Files | `(*builder).files` (`build.go`) | `files`. |
| Candidate results | `res.Candidates` as used in `decisions()` (`views.go`) | `candidates[].feasibility`. |

## 6. CLI bridge

`validate.Run(validate.Request)` is the one API. `Request.Context` selects the context, and an empty string means unconditional. There is no function that returns several contexts, so `cmd/adhcl/diagram.go` calls `Run` once for each snapshot.

Steps in `runDiagram(request, stdout, stderr)`:

1. `active := validationRequest(request)` and `res := validate.Run(active)`. The key is `request.Context`, or `unconditional` when empty.
2. If `res.Snapshot == nil`, write the text report with `report.Render(stderr, res)` and return `1`. Nothing is written to stdout and no file changes. This is the behavior of today.
3. Read the declared contexts from `res.Snapshot.Graph.Core.Contexts` in authored order. For each key that is not the active key (`unconditional` and each context ID), call `validate.Run` with the same `Path`, `Profile`, `Candidate`, and `Version`, and with `Context` set to the ID (empty for `unconditional`). Collect `[]diagram.Run`. The active run goes first.
4. `diagram.Build(runs, activeKey)`, `diagram.Render`, and `deliverDiagram`, as today.

Rules:

- Exit `0` means the page was delivered, even if the page lists error findings. Exit `1` means the active assessment was blocked or delivery failed. Exit `2` is a usage error. These are the rules of today.
- A blocked assessment of a non-active context is not an error. The context is listed in `nav.contexts` with `available: false` and the reason, and the switcher disables it. The command writes nothing to stderr for it. A successful run still has empty stderr (`acceptanceDiagram` checks this).
- An unknown `--context` makes the first run blocked (`invalid_selection`), so it exits `1` with the report, as today.
- `--candidate` and `--profile` apply to every run.
- The input is parsed once for each snapshot. This costs time, not correctness. Do not add a shared-parse API in this work.

The README and CHANGELOG describe the new page. This plan does not edit them. Slice 5 does (section 8).

## 7. Tests

The repository rule is test first, with `// Given`, `// When`, `// Then` comments.

### 7.1 Delete

| Test file | Reason |
|---|---|
| `internal/diagram/grid_test.go`, `layout_graph_test.go`, `layout_tree_test.go` | The code is deleted. |
| `internal/diagram/systems_allocation_test.go`, `systems_dsm_test.go`, `systems_graphs_test.go`, `systems_matrices_test.go`, `systems_mdm_test.go`, `systems_n2_test.go`, `systems_propagation_test.go`, `systems_tables_test.go`, `systems_trees_test.go`, `systems_vcrm_test.go` | The Go diagrams are deleted. The behaviors that survive are covered by 7.3 and 7.4. |
| `internal/diagram/render_test.go` | Tests the old HTML (`TestRenderPresentationContract`, `TestRenderUsesTraceMapGeometry`, `TestMapNodesDoNotOverlap`, `TestGapCellRendersOneTag`, `TestLongBoxIDWrapsBeforeItIsCut`). Rewritten in 7.2. |
| `internal/diagram/page_test.go` | `TestPageLinksResolve` tests in-page anchors. The page has no anchors for records now. The other tests move (7.2). |
| `cmd/adhcl/systems_acceptance_test.go` | Tests the SE sections and the size guard. |

### 7.2 Rewrite

| Test | New form |
|---|---|
| `build_test.go` `TestBuildRejectsBlockedAssessment`, `TestBuildIncludesDesignAndFindings` | Call `Build(runs, key)`. Blocked active run returns an error. The payload has the design ID and the findings. |
| `page_test.go` `TestChildRequirementInheritsNeedInListsAndImpact` | Payload: `frs[fr.first].inherited_needs == ["need.outcome"]`, `inherited_from == ["fr.root"]`, and `snapshots[...].impacts["dp.first"].needs`. Use `testdata/inherit.ad.hcl`. |
| `page_test.go` `TestHierarchyNumbersAndInactiveDP` | Payload: `frs[].number` and `dps[].number`. An inactive DP has no number. |
| `page_test.go` `TestMatrixCellsShowDiagonalAndBasis` | Cell codes `D`, `X`, `0`, `?` in `grid`. |
| `page_test.go` `TestEveryFindingCodeHasGuideText` | Keep the loop over `result.Codes()`, checking `guide.codes[code]` has meaning, action, and a tier. |
| `matrix_test.go` | `TestMatrixShowsDeclaredInfluence`, `TestMasterMatrixCellsEqualAssessedMasterCells`, `TestMasterMatrixShowsUnknownForUnlistedCell`, `TestMatrixOrdersDecoupledScopeByDesignOrder` become tests of the `grid`, `ordered_frs`, `ordered_dps` fields. |
| `unknown_test.go` | The unknown cell is `?`. The default zero is `0`. `impacts[dp].possible_frs` contains the FR. |
| `impact_test.go` | Keep (it tests `assessment.Impacts`). Move it to `internal/assessment/impact_diagram_test.go` and add `ImpactsAll` cases. |
| `render_test.go` | See 7.3. |
| `browser_test.go` | See 7.5. |
| `cmd/adhcl/diagram_acceptance_test.go` | Keep every check. Add: the page has one `model-data` script, one `<noscript>`, no `http`/`https` URL, and a `snapshots` entry for each context of the fixture. The finding-code loop now looks for each code in the payload. |
| `cmd/adhcl/acceptance_test.go` lines 161–162 | Replace the "systems engineering diagrams" entry with `acceptanceWorkbench`. |

### 7.3 New tests

- **Payload determinism.** Build twice from the same runs and compare the JSON bytes. Render twice and compare the page bytes.
- **Escaping.** Set a need statement to `</script><script>alert(1)</script>` and a source title with U+2028. Render. Count `</script` in the page: it must equal the number of script elements in the template (two). The payload JSON must contain `\u003c/script\u003e` and `\u2028`.
- **Per-context snapshots.** For `testdata/spec/examples/requirements_hcl.ad.hcl` (contexts present), `snapshots` has `unconditional` and every context. The `context_id` of each entry matches its key. The unknown counts of the unconditional snapshot are not lower than the contextual one for a model whose zeros are scoped to a context. A blocked non-active run gives `nav.contexts[].available == false` and no snapshot.
- **Default context.** `nav.default_context` equals `unconditional` without `--context` and the ID with it.
- **Junction kind.** A classified decoupled scope gives `C` and `junction_provisional == false`. An unresolved scope with a cycle gives `F` and `junction_provisional == true`. An unresolved scope with cross effects and no cycle gives `C`. An unresolved scope with none gives `S`.
- **Cell codes.** A fixture with a three-DP cycle gives `C` for the four cross cells of the cycle and `X` for a cross cell outside it. A paired non-material cell is not `D`.
- **Display order.** `DisplayOrder` equals `ScopeResult.Order` when that exists. For an unresolved scope with a cycle, the cycle members are adjacent and every known precedence edge between different units runs forward. `ordered_frs[i]` is paired with `ordered_dps[i]`. A scope with no pairing keeps the authored order. This test is in `internal/assessment`.
- **Verified criteria.** A scenario under a context verifies its criterion only in that context's snapshot. A scenario without steps verifies nothing.
- **Impacts.** A non-leaf DP has an impact from its sibling column. A leaf DP has the master column. The result of `Impacts` is unchanged.
- **Tiers.** `support_gap` and `unresolved_feasibility` have tier `evidence`. `missing_leaf_scenario` has tier `design`. Influence support gaps are in `support_gap_inf`, not in `findings`, and `finding_counts["support_gap"]` counts both.
- **Presence.** A module without `owns_state` has no key. A module with `owns_state = []` has `[]`.
- **Nav presets.** For a fixture with one root FR and two non-leaf Level-1 FRs, `nav.branches` has two entries and `frs` holds the next-level FRs. With two root FRs, `branches` are the roots. A model with no cycle gives no cycle preset input (the app tests `has_known_cycle`).
- **Active DP semantics.** With `--candidate` that activates a rejected DP, `active_dp_ids` contains it and `decision` stays `rejected`.
- **Self-containment.** The rendered page has no `<link`, no `@import`, no `url(http`, no `src="http`, and no `href="http`. The only `http://` text is the SVG namespace in the script. The page contains a `Content-Security-Policy` meta tag with `default-src 'none'`.

### 7.4 Acceptance in `cmd/adhcl`

`acceptanceWorkbench` runs the binary on `examples/architecture.ad.hcl`, `examples/minimal.ad.hcl` (no contexts: one snapshot, no cycle), `examples/project`, and the `--candidate`/`--context` case. It checks exit codes, empty stderr on success, and that `-o` replaces a file.

### 7.5 Browser smoke test

Pattern: `internal/diagram/browser_test.go` (headless Chromium, a probe script appended before `</body>`, an iframe of the tested width, `--dump-dom`, skip when no Chromium). The new probe runs after the app has booted. For each width (390, 1280) and each request of the old list, it does:

1. Collects `window.onerror` and `console.error` text into `errors`. It must stay empty.
2. For each view hash in `#overview`, `#board`, `#tree`, `#matrix`, `#se/junction`, `#se/measures`, `#se/modstruct`, `#se/rtm`, `#se/fdecomp`, `#se/reqdiag`, `#decisions`, `#risks`: sets the hash, dispatches `hashchange`, and records whether `#view-root` has content and whether the document is wider than the viewport.
3. Clicks the first `[data-inspect]`, checks that the drawer opens, and presses Esc.
4. Clicks each `[data-set-ctx]` button and checks `#view-root` still has content.
5. Opens the palette with a `keydown` of `k` with `ctrlKey`, and types a query.
6. Reads `performance.getEntriesByType("resource")` and requires none except the document.
7. Counts `securitypolicyviolation` events and requires none.

Go asserts the JSON result. The test needs Chromium and says so when it skips.

### 7.6 Makefile

No new target. `diagram-example-check` builds `bin/adhcl`, regenerates `examples/architecture.ad.hcl`, and runs `cmp` against the committed `examples/architecture-diagram.html`. Slice 5 regenerates that file with `bin/adhcl diagram -o examples/architecture-diagram.html examples/architecture.ad.hcl`. `validate-examples` already makes a page from each example and keeps working. `verify` is unchanged. `make check-design` must keep passing: the design files change in a separate task.

## 8. Implementation slices

The slices have disjoint files. Slices 1 to 4 can run in parallel. Slice 5 starts when they land.

### Slice 1: assessment helpers

Files: `internal/assessment/leaves.go`, `verified.go`, `order.go` (new); `internal/assessment/impact.go`; `internal/assessment/leaves_test.go`, `verified_test.go`, `order_test.go`, `impact_all_test.go` (new); `internal/diagram/impact_test.go` (moved into `internal/assessment`).

Provides (exact signatures):

```go
func LeafFRs(snapshot *selection.Snapshot) []model.ID
func LeafDPs(snapshot *selection.Snapshot) []model.ID
func VerifiedCriteria(snapshot *selection.Snapshot) []model.ID
func DisplayOrder(scope ScopeResult) []model.ID
func ImpactOf(snapshot *selection.Snapshot, matrix Matrix, dp model.ID) Impact
func ImpactsAll(snapshot *selection.Snapshot, scopes []ScopeResult) []Impact
```

Consumes: nothing. The rules are in sections 2.4, 2.5 and 7.3.

### Slice 2: records, navigation, build, render, Go cutover

Files: `internal/diagram/records.go`, `navigation.go`, `build.go` (rewrite), `render.go` (rewrite), `records_test.go`, `navigation_test.go`, `build_test.go` (rewrite). This slice also deletes the old Go sources and their tests, because the new `Build` removes the types they use: `presentation.go`, `facts.go`, `lists.go`, `matrix.go`, `sections.go`, `views.go`, `grid.go`, `layout.go`, `layout_graph.go`, `layout_tree.go`, `systems*.go`, `grid_test.go`, `layout_graph_test.go`, `layout_tree_test.go`, `systems_*_test.go`, `render_test.go`, `page_test.go`, `matrix_test.go`, `unknown_test.go`. Slice 3 reads the helper code of `matrix.go` from git history, and slice 5 writes the replacement tests.

Provides: `Payload`, `Header`, all record types of section 2.4, `Nav`, `Guide`, `Run`, `Build(runs, active)`, `Render(w, payload)`, `(*builder)` with the indexes and numbers, and the helpers `location`, `containsRef`, `text`, `criterionPredicate`. `render.go` embeds `assets/workbench.html.tmpl`, `workbench.css`, and `workbench.js`.

Consumes: `Snapshot` and `(*builder).snapshots(runs []Run) map[string]Snapshot` from slice 3, `LeafFRs` and `LeafDPs` from slice 1, and the three asset files of slice 4. Slice 3 declares the type `Snapshot` and the method signature in its first change, so slice 2 can build on them. Agree the type name `Snapshot` and the method name `snapshots` now.

### Slice 3: snapshots

Files: `internal/diagram/snapshots.go`, `snapshots_test.go`. It re-creates `orderedScopes`, `matrixLabel`, and `masterScopeID` from the old `matrix.go` (slice 2 deletes that file).

Provides: `Snapshot`, `MatrixRecord`, `ImpactRecord`, `FindingRecord`, and `(*builder).snapshots(runs)`.

Consumes: `DisplayOrder`, `VerifiedCriteria`, `ImpactsAll` from slice 1; `builder`, `Run`, `location` from slice 2; the payload rules of 2.5.

### Slice 4: client assets

Files: `internal/diagram/assets/workbench.html.tmpl`, `workbench.css`, and `workbench.js`. This slice also deletes the 17 old files in `internal/diagram/assets`.

Provides: the page shell and the app. It consumes only the JSON contract of sections 2 and 3. The browser smoke test of section 7.5 checks it on pages that `Build` and `Render` make from the example models.

Consumes: nothing from Go. The template data contract is `Title`, `CSS`, `Payload`, `Script` (section 4).

### Slice 5: CLI, tests, docs, integration

Files: `cmd/adhcl/diagram.go`, `cmd/adhcl/diagram_acceptance_test.go`, `cmd/adhcl/acceptance_test.go`, `cmd/adhcl/systems_acceptance_test.go` (delete); `internal/diagram/render_test.go`, `browser_test.go`, `page_test.go`, `matrix_test.go`, `unknown_test.go` (new content, section 7); `README.md`, `CHANGELOG.md`, `examples/architecture-diagram.html`.

Consumes: all of slices 1 to 4.

Done when: `make verify` passes, including `diagram-example-check`; the browser smoke test passes on a machine with Chromium; and every hard-code row of section 3 is gone from `workbench.js`. Check the last point with `grep -nE 'explicit_controls|pattern_grammar|accepted_edits|rfc[0-9]|RFC|Event Modeling|Bangsi|00-language|10-method' internal/diagram/assets/workbench.js`, which must print nothing.
