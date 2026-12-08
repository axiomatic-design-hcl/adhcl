#!/usr/bin/env sh
# Prepare the repository for a release: check the version, then give the unreleased changelog
# section the version heading. Run it from the repository root. It changes no other file and
# creates no commit or tag.

set -eu

script_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
version=${1:-}
changelog=CHANGELOG.md

fail() {
  printf 'prepare-release: %s\n' "$1" >&2
  exit 1
}

[ -n "$version" ] || fail 'give the version, for example: make prepare-release version=v1.2.3'
sh "$script_dir/require-stable-tag.sh" "$version" || exit 1
[ -f "$changelog" ] || fail "$changelog is missing; run from the repository root"

# The version must be new and later than every stable tag that this clone knows.
if git rev-parse --quiet --verify "refs/tags/$version" >/dev/null; then
  fail "tag $version already exists"
fi
latest=$(git tag --list 'v*' | grep -E '^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$' |
  sed 's/^v//' | sort -t. -k1,1n -k2,2n -k3,3n | tail -n 1 || true)
if [ -n "$latest" ]; then
  highest=$(printf '%s\n%s\n' "$latest" "${version#v}" | sort -t. -k1,1n -k2,2n -k3,3n | tail -n 1)
  [ "$highest" = "${version#v}" ] || fail "$version is not later than the latest tag v$latest"
fi

# The changelog must have one unreleased section with at least one entry, and no section for the version yet.
if grep -qxF "## $version" "$changelog"; then
  fail "$changelog already has a section for $version"
fi
[ "$(grep -cx '## Unreleased' "$changelog" || true)" = 1 ] || fail "$changelog needs exactly one '## Unreleased' section"
entries=$(awk '$0 == "## Unreleased" { inside = 1; next } inside && /^## / { exit } inside && /^- / { n++ } END { print n + 0 }' "$changelog")
[ "$entries" -gt 0 ] || fail "the '## Unreleased' section of $changelog has no entries"

# Rewrite in place, so that the file keeps its mode.
updated=$(mktemp)
trap 'rm -f "$updated"' EXIT
awk -v heading="## $version" '$0 == "## Unreleased" { print heading; next } { print }' "$changelog" >"$updated"
cat "$updated" >"$changelog"

printf 'Prepared %s: %s lists the unreleased changes under "## %s".\n' "$version" "$changelog" "$version"
printf 'Next steps:\n'
printf '  git diff %s\n' "$changelog"
printf '  make verify\n'
printf '  git commit -m "chore: prepare release %s" %s\n' "$version" "$changelog"
printf '  git tag -a %s -m "Release %s"\n' "$version" "$version"
printf '  git push origin HEAD %s\n' "$version"
