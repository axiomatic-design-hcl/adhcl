#!/usr/bin/env sh

set -eu

script_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
preparer="$script_dir/prepare-release.sh"
temporary=$(mktemp -d)
trap 'rm -rf "$temporary"' EXIT

changelog_with_unreleased='# Changelog

Intro text.

## Unreleased

### Added

- A new feature.

## v0.2.1

### Changed

- An older change.
'

# new_repo creates a repository with one commit, the tags v0.1.0 and v0.2.1, and the given changelog.
new_repo() {
  repo="$temporary/$1"
  git init --initial-branch main "$repo" >/dev/null
  git -C "$repo" config user.email release-test@example.invalid
  git -C "$repo" config user.name "Release Test"
  printf '%s' "$2" >"$repo/CHANGELOG.md"
  git -C "$repo" add CHANGELOG.md
  git -C "$repo" commit -m "Initial changelog" >/dev/null
  git -C "$repo" tag -a v0.1.0 -m "Release v0.1.0"
  git -C "$repo" tag -a v0.2.1 -m "Release v0.2.1"
  printf '%s\n' "$repo"
}

# assert_rejects runs the preparer in a fresh repository and requires a failure that leaves the changelog unchanged.
assert_rejects() {
  name=$1 version=$2 changelog=$3
  repo=$(new_repo "$name" "$changelog")
  if (cd "$repo" && sh "$preparer" "$version") >/dev/null 2>&1; then
    printf '%s: expected version %s to be rejected\n' "$name" "$version" >&2
    exit 1
  fi
  if [ "$(cat "$repo/CHANGELOG.md")" != "$(printf '%s' "$changelog")" ]; then
    printf '%s: a rejected preparation changed CHANGELOG.md\n' "$name" >&2
    exit 1
  fi
}

# Given an unreleased section and a newer stable version
repo=$(new_repo accepted "$changelog_with_unreleased")
chmod 640 "$repo/CHANGELOG.md"

# When the release is prepared
(cd "$repo" && sh "$preparer" v0.3.0) >/dev/null

# Then the unreleased section carries the version, and nothing else changes
expected=$(printf '%s' "$changelog_with_unreleased" | sed 's/^## Unreleased$/## v0.3.0/')
if [ "$(cat "$repo/CHANGELOG.md")" != "$expected" ]; then
  printf 'accepted: CHANGELOG.md is not the expected release changelog:\n' >&2
  cat "$repo/CHANGELOG.md" >&2
  exit 1
fi
if [ "$(stat -c '%a' "$repo/CHANGELOG.md" 2>/dev/null || stat -f '%Lp' "$repo/CHANGELOG.md")" != 640 ]; then
  printf 'accepted: the preparation changed the mode of CHANGELOG.md\n' >&2
  exit 1
fi

assert_rejects missing-version "" "$changelog_with_unreleased"
assert_rejects prerelease v0.3.0-rc.1 "$changelog_with_unreleased"
assert_rejects no-prefix 0.3.0 "$changelog_with_unreleased"
assert_rejects existing-tag v0.2.1 "$changelog_with_unreleased"
assert_rejects older-than-latest v0.2.0 "$changelog_with_unreleased"
assert_rejects no-unreleased v0.3.0 '# Changelog

## v0.2.1

- An older change.
'
assert_rejects empty-unreleased v0.3.0 '# Changelog

## Unreleased

### Added

## v0.2.1

- An older change.
'
assert_rejects heading-exists v0.3.0 '# Changelog

## Unreleased

- A change.

## v0.3.0

- A change of a release that has no tag yet.
'
