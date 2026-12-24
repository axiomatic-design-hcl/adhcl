# Changelog

All notable changes to this project are documented in this file. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## Unreleased

### Added

- The diagram page has a guide that explains Axiomatic Design in plain words, with examples from the shown design and links to further reading.
- New views: What each need gets, Build order, What if, Zigzag, Needs to FRs, DPs to PVs, and Premises.
- A matrix cell can be tried without its influence. The page shows the class that `adhcl` derives for that level.
- The page names the operating contexts that check criteria which the active context leaves unchecked.
- The assessed JSON has the language contract, a fingerprint of the input text, the default cells, the expectations, and, for each matrix, the build stages and one trial for each cross influence of a sibling scope. Each influence states its `source_locator` when the design gives one.

### Changed

- `adhcl diagram` writes a new page. It groups its views by reader in four sections: Overview, Product, Engineering, and Axiomatic Design. Press `1` to `4` to switch between them. They replace the seven views of v0.3.0. Domain Board and Requirements Tree are replaced by Zigzag and the matrices between the domains.
- The page offers a tab only when the design has records for it.
- The address of the page names the tab, the selection, and the operating context. Links to views of an older page open the overview.
- The six systems engineering diagrams are separate tabs. The spec panel stays open beside the page and follows the selection.
- `adhcl` is built with `github.com/hashicorp/hcl/v2` v2.25.0 and `github.com/zclconf/go-cty` v1.20.0.

### Fixed

- The requirement diagram marks a requirement that has no acceptance criterion with a dashed box, as it does for a missing need, design parameter, or check.
- `adhcl version` no longer prints `adhcl dev` for a binary installed with `go install github.com/axiomatic-design-hcl/adhcl/cmd/adhcl@vX.Y.Z`. Without a linker-injected version, it prints the module version that Go records in the binary. `make build` still prints `adhcl dev`.

## v0.3.0

### Changed

- `adhcl diagram` writes a new page: one self-contained interactive workbench. The page needs JavaScript and shows a notice without it. It has seven views: Overview, Domain Board, Requirements Tree, Design Matrix, SE Diagrams, Decisions, and Risks & Findings. Press `1` to `7` to switch between them.
- The page has an inspector for each record with a back control, a search over all records (`Ctrl+K`, `⌘K`, or `/`), and a guide (`?`).
- The inspector links each record to its raw `.ad.hcl` source. A source panel slides in from the right with the record's lines highlighted. The **Source** button in the top bar opens any core file of the input.
- The page has a light and a dark color theme. It opens in the saved choice or the system color scheme, and the **Dark mode** button in the top bar switches between them. Muted text and the zero and unknown matrix cells of the light theme are darker, so that their contrast meets WCAG 2.2 AA.
- The Design Matrix view shows the FR-DP matrix of a sibling scope or of the master scope, the coupling-to-FR view, and the DP-to-module view. You can select a DP to see which FRs it affects.
- The SE Diagrams view has six diagrams on one canvas that you can pan and zoom: Module Junction, Measures Tree, Module Structure, Traceability Matrix, Functional Decomposition, and Requirement Diagram. Each diagram says what it is, how to use it, and who reads it.
- The page embeds one assessed snapshot for the unconditional design and one for each declared context, and a context switcher selects between them. `--context` selects the snapshot that is active when the page opens. Without `--context`, the page opens on the unconditional snapshot.
- The page exports the assessed JSON, the requirements traceability matrix as CSV, and the visible diagram as PNG. Printing uses a print stylesheet.
- The assessed JSON holds the text of each core file as `adhcl` read it (`source_texts`), and each record and influence states the last line of its block (`end_line`).

### Removed

- The nine reader tabs of the page from v0.2.0: start, business, product, architecture, engineering, trace and impact, risks and evidence, systems engineering, and guide. The seven views replace them. The page no longer shows all tabs in order without JavaScript.
- The SVG trace map. The impact of a DP is now in the Design Matrix view and in the inspector.
- The systems engineering diagrams that the page does not keep: the design structure matrix, the multi-domain matrix, the verification cross-reference matrix, the allocation matrix, and the module dependency N² chart. The domain mapping matrix moved into the Design Matrix view, the change propagation matrix moved into its DP impact selection and the inspector, and the trade study table moved into the Decisions view.

## v0.2.1

### Changed

- Building from source now requires Go 1.26 or later. CI verifies against Go 1.26.x and 1.27.x instead of the unsupported Go 1.25 series.

### Security

- Use Go 1.26.9 or later to build binaries with fixes for the `html/template` vulnerabilities GO-2026-6599 and GO-2026-6600. Go 1.25 has no fixes for these vulnerabilities. The release toolchain is Go 1.26.11.

## v0.2.0

### Added

