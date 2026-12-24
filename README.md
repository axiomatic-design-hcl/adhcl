# adhcl

adhcl validates authored design files written in the `.ad.hcl` language. It reads the input, checks it against the pinned language rules, runs the core assessment, and prints a text report or generates an HTML diagram.

Use adhcl to check that a design file parses, resolves, and passes the core assessment under a chosen profile.

## Requirements

Build adhcl with Go 1.26 or later. Use Go 1.26.9 or later to include fixes for the `html/template` vulnerabilities GO-2026-6599 and GO-2026-6600. The `go.mod` file names `go1.26.11` as the toolchain. CI tests with Go 1.26.x and 1.27.x.

## Install

Install the latest release with Go:

```sh
go install github.com/axiomatic-design-hcl/adhcl/cmd/adhcl@latest
```

Go installs `adhcl` in `GOBIN`, or in `GOPATH/bin` if `GOBIN` is not set. Add that directory to your `PATH` to run `adhcl` from your terminal.

## Build

Run `make build` from the repository root. The command writes the binary to `bin/adhcl`.

```sh
make build
```

Run `make help` to list every Makefile target.

## Commands

```sh
adhcl version
adhcl validate [--profile source|architecture] [--candidate REF] [--context REF] [--] PATH
adhcl diagram [--profile source|architecture] [--candidate REF] [--context REF] [-o FILE|--output FILE] [--] PATH
adhcl --help
adhcl -h
```

`adhcl version` prints the tool version. A release build prints the version that the linker injects. For example, a build with `-ldflags '-X main.buildVersion=v0.1.0'` prints `adhcl v0.1.0`. Without an injected version, `adhcl` prints the module version that Go records in the binary: `go install github.com/axiomatic-design-hcl/adhcl/cmd/adhcl@v0.3.0` prints `adhcl v0.3.0`, and `go build` in a Git checkout prints the version that Go derives from the tag and commit, such as `adhcl v0.3.0+dirty`. A build without version information, such as `make build`, which uses `-buildvcs=false`, prints `adhcl dev`.

`adhcl validate` checks one input path and writes a report to stdout.

`adhcl diagram` uses the same assessment and produces one self-contained HTML page. It writes to stdout by default. Use `-o FILE`, `--output FILE`, or `--output=FILE` to replace a file instead. The output directory must already exist. The command preserves the permissions of an existing file. A new file has permissions `0644`. A blocked assessment writes its report to stderr and leaves an existing output file unchanged.

The page is an interactive workbench. It needs JavaScript. Without JavaScript, the page shows only a notice that says so. The page makes no network request, and all of its styles, scripts, and data are inline. The guide has links to further reading. They open a website only when you select them.

The page has four sections. Press `1` to `4` to open them in this order:

1. **Overview** says what the system is for, how it answers each need, and where the design stands.
2. **Product** is for people who decide what to build: Need map, What each need gets, and Decisions.
3. **Engineering** is for people who build it: Build order, Modules, Requirement to code, What if, Scenarios, Requirement diagram, and Measures.
4. **Axiomatic Design** is for people who know the method: Zigzag, Needs to FRs, FRs to DPs, DPs to PVs, Junctions, Premises, and Findings.

The page leaves out a tab when the design has no records for it.

Six of the tabs are systems engineering diagrams: Zigzag (functional decomposition), Requirement diagram, Measures, Junctions, Modules (module structure), and Requirement to code (traceability matrix). Open **About this diagram** to read what each one shows, how to read it, and who uses it. You can pan and zoom Requirement diagram, Measures, and Junctions. The page is not a SysML model file.

Select anything on the page to read its reasons in the panel beside it. Select a matrix cell to read why a design parameter affects a requirement, or why it does not. For an influence between two parts of the same level, **Try without this influence** shows the class that the level would have. What if lists the outcomes, needs, and scenarios that a change reaches.

Press `Ctrl+K` (`⌘K` on macOS) or `/` to search records, and press `?` to open the guide, which explains the method with examples from your design. The address of the page names the tab, the selection, and the context, so you can share a link to what you see. The Back button of the browser returns to it.

