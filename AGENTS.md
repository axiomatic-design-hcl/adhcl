# Agent and Contributor Guidelines

This repository maintains its own Axiomatic Design specification under `design/` (`design/*.ad.hcl`). Every change to `adhcl` follows a strict design-first workflow enforced by the tool itself.

## 1. Design-first rule (mandatory)

Any functional, behavioral, CLI, schema, assessment, diagram, or architectural change **must** follow this sequence:

1. **Design the change with Axiomatic Design first.**
   When available, use the `axiomatic-software-design` skill for design decisions (formulating or revising needs, FRs, DPs, zigzagging decomposition, Independence Axiom analysis across sibling and cross-branch matrices, candidate comparison under the Information Axiom, and module/junction contracts).
2. **Update the `.ad.hcl` specification in `design/` before writing code.**
   When available, use the `adhcl` skill to author and update `design/*.ad.hcl` under the `requirements_hcl/core/1` schema (needs, FRs, criteria, DPs, PVs, influences, modules, scenarios, and `expect` assertions) before writing or editing Go code or tests.
3. **Verify that the design upholds before implementing.**
   Run:
   ```sh
   make check-design
   ```
   Do **not** write implementation code if the design check fails. If a proposed change introduces coupling, leaves a scope unresolved, or regresses an uncoupled scope, rework the design in `design/` (change the DP mechanism, separate independent controls, clarify state ownership, or revisit parent decomposition) until the design upholds.
4. **Implement only after the design upholds.**
   Once `make check-design` passes for the updated specification, implement the change so that code, modules, tests, and `design/` match.

Changes that do not alter behavior, interfaces, requirements, controls, influences, or module boundaries (for example, typo fixes or pure documentation edits) do not need new model elements, but must still keep `make check-design` passing.

## 2. Independence invariants

Every design revision under `design/` must satisfy all of the following rules:

- **Zero validation errors:** `adhcl validate design` must complete with exit code `0` and no error findings (valid syntax, schema, typed references, hierarchy, unique pairings, no conflicting influences, and passing `expect` assertions).
- **At least decoupled everywhere:** Every scope reported by `adhcl validate design` — every sibling scope **and** the derived `master` scope — must classify as `uncoupled` or `decoupled`. `coupled` and `unresolved` scopes are forbidden.
- **Keep uncoupled scopes uncoupled:** If a scope is classified as `uncoupled` (for example `design.adhcl`, `dp.se_diagram_builders`, or any newly introduced uncoupled scope), it **must remain `uncoupled`**. Never degrade an `uncoupled` scope to `decoupled`, `coupled`, or `unresolved`, and never weaken its `expect` block.
- **Assert scope expectations:** Add an `expect` block for every new sibling scope (`classification = "uncoupled"` or `classification = "decoupled"` with a valid `order`), so regressions fail `adhcl validate design` directly.

## 3. Axiomatic Design & `.ad.hcl` authoring discipline

Follow the `axiomatic-software-design` and `adhcl` method contracts when updating `design/`:

- **Zigzag honestly:** Derive child FRs from a parent DP (`parent = dp.<parent>`), never from a parent FR. Do not disguise preferred technology as an FR or move difficult FRs into `constraint` to make a matrix look diagonal.
- **Keep matrices truthful:** Model `A_ij` as the causal influence of changing `dp` on `fr` under stated conditions, not as a call graph, module dependency list, or runtime sequence. Put cross-branch influences with their nearest common parent; local diagonal matrices do not establish whole-system independence.
- **No gaming the gate:** Never invent `effect = "none"` justifications (`because`), omit real material cross-influences, drop requirements or duplicate controls to force a square matrix, or delete/weaken `expect` blocks to silence `make check-design`. Remember that `controls` does not substitute for a diagonal `influence`, and a wrapper interface or renamed module does not by itself remove a causal influence.
- **Keep unknowns and limits explicit:** Passing `make check-design` checks structural validity and classification under the modeled influences; do not claim that a passing design check proves reviewed support, empirical probability bounds, or implemented software.

## 4. Implementation rules

Once the `.ad.hcl` specification upholds:

- **Test first:** Write a behavior test with separate `// Given`, `// When`, and `// Then` comments before writing production code, and confirm it fails for the expected reason first. Add or update tests for every logic change, including relevant failure cases. See [CONTRIBUTING.md](CONTRIBUTING.md).
- **Respect the language pin:** The language rules live in the pinned snapshot under `testdata/spec` (see [docs/conformance/pin.md](docs/conformance/pin.md)). Do not modify `testdata/spec` to fit a local change; make language changes in the sibling `spec` repository and update the pin.
- **Keep spec and code in sync:** Update module mappings, PVs, and scenarios in `design/` if implementation reveals a real causal effect or boundary adjustment, and re-run `make check-design` whenever `design/` changes.
- **Changelog:** Add a line to [CHANGELOG.md](CHANGELOG.md) for each user-visible change.

## 5. Verification gates

Run these targets from the repository root:

- `make check-design` — builds `bin/adhcl`, validates `design/`, verifies every scope (including `master`) is `uncoupled` or `decoupled`, and verifies no previously `uncoupled` scope regressed.
- `make check-design-test` — runs the self-tests for `scripts/check-design.sh`.
- `make verify` — runs the complete verification suite (formatting, `go mod tidy`, `go vet`, tests, race detector, `staticcheck`, `govulncheck`, `check-design`, `check-design-test`, example validation, diagram parity check, and release checks).

Check discipline:

- Run `make verify` before each commit, before finishing work, and before opening a pull request.
- Do not commit with failing checks, and do not disable checks or weaken test or `expect` assertions.
- If no tests cover a change, state that gap explicitly and run the available static, design, and build checks.

## 6. Branches, commits, and delivery

### Branches

- Start each work item on a new branch before changing files.
- Do not include unrelated changes or the work of another contributor.
- If a branch depends on another branch, state that dependency explicitly.

### Vertical slices

A vertical slice delivers one observable behavior through every layer it needs (`design/*.ad.hcl`, implementation, CLI/output, and tests).

- Plan the slices before implementing a large work item.
- Split work by behavior, not by technical layer.
- Keep each slice complete and usable; do not expose incomplete behavior.
- A preparatory commit (such as a design update or refactor) is allowed if it keeps `adhcl` working and all verification gates passing.

### Commits

- Each commit contains one self-contained change that is safe to merge and to revert on its own.
- Include the relevant `design/*.ad.hcl` updates (when applicable), implementation, affected callers, and related tests in the same commit.
- Include a real use of each new API; do not commit unused abstractions.
- Keep refactoring in separate commits from feature changes and bug fixes (small local cleanup is allowed).

### Size limit

- Keep each commit to at most 400 changed lines (added plus deleted lines, including tests, `design/*.ad.hcl`, configuration, and documentation).
- Generated files (such as `examples/architecture-diagram.html`), lockfiles (`go.sum`), and whole-file deletions do not count toward the limit; name them in the commit description.
- Prefer much smaller commits. Many files or a complex change can make a commit too large even under 400 lines.
- If a change exceeds the limit, redesign the split. Do not omit tests, compress code, or commit broken intermediate states.

### Descriptions

- State what changes, why it changes, and which checks ran with their results.
- State branch dependencies, compatibility or release impacts, and rollback risks when applicable.