- Add `adhcl diagram`. The command runs the same assessment as `adhcl validate` and writes one self-contained HTML page. It accepts the same `--profile`, `--candidate`, `--context`, and `--` options.
- The command writes the page to stdout. Use `-o FILE`, `--output FILE`, or `--output=FILE` to write it to a file. A blocked assessment writes its report to stderr and does not change the output file.
- Exit code 0 means that the command delivered the page, also when the page shows error findings. Exit code 1 means that the core assessment was blocked or the delivery failed. Use `adhcl validate` as the gate in CI.
- The page has one tab for each reader: start, business view, product view, architecture view, engineering view, trace and impact, risks and evidence, and a guide to the method.
- The business and product views list the needs, constraints, stakeholders, capabilities, FRs, acceptance criteria, and scenarios. FRs and DPs have hierarchy numbers such as `1.2.1`, and the alias from the source document.
- The architecture view shows each design matrix with its classification, design order, and expectation. A cell off the diagonal has its own color. A table under each matrix gives the reason for each cell and marks it as stated in the source or inferred.
- The engineering view lists the process variables, the module contracts, the flows, and the module junctions. A module junction is S, C, or F. The page derives it from the classification of the matrix.
- The trace view has a trace map, a change impact table, and a trace table from each need to its leaf FRs, DPs, modules, and scenarios.
- The risks view lists the open items, the design risks, the assumptions, the evidence, and the findings grouped by code. The guide gives a meaning and an action for each finding code.
- A child FR without `need` takes the needs of its parent FRs. The lists, the trace map, and the change impact use this rule from the schema. Change impact also lists the scenarios that test a criterion of a parent FR.
- Each record has one home row on the page. Every other mention of the record links to that row.
- Without JavaScript, the page shows all tabs in order. When you print the page, each tab starts on a new page.
- Add `examples/architecture-diagram.html`, made from `examples/architecture.ad.hcl`. The `make diagram-example-check` target makes sure that the committed page matches the output of the command.
- The `validate-examples` target also makes a diagram from each example.

## v0.1.1

### Added

- Add a sample architecture diagram and a plan for a future `adhcl diagram` command.

### Changed

- `validate.Result.Snapshot` gives the selected design when the core assessment completes. It is nil when the assessment is blocked.

## v0.1.0

### Fixed

- Address implementation-review findings R1–R15. Ambiguous control matching retains at most two witness pairings, and matrices retain sparse facts and scoped defaults without allocating implicit unknown cells.
- Enforce logical leaf state ownership, nonempty cell scopes, exact candidate evidence references, cross-decision DP separation, and attachment label uniqueness even when envelopes or core resolution fail.
- Qualify measured estimates against explicit information requests, applicable scenarios, and complete operational predicate coverage. Observed required failures produce `infeasible_candidate`; finite all-success samples retain uncertainty.
- Preserve independent candidate estimates and their sampling, confidence, exposure, and information bounds through composition and text output.
- Retain qualitative criterion and shared-PV review gaps. Keep unsupported structural results and other unresolved obligations visible in the summary.
- Include owner contracts, implementation identity, source ranges, core and attachment revisions, snapshot identity, and invocation input identity in owner output.

### Changed

- `validate.Run(validate.Request)` returns a composed `validate.Result` without a writer or CLI dependency. The command adapter renders the result and translates operation failure into a process exit code.

### Added

- Add `adhcl version`. It prints `adhcl dev` for development builds and the version that the linker injects for release builds.
- Add `adhcl validate` with `--profile source|architecture`, `--candidate REF`, `--context REF`, and `--` to end option parsing.
- Add command help through `adhcl --help`, `adhcl -h`, and `validate --help` or `version --help` when given as the only argument.
- Add exit code 2 for invalid command lines.
- Add input selection for one `.ad.hcl` file, a directory of immediate `*.ad.hcl` files, and an explicit `.ad.project.hcl` manifest. Symbolic links resolve before identity and containment checks.
- Add syntax admission, schema decoding, and graph resolution for core files.
- Add snapshot selection for candidates and contexts.
- Add core assessment. It covers sibling-set classification, cell records, hierarchy refinement, expectations, support gaps, candidate evidence bounds, and profile completeness.
- Add attachment owners `terraform_binding`, `event_model_link`, and `html_view`. Binding and behavior results stay unknown when no observations or behavior models are supplied.
- Add the text report on stdout. It lists findings, scopes, owners, and a summary. Exit code 0 means validation completed without error findings. Exit code 1 means an input, parse, assessment, required attachment, or output step failed.
- Add the `source` and `architecture` profiles. The profiles change finding severity only.
- Add the examples `examples/minimal.ad.hcl`, `examples/architecture.ad.hcl`, and `examples/project/model.ad.project.hcl`.
- Pin the core language schema, diagnostic contract, and conformance cases to spec revision `01c50bf3d141624c8f541a4797f0224b7658d003` under `testdata/spec`.
- Add the Makefile verification targets, the CI workflows, and the GoReleaser release configuration.

### Security

- Update the development, CI, and release toolchain to Go 1.26.11 to fix GO-2026-6859.