Use the **Spec** button to read the `.ad.hcl` files beside the page. The lines of your selection are highlighted, and you can select a name in the text to follow it. The panel shows the text that `adhcl` read and assessed, so it stays correct when you move or share the page. Press `Esc` to close the files, and again to clear the selection.

The page has a light and a dark color theme. It opens in the theme that you chose last, or else in the color scheme of your system. Use the **Dark** button to switch. The browser keeps your choice for later pages. The PNG export uses the active theme, and printing always uses the light theme.

The page embeds one assessed snapshot for the unconditional design and one for each declared `context`. When a design declares contexts, use the list at the top of the page to change the snapshot. A scenario that applies in one context counts as a check in that context only, and the page names the other contexts that have more checks. `--context REF` selects the snapshot that is active when the page opens. Without `--context`, the page opens on the unconditional snapshot, as `validate` does. The page shows a context that fails assessment as unavailable. If the context that you select with `--context` fails assessment, the command reports it as a blocked assessment.

The page has these exports:

- Assessed JSON, the full page data with every snapshot, at the end of Overview.
- The traceability matrix as CSV, on Requirement to code.
- The visible drawing as PNG, on Requirement diagram, Measures, and Junctions.

To print the page, use your browser's print command. The page has a print stylesheet.

These diagrams and views from earlier releases are gone:

- The nine reader tabs (start, business, product, architecture, engineering, trace and impact, risks and evidence, systems engineering, and guide) and the SVG trace map. The four sections replace them.
- Domain Board and Requirements Tree. Zigzag, Needs to FRs, FRs to DPs, and DPs to PVs replace them.
- The domain mapping matrix is now DPs to PVs. The trade study table is now in Decisions. The change propagation matrix is now What if.
- The design structure matrix, the multi-domain matrix, the verification cross-reference matrix, the allocation matrix, and the module dependency N² chart have no replacement.

Use these options with `validate` and `diagram`:

