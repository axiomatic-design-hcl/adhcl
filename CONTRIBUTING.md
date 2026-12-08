# Contributing

This guide covers local setup, the checks that CI runs, and the release path for adhcl.

## Requirements

Install Go 1.26 or later. CI runs the verification suite on Go `1.26.x` and `1.27.x`.

Run `make help` to list the Makefile targets.

## Local checks

Run `make verify` before you open a pull request. It runs these targets in this order:

1. `fmt-check` fails if tracked Go files are not gofmt-formatted.
2. `tidy-check` fails if `go.mod` or `go.sum` need tidying.
3. `vet` runs `go vet`.
4. `test` runs unit and fixture tests.
5. `test-race` runs tests with the race detector.
6. `staticcheck` runs Staticcheck at a pinned version.
7. `vulncheck` runs the Go vulnerability checker at a pinned version.
8. `check-design` validates `design/`, requires every scope (including `master`) to be `uncoupled` or `decoupled`, and rejects regressions of any previously `uncoupled` scope.
9. `check-design-test` tests the design independence gate script (`scripts/check-design.sh`).
10. `validate-examples` builds the binary, validates the examples, and generates their diagrams.
11. `diagram-example-check` compares the generated architecture diagram with the committed page.
12. `release-tag-check` tests the stable semantic-version tag validator.
13. `release-annotation-check` tests annotated-tag verification from a tagless checkout.
14. `release-version-check` builds with a linker-injected version and checks that `adhcl version` prints `adhcl v0.2.0`.
15. `release-prepare-check` tests the release preparation script (`scripts/prepare-release.sh`).

Run a single target when you change only part of the code. For example, run `make test` after a change to a single package.

## Other targets

- `make build` builds `bin/adhcl` from `./cmd/adhcl`.
- `make clean` removes the `bin` and `dist` directories.
- `make pre-commit-install` installs the repository pre-commit hook with `pre-commit install`.
- `make pre-commit-run` runs all pre-commit hooks with `pre-commit run --all-files`.

The pre-commit targets need the `pre-commit` tool on your path.

## Design first

Update the repository's `.ad.hcl` specification under `design/` before you implement any functional, CLI, or architectural change.

Run `make check-design` before writing production code and confirm that:

- `adhcl validate design` exits `0` with no errors.
- Every scope (every sibling scope and `master`) is at least `decoupled` (`uncoupled` or `decoupled`, never `coupled` or `unresolved`).
- Every scope that is already `uncoupled` remains `uncoupled`.

If the design does not uphold, rework it in `design/` before implementing. Do not falsify influences or weaken `expect` blocks to satisfy the gate. See [AGENTS.md](AGENTS.md) for the full design-first workflow.

## Test first

Write a behavior test before you write production code. Each test uses separate `// Given`, `// When`, and `// Then` comments that describe the setup, the action, and the expected result.

Run the test and confirm that it fails for the reason you expect before you write the fix.

## Language and conformance

The language rules come from the pinned spec snapshot under `testdata/spec`. See [docs/conformance/pin.md](docs/conformance/pin.md) for the pinned revision. Do not change the snapshot in this repository to fit a local change. Make language changes in the spec repository and update the pin.

## Changelog

Add a line to [CHANGELOG.md](CHANGELOG.md) for each user-visible change.

## Continuous integration

CI runs in `.github/workflows/ci.yml` on pull requests and on pushes to `main`.

- The `verify` job runs `make verify` on Go `1.26.x` and `1.27.x`. It sets `GOTOOLCHAIN` to `local`.
- The `build` job runs `go build ./cmd/adhcl` for these platforms on Go `1.26.11`: linux, darwin, and windows, each on amd64 and arm64.

## Releases

To prepare a release, run `make prepare-release version=vX.Y.Z` from the repository root. The command checks that the version is a stable semantic version, that no tag has that name, and that the version is later than the latest stable tag in your clone. Fetch the tags first with `git fetch --tags`. It then renames the `## Unreleased` section of `CHANGELOG.md` to `## vX.Y.Z`. The section must exist once and must have at least one entry. The release version reaches the binary through the tag, so no other file holds it. The command creates no commit and no tag, and it prints the next steps: review the change, run `make verify`, commit `CHANGELOG.md`, create the annotated tag, and push the branch and the tag.

The release workflow in `.github/workflows/release.yml` runs when a tag that matches `v*` is pushed. The workflow does these steps in order:

1. It checks that the tag is annotated with `scripts/require-annotated-tag.sh`.
2. It checks that the tag is a stable semantic version with `scripts/require-stable-tag.sh`.
3. It runs `make verify`.
4. It runs GoReleaser with `release --clean`.
5. It attests the archives in `dist` and `dist/checksums.txt`.

GoReleaser, configured in `.goreleaser.yaml`, builds linux, darwin, and windows for amd64 and arm64. It disables cgo. It injects the tag as `main.buildVersion`. It writes `tar.gz` archives, and `zip` archives for windows. Each archive includes `LICENSE` and `README.md`.

CI produces the release archives. Do not build release archives on your machine.
