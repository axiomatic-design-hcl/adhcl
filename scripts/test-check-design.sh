#!/usr/bin/env sh

set -eu

script_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
checker="$script_dir/check-design.sh"
bin_arg=${1:-"$script_dir/../bin/adhcl"}
bin_dir=$(CDPATH= cd -- "$(dirname -- "$bin_arg")" && pwd)
bin="$bin_dir/$(basename -- "$bin_arg")"

if [ ! -x "$bin" ]; then
  printf 'adhcl binary is missing or not executable: %s\n' "$bin" >&2
  exit 1
fi

temporary=$(mktemp -d)
trap 'rm -rf "$temporary"' EXIT

write_base_model() {
  target=$1
  cat <<'EOF' >"$target"
design "sample" {
  boundary = "Minimal sample model for design gate verification."
}

need "sample_need" {
  statement = "Deliver two sample outcomes."
}

fr "first" {
  need      = [need.sample_need]
  statement = "Deliver the first outcome."
  criterion "first_done" {
    statement = "The first outcome completes accurately."
  }
}

fr "second" {
  need      = [need.sample_need]
  statement = "Deliver the second outcome."
  criterion "second_done" {
    statement = "The second outcome completes accurately."
  }
}

dp "first_ctrl" {
  controls       = [fr.first]
  responsibility = "Control the first outcome."
  decision       = "selected"
}

dp "second_ctrl" {
  controls       = [fr.second]
  responsibility = "Control the second outcome."
  decision       = "selected"
}

influence {
  from             = [dp.first_ctrl]
  to               = fr.first
  effect           = "material"
  mechanism        = "First control determines the first outcome."
  mechanism_source = "source"
}

influence {
  from             = [dp.second_ctrl]
  to               = fr.second
  effect           = "material"
  mechanism        = "Second control determines the second outcome."
  mechanism_source = "source"
}
EOF
}

uncoupled_model="$temporary/uncoupled.ad.hcl"
write_base_model "$uncoupled_model"
cat <<'EOF' >>"$uncoupled_model"

influence {
  from    = [dp.first_ctrl]
  to      = fr.second
  effect  = "none"
  because = "First control does not affect the second outcome."
}

influence {
  from    = [dp.second_ctrl]
  to      = fr.first
  effect  = "none"
  because = "Second control does not affect the first outcome."
}
EOF

decoupled_model="$temporary/decoupled.ad.hcl"
write_base_model "$decoupled_model"
cat <<'EOF' >>"$decoupled_model"

influence {
  from             = [dp.first_ctrl]
  to               = fr.second
  effect           = "material"
  mechanism        = "First control sets the upstream contract consumed by the second outcome."
  mechanism_source = "source"
}

influence {
  from    = [dp.second_ctrl]
  to      = fr.first
  effect  = "none"
  because = "Second control does not affect the first outcome."
}
EOF

coupled_model="$temporary/coupled.ad.hcl"
write_base_model "$coupled_model"
cat <<'EOF' >>"$coupled_model"

influence {
  from             = [dp.first_ctrl]
  to               = fr.second
  effect           = "material"
  mechanism        = "First control affects the second outcome."
  mechanism_source = "source"
}

influence {
  from             = [dp.second_ctrl]
  to               = fr.first
  effect           = "material"
  mechanism        = "Second control affects the first outcome."
  mechanism_source = "source"
}
EOF

unresolved_model="$temporary/unresolved.ad.hcl"
write_base_model "$unresolved_model"
cat <<'EOF' >>"$unresolved_model"

influence {
  from   = [dp.first_ctrl]
  to     = fr.second
  effect = "unknown"
}

influence {
  from    = [dp.second_ctrl]
  to      = fr.first
  effect  = "none"
  because = "Second control does not affect the first outcome."
}
EOF

failed_expect_model="$temporary/failed_expect.ad.hcl"
cat "$decoupled_model" >"$failed_expect_model"
cat <<'EOF' >>"$failed_expect_model"

expect "must_be_uncoupled" {
  scope          = design.sample
  classification = "uncoupled"
}
EOF

assert_accepts() {
  desc=$1
  shift
  if ! output=$(sh "$checker" --bin "$bin" "$@" 2>&1); then
    printf 'expected acceptance: %s\n%s\n' "$desc" "$output" >&2
    exit 1
  fi
}

assert_rejects() {
  desc=$1
  shift
  if sh "$checker" --bin "$bin" "$@" >/dev/null 2>&1; then
    printf 'expected rejection: %s\n' "$desc" >&2
    exit 1
  fi
}

# Given/When/Then cases for independence and non-regression rules.
assert_accepts "uncoupled model" --no-baseline "$uncoupled_model"
assert_accepts "decoupled model" --no-baseline "$decoupled_model"
assert_rejects "coupled model without expect" --no-baseline "$coupled_model"
assert_rejects "unresolved model" --no-baseline "$unresolved_model"
assert_rejects "failed expectation" --no-baseline "$failed_expect_model"
assert_accepts "uncoupled stays uncoupled" --baseline-dir "$uncoupled_model" "$uncoupled_model"
assert_accepts "decoupled improves to uncoupled" --baseline-dir "$decoupled_model" "$uncoupled_model"
assert_rejects "uncoupled regresses to decoupled" --baseline-dir "$uncoupled_model" "$decoupled_model"
assert_rejects "uncoupled regresses to coupled" --baseline-dir "$uncoupled_model" "$coupled_model"

# Git baseline auto-detection: uncommitted regression of an uncoupled scope must fail.
repo="$temporary/repo"
git init --initial-branch main "$repo" >/dev/null
git -C "$repo" config user.email design-test@example.invalid
git -C "$repo" config user.name "Design Test"
mkdir -p "$repo/design"
cp "$uncoupled_model" "$repo/design/design.ad.hcl"
git -C "$repo" add design/design.ad.hcl
git -C "$repo" commit -m "Add uncoupled design" >/dev/null

if ! (cd "$repo" && sh "$checker" --bin "$bin" design) >/dev/null 2>&1; then
  printf 'expected clean uncoupled git repo to pass\n' >&2
  exit 1
fi

cp "$decoupled_model" "$repo/design/design.ad.hcl"
if (cd "$repo" && sh "$checker" --bin "$bin" design) >/dev/null 2>&1; then
  printf 'expected uncommitted uncoupled->decoupled regression to fail\n' >&2
  exit 1
fi

# Committed regression on a feature branch must also fail against main.
git -C "$repo" checkout -b regress >/dev/null 2>&1
git -C "$repo" add design/design.ad.hcl
git -C "$repo" commit -m "Regress uncoupled scope to decoupled" >/dev/null
if (cd "$repo" && sh "$checker" --bin "$bin" design) >/dev/null 2>&1; then
  printf 'expected committed uncoupled->decoupled regression on feature branch to fail\n' >&2
  exit 1
fi

# Dirty edit after a committed regression on a feature branch must still fail against main.
printf '\n# unrelated comment\n' >>"$repo/design/design.ad.hcl"
if (cd "$repo" && sh "$checker" --bin "$bin" design) >/dev/null 2>&1; then
  printf 'expected dirty feature branch with earlier uncoupled->decoupled regression to fail\n' >&2
  exit 1
fi