- `--profile source|architecture` selects the profile. The default is `source`. See [Profiles](#profiles).
- `--candidate REF` selects a candidate. The reference must match `decision.NAME.candidate.NAME`.
- `--context REF` selects a context. The reference must match `context.NAME`.
- `--` ends option parsing. Use it when the path starts with `-`.

Follow these rules for options:

- Put options before the path.
- Give exactly one path.
- Write a value as `--flag value` or `--flag=value`.
- A value cannot start with `-`.
- Repeating an option is an error.

Use `adhcl validate --help`, `adhcl diagram --help`, or `adhcl version --help` to print help for one command. Give the help option as the only argument.

## Examples

Run these commands from the repository root:

```sh
adhcl validate examples/minimal.ad.hcl
adhcl validate --profile architecture examples/architecture.ad.hcl
adhcl validate examples/project/model.ad.project.hcl
```

See [examples/README.md](examples/README.md) for what each example shows.

## Input

The input path selects the design files:

- A `.ad.hcl` file selects that one file.
- A directory selects its immediate `*.ad.hcl` files. adhcl sorts the files by name and merges them. adhcl does not read subdirectories. A directory with no `*.ad.hcl` core files fails.
- A `.ad.project.hcl` manifest selects only the core and attachment files that it lists.

A file or directory input does not load attachments. Only a manifest loads attachments. Attachment files use the `.ad.ext.hcl` suffix.

adhcl resolves symbolic links before it checks file identity and location. It rejects these inputs:

- absolute paths in a manifest
- paths that escape the manifest directory
- two entries that name the same physical file
- listed files that do not exist
- files with the wrong suffix
- directories in a file list

## Profiles

The profile sets the severity of some findings. It does not change the claim that validation makes.

- `source` is the default profile. Under this profile, these codes are warnings: `incomplete_criterion`, `incomplete_module_contract`, `missing_leaf_scenario`, `incomplete_feedback_contract`, `unresolved_refinement`, `unresolved_applicability`, `unresolved_influence`, and `shared_resource_review_gap`.
- `architecture` makes the same codes errors.

Both profiles keep `support_gap`, `unresolved_feasibility`, `incomparable_evidence`, and `unavailable_external_input` as warnings.

## Owners

Owners check attachments. adhcl has three built-in owners. The manifest declares each owner in an `extension` block, and the extension label selects the built-in owner. Each attachment names its owner with an `extension.LABEL` reference.

| Owner | Role | Subject | Required fields |
| --- | --- | --- | --- |
| `terraform_binding` | binding | `pv` | `address` and `observation_source`, both non-blank strings |
| `event_model_link` | behavior link | `module` | `model`, `revision`, `target_kind` set to `slice`, and `target_label` |
| `html_view` | view | `design` | `layout` set to `requirements_first` or `matrices_first`, and `show_source_locations` set to `true` |

The binding and behavior results stay unknown. adhcl does not receive observations or behavior models. Each attachment for these owners reports the outcome `unknown` with a stated cause and gets an `unavailable_external_input` warning.

A valid `html_view` attachment reports `valid`. The `diagram` command does not apply the attachment's layout. The page has one fixed set of views.

## Output

The report goes to stdout. It has these sections, in this order:

1. A header with the report title, input, tool version, contract, profile, candidate, context, and workload.
2. Findings, each with its severity, code, location, and message.
3. Scopes, with the classification, pairing, order, and any cycles for each sibling set.
4. Owners, with the status and the outcome of each attachment.
5. A summary with the error count, the warning count, the stage statuses, and the unresolved causes.

The report closes by stating that exit code 0 means validation completed under the profile, not that the design is independent or implemented.

Usage errors and delivery failures go to stderr. A delivery failure looks like this: `adhcl: cannot deliver ...`.

## Exit codes

| Code | Meaning |
| --- | --- |
| 0 | Validation completed without error findings. |
| 1 | An input, parse, assessment, required attachment, or output step failed. |
| 2 | The command line is invalid. |

For `diagram`, exit code 0 means the page was delivered, even when it contains error findings. Exit code 1 means the core assessment was blocked or page delivery failed. Use `validate` as the CI gate.

A zero exit code does not prove that the design is independent, implemented, or supported by observations.

## Language and conformance

The language rules come from revision `01c50bf3d141624c8f541a4797f0224b7658d003` of the sibling `spec` repository. The copied snapshot lives under `testdata/spec`, and that snapshot is the contract for this tool. See [docs/conformance/pin.md](docs/conformance/pin.md) for the pin details.

The diagnostic codes and their default severities come from `testdata/spec/docs/diagnostics.md`.

## Method

adhcl follows the design method in [docs/axiomatic-design.md](docs/axiomatic-design.md). That document describes the command contract and the attachment contract. The repository maintains its own `.ad.hcl` specification under `design/`.

## Design-first changes

Any change to adhcl must go through the repository's `.ad.hcl` specification under `design/` before implementation:

1. Update `design/*.ad.hcl` first to model the change (requirements, design parameters, influences, modules, scenarios, and `expect` blocks).
2. Run `make check-design` to verify that the updated design upholds:
   - `adhcl validate design` completes with zero errors.
   - Every scope (each sibling scope and `master`) is at least `decoupled` (`uncoupled` or `decoupled`, never `coupled` or `unresolved`).
   - Any scope that is already `uncoupled` stays `uncoupled` (no regression to `decoupled` or worse).
3. Implement the change in Go only after the design upholds. If the design check fails, rework the design in `design/` first.

See [AGENTS.md](AGENTS.md) and [CONTRIBUTING.md](CONTRIBUTING.md) for the complete contributor and agent rules.

## Release

Release builds and archives come from CI with GoReleaser. You do not build release archives locally. See `.github/workflows/release.yml` and [CONTRIBUTING.md](CONTRIBUTING.md) for the release gates.

Release notes are in [CHANGELOG.md](CHANGELOG.md).
