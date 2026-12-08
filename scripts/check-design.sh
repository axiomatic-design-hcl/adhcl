#!/usr/bin/env sh

set -eu

usage() {
  printf 'usage: %s [--bin PATH] [--baseline-dir DIR | --baseline-ref REF | --no-baseline] [DESIGN_DIR]\n' "$0" >&2
}

bin="bin/adhcl"
design_dir="design"
baseline_mode="auto"
baseline_dir=""
baseline_ref=""
positionals=0

while [ "$#" -gt 0 ]; do
  case "$1" in
    --bin)
      [ "$#" -ge 2 ] || { usage; exit 2; }
      bin=$2
      shift 2
      ;;
    --bin=*)
      bin=${1#--bin=}
      shift
      ;;
    --baseline-dir)
      [ "$#" -ge 2 ] || { usage; exit 2; }
      baseline_mode="dir"
      baseline_dir=$2
      baseline_ref=""
      shift 2
      ;;
    --baseline-dir=*)
      baseline_mode="dir"
      baseline_dir=${1#--baseline-dir=}
      baseline_ref=""
      shift
      ;;
    --baseline-ref)
      [ "$#" -ge 2 ] || { usage; exit 2; }
      baseline_mode="ref"
      baseline_ref=$2
      baseline_dir=""
      shift 2
      ;;
    --baseline-ref=*)
      baseline_mode="ref"
      baseline_ref=${1#--baseline-ref=}
      baseline_dir=""
      shift
      ;;
    --no-baseline)
      baseline_mode="none"
      baseline_dir=""
      baseline_ref=""
      shift
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    --)
      shift
      break
      ;;
    -*)
      printf 'unknown option: %s\n' "$1" >&2
      usage
      exit 2
      ;;
    *)
      positionals=$((positionals + 1))
      if [ "$positionals" -gt 1 ]; then
        usage
        exit 2
      fi
      design_dir=$1
      shift
      ;;
  esac
done

if [ "$#" -gt 0 ]; then
  if [ "$#" -gt 1 ] || [ "$positionals" -ge 1 ]; then
    usage
    exit 2
  fi
  design_dir=$1
fi

if [ ! -x "$bin" ]; then
  printf 'adhcl binary is missing or not executable: %s\n' "$bin" >&2
  exit 1
fi

if [ ! -e "$design_dir" ]; then
  printf 'design path does not exist: %s\n' "$design_dir" >&2
  exit 1
fi

temporary=$(mktemp -d)
trap 'rm -rf "$temporary"' EXIT

extract_scopes() {
  awk '
    /^Scopes$/ { in_scopes = 1; next }
    in_scopes && /^$/ { in_scopes = 0 }
    in_scopes && /^- Scope / {
      line = $0
      sub(/^- Scope /, "", line)
      sub(/\.$/, "", line)
      idx = index(line, ": ")
      if (idx > 0) {
        scope = substr(line, 1, idx - 1)
        cls = substr(line, idx + 2)
        print scope "\t" cls
      }
    }
  ' "$1"
}

current_report="$temporary/current.report"
if ! "$bin" validate "$design_dir" >"$current_report" 2>&1; then
  cat "$current_report" >&2
  printf 'design check failed: adhcl validate %s returned non-zero\n' "$design_dir" >&2
  exit 1
fi

current_scopes="$temporary/current.scopes"
extract_scopes "$current_report" >"$current_scopes"

if [ ! -s "$current_scopes" ]; then
  printf 'design check failed: no scopes found in validation report for %s\n' "$design_dir" >&2
  exit 1
fi

failed=0

while IFS="$(printf '\t')" read -r scope cls; do
  case "$cls" in
    uncoupled|decoupled)
      ;;
    *)
      printf 'design violation: scope %s is %s (must be uncoupled or decoupled)\n' "$scope" "$cls" >&2
      failed=1
      ;;
  esac
done <"$current_scopes"

