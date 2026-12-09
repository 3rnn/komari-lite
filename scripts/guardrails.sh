#!/usr/bin/env bash
set -uo pipefail
cd "$(git rev-parse --show-toplevel)" || exit 2

baseline_file=scripts/guardrails.baseline
glass=backend/web/public/bundledThemes/Glass/dist

count() { wc -l | tr -d ' '; }

metric_go_comment_lines() {
  git grep -h -E '^[[:space:]]*//' -- '*.go' ':!*_test.go' \
    | grep -v -E '^[[:space:]]*//(go:|nolint| Code generated|[[:space:]]*\+build)' | count
}
metric_frontend_comment_lines() {
  git grep -h -E '^[[:space:]]*(//|/\*)' -- 'frontend/src/*.ts' 'frontend/src/*.tsx' 'frontend/script/*.mjs' | count
}
metric_frontend_timers() {
  git grep -h -E '(^|[^[:alnum:]_])(setTimeout|setInterval|requestAnimationFrame|requestIdleCallback)[[:space:]]*\(' \
    -- 'frontend/src' 'frontend/script/*.mjs' | count
}
metric_frontend_use_effect() {
  git grep -h -E '(^|[^[:alnum:]_])useEffect[[:space:]]*\(' -- 'frontend/src' | count
}
metric_check_suppressions() {
  git grep -h -E 'eslint-disable|//nolint|@ts-ignore|@ts-expect-error|t\.Skip\(' \
    -- '*.go' '*.ts' '*.tsx' '*.mjs' ':!backend/web/public' | count
}
metric_glass_stale_hashed_bundles() {
  local n
  n=$(git ls-files -- "$glass/glass-visual-*.css" "$glass/_next/static/chunks/3859ru-*.js" | count)
  echo $((n > 2 ? n - 2 : 0))
}
metric_large_source_files() {
  git ls-files -z -- '*.go' '*.ts' '*.tsx' '*.mjs' '*.py' '*.sh' \
      ':!*_test.go' ':!deploy/test_*' ':!frontend/tests' ':!backend/web/public' \
    | xargs -0 wc -l | awk '$2 != "total" && $1 > 800' | count
}
metric_markdown_files() { git ls-files -- '*.md' | count; }
metric_progress_logs() {
  git ls-files | grep -i -E '(^|/)(TASK_PROGRESS|PROGRESS|NOTES|TODO)\.md$' | count
}
metric_agents_md_lines() { wc -l < AGENTS.md | tr -d ' '; }
metric_tracked_archives() { git ls-files -- '*.zip' '*.tar.gz' '*.tgz' | count; }
metric_deploy_entrypoints() {
  git ls-files -- 'deploy/*.py' 'deploy/*.sh' 'update-komari.sh' ':!deploy/test_*' | count
}
metric_go_direct_deps() {
  cat backend/go.mod agent/go.mod | awk '
    /^require \(/ { r = 1; next }
    r && /^\)/ { r = 0 }
    r && !/indirect/ && NF { n++ }
    /^require [^(]/ && !/indirect/ { n++ }
    END { print n + 0 }'
}
metric_cjk_text_lines() {
  git grep -I -h -P '(*UTF)[\x{3000}-\x{303f}\x{3400}-\x{9fff}\x{ff00}-\x{ffef}]' \
    -- ':!*_test.go' ':!backend/web/public' ':!deploy/compat' | count
}
metric_npm_deps() {
  awk '
    /"(dependencies|devDependencies)"[[:space:]]*:/ { d = 1; next }
    d && /}/ { d = 0 }
    d && /"/ { n++ }
    END { print n + 0 }' frontend/package.json
}

metrics=(
  go_comment_lines
  frontend_comment_lines
  frontend_timers
  frontend_use_effect
  check_suppressions
  glass_stale_hashed_bundles
  large_source_files
  markdown_files
  progress_logs
  agents_md_lines
  tracked_archives
  deploy_entrypoints
  go_direct_deps
  npm_deps
  cjk_text_lines
)

hint() {
  case "$1" in
    go_comment_lines|frontend_comment_lines) echo "Delete the comment; make the code say it, or turn the rule into a check." ;;
    frontend_timers) echo "Fix the ordering problem at its source instead of deferring work with a timer." ;;
    frontend_use_effect) echo "Derive the value during render or use an event handler or a shared hook." ;;
    check_suppressions) echo "Fix the finding instead of suppressing or skipping it." ;;
    glass_stale_hashed_bundles) echo "Delete the superseded hashed Glass bundle in the same change." ;;
    large_source_files) echo "Split by responsibility or delete code; files over 800 lines may not be added." ;;
    markdown_files|progress_logs) echo "Put reports in the PR description or the conversation, not in a new file." ;;
    agents_md_lines) echo "Replace prose with a check or an API change instead of adding rules." ;;
    tracked_archives) echo "Publish archives as release assets, not tracked files." ;;
    deploy_entrypoints) echo "Extend an existing deploy path instead of adding another." ;;
    go_direct_deps|npm_deps) echo "Use the standard library or an existing dependency." ;;
    cjk_text_lines) echo "Komari Lite is English-only; write the text in English." ;;
  esac
}

mode=${1:-check}
declare -A base=()
if [[ -f $baseline_file ]]; then
  while IFS='=' read -r k v; do [[ -n $k ]] && base[$k]=$v; done < "$baseline_file"
elif [[ $mode != --init ]]; then
  echo "missing $baseline_file; run: bash scripts/guardrails.sh --init" >&2
  exit 2
fi

fail=0
lowered=0
out=""
printf '%-28s %8s %8s\n' metric current baseline
for m in "${metrics[@]}"; do
  cur=$("metric_$m")
  b=${base[$m]:-}
  status=ok
  if [[ $mode == --init ]]; then
    b=$cur
  elif [[ -z $b ]]; then
    status="NO BASELINE"; fail=1
  elif (( cur > b )); then
    status="WORSE"; fail=1
  elif (( cur < b )); then
    status="lower"; lowered=1
  fi
  printf '%-28s %8s %8s  %s\n' "$m" "$cur" "${b:--}" "$status"
  [[ $status == WORSE ]] && printf '  -> %s\n' "$(hint "$m")"
  if [[ $mode == --init || ( $mode == --update && -n $b && $cur -le $b ) ]]; then
    out+="$m=$cur"$'\n'
  else
    out+="$m=$b"$'\n'
  fi
done

if [[ $mode == --init || $mode == --update ]]; then
  if (( fail )); then
    echo "refusing to update: a metric got worse; raising a baseline needs the owner's explicit approval" >&2
    exit 1
  fi
  printf '%s' "$out" > "$baseline_file"
  echo "wrote $baseline_file"
  exit 0
fi

if (( fail )); then
  echo "guardrails: FAILED" >&2
  exit 1
fi
(( lowered )) && echo "guardrails: improved; lock it in with: bash scripts/guardrails.sh --update"
echo "guardrails: ok"