rel_design=""
if [ "$baseline_mode" = "auto" ] || [ "$baseline_mode" = "ref" ]; then
  case "$design_dir" in
    /*)
      rel_design=""
      ;;
    *)
      if git rev-parse --is-inside-work-tree >/dev/null 2>&1; then
        prefix=$(git rev-parse --show-prefix 2>/dev/null || true)
        rel_design="${prefix}${design_dir}"
        rel_design=${rel_design#./}
        rel_design=${rel_design%/}
      fi
      ;;
  esac
fi

baseline_refs=""
if [ "$baseline_mode" = "ref" ]; then
  baseline_refs="$baseline_ref"
elif [ "$baseline_mode" = "auto" ] && [ -n "$rel_design" ]; then
  head_sha=$(git rev-parse HEAD 2>/dev/null || true)
  if [ -n "$head_sha" ] && git cat-file -e "HEAD:$rel_design" 2>/dev/null && [ -n "$(git status --porcelain -- "$design_dir" 2>/dev/null || true)" ]; then
    baseline_refs="HEAD"
  fi
  for candidate_ref in origin/main main; do
    if git rev-parse --verify --quiet "$candidate_ref" >/dev/null 2>&1; then
      merge_base=$(git merge-base HEAD "$candidate_ref" 2>/dev/null || true)
      if [ -n "$merge_base" ] && [ "$merge_base" != "$head_sha" ] && git cat-file -e "$merge_base:$rel_design" 2>/dev/null; then
        if [ -n "$baseline_refs" ]; then
          baseline_refs="$baseline_refs $merge_base"
        else
          baseline_refs="$merge_base"
        fi
        break
      fi
    fi
  done
fi

check_baseline_dir() {
  b_dir=$1
  b_label=$2
  b_strict=$3
  baseline_report="$temporary/baseline.report"
  if ! "$bin" validate "$b_dir" >"$baseline_report" 2>&1; then
    if [ "$b_strict" = "1" ]; then
      cat "$baseline_report" >&2
      printf 'design check failed: baseline %s failed validation\n' "$b_label" >&2
      exit 1
    fi
    printf 'warning: skipping uncoupled-regression check because baseline (%s) failed validation\n' "$b_label" >&2
    return 0
  fi
  baseline_scopes="$temporary/baseline.scopes"
  extract_scopes "$baseline_report" >"$baseline_scopes"
  while IFS="$(printf '\t')" read -r base_scope base_cls; do
    if [ "$base_cls" != "uncoupled" ]; then
      continue
    fi
    cur_cls=$(awk -F '\t' -v target="$base_scope" '$1 == target { print $2; exit }' "$current_scopes")
    if [ -n "$cur_cls" ] && [ "$cur_cls" != "uncoupled" ]; then
      printf 'design regression: scope %s was uncoupled in baseline (%s) and is now %s\n' "$base_scope" "$b_label" "$cur_cls" >&2
      failed=1
    fi
  done <"$baseline_scopes"
}

if [ -n "$baseline_dir" ]; then
  check_baseline_dir "$baseline_dir" "$baseline_dir" 1
fi

if [ -n "$baseline_refs" ]; then
  if [ -z "$rel_design" ]; then
    printf 'design check failed: --baseline-ref requires a repository-relative design path\n' >&2
    exit 1
  fi
  ref_idx=0
  for ref in $baseline_refs; do
    ref_idx=$((ref_idx + 1))
    if ! git cat-file -e "$ref:$rel_design" 2>/dev/null; then
      printf 'design check failed: baseline ref %s does not contain %s\n' "$ref" "$rel_design" >&2
      exit 1
    fi
    baseline_root="$temporary/baseline-$ref_idx"
    mkdir -p "$baseline_root"
    git archive "$ref" "$rel_design" | tar -xf - -C "$baseline_root"
    strict=0
    if [ "$baseline_mode" = "ref" ]; then
      strict=1
    fi
    check_baseline_dir "$baseline_root/$rel_design" "$ref" "$strict"
  done
fi

if [ "$failed" -ne 0 ]; then
  exit 1
fi
