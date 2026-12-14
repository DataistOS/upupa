#!/usr/bin/env bash
#
# Validates and delivers Archify architecture JSON views as HTML files,
# generates an index.html page for all delivered views, and prints a summary
# report in the terminal.
#
# Usage:
#   archify-build.sh [repo_dir]
#
# Arguments:
#   repo_dir  Optional path to the target repository root. Defaults to the
#             repository root inferred from this script's directory.
#
# Environment Variables:
#   ARCHIFY_CLI      Explicit path to archify.mjs (overrides auto-discovery).
#   ARCHIFY_QUALITY  Archify quality profile. Defaults to "showcase".
#   NO_COLOR         Disables ANSI terminal colors when non-empty.

set -u

# Prints a styled header banner for the build run.
print_banner() {
  local repo_dir="$1"
  local quality="$2"
  local cli_path="$3"

  printf '\n'
  printf '%s============================================================%s\n' "$C_BOLD$C_CYAN" "$C_RESET"
  printf '%s  Archify Architecture Build Pipeline%s\n' "$C_BOLD$C_CYAN" "$C_RESET"
  printf '%s============================================================%s\n' "$C_BOLD$C_CYAN" "$C_RESET"
  printf '  %sRepository :%s %s\n' "$C_DIM" "$C_RESET" "$repo_dir"
  printf '  %sQuality    :%s %s\n' "$C_DIM" "$C_RESET" "$quality"
  printf '  %sCLI Entry  :%s %s\n' "$C_DIM" "$C_RESET" "$cli_path"
  printf '%s------------------------------------------------------------%s\n\n' "$C_DIM" "$C_RESET"
}

# Prints a clean end-of-run summary table with view statuses and counts.
print_summary() {
  local html_dir="$1"
  local total="$2"
  local succeeded="$3"
  local failed="$4"
  local elapsed="$5"
  local index_status="$6"

  printf '\n%s============================================================%s\n' "$C_BOLD$C_CYAN" "$C_RESET"
  printf '%s  Build Summary Report%s\n' "$C_BOLD$C_CYAN" "$C_RESET"
  printf '%s============================================================%s\n' "$C_BOLD$C_CYAN" "$C_RESET"

  if [[ "${#VIEW_NAMES[@]}" -gt 0 ]]; then
    local i
    for i in "${!VIEW_NAMES[@]}"; do
      local name="${VIEW_NAMES[$i]}"
      local status="${VIEW_STATUSES[$i]}"
      if [[ "$status" == "OK" ]]; then
        printf '  %s[OK]%s   %-28s -> %s.html\n' "$C_GREEN$C_BOLD" "$C_RESET" "$name" "$name"
      else
        printf '  %s[FAIL]%s %-28s -> %s\n' "$C_RED$C_BOLD" "$C_RESET" "$name" "$status"
      fi
    done
    printf '%s------------------------------------------------------------%s\n' "$C_DIM" "$C_RESET"
  fi

  printf '  %sTotal Views :%s %d\n' "$C_DIM" "$C_RESET" "$total"
  printf '  %sSucceeded   :%s %s%d%s\n' "$C_DIM" "$C_RESET" "$C_GREEN" "$succeeded" "$C_RESET"
  if [[ "$failed" -gt 0 ]]; then
    printf '  %sFailed      :%s %s%d%s\n' "$C_DIM" "$C_RESET" "$C_RED" "$failed" "$C_RESET"
  else
    printf '  %sFailed      :%s 0\n' "$C_DIM" "$C_RESET"
  fi
  printf '  %sIndex Page  :%s %s\n' "$C_DIM" "$C_RESET" "$index_status"
  printf '  %sOutput Dir  :%s %s\n' "$C_DIM" "$C_RESET" "$html_dir"
  printf '  %sDuration    :%s %ss\n' "$C_DIM" "$C_RESET" "$elapsed"
  printf '%s============================================================%s\n\n' "$C_BOLD$C_CYAN" "$C_RESET"
}

# Finds the Archify CLI entry point.
# Priority order: ARCHIFY_CLI env var, PATH lookup, ancestor directories of the
# target repository, bounded search under $HOME, and known tools fallback.
find_archify_cli() {
  local search_root="$1"

  if [[ -n "${ARCHIFY_CLI:-}" && -f "${ARCHIFY_CLI}" ]]; then
    (cd "$(dirname "${ARCHIFY_CLI}")" && printf '%s/%s\n' "$(pwd)" "$(basename "${ARCHIFY_CLI}")")
    return 0
  fi

  if command -v archify >/dev/null 2>&1; then
    command -v archify
    return 0
  fi

  local dir="$search_root"
  while [[ -n "$dir" && "$dir" != "/" ]]; do
    if [[ -f "$dir/archify/bin/archify.mjs" ]]; then
      printf '%s\n' "$dir/archify/bin/archify.mjs"
      return 0
    fi
    if [[ -f "$dir/bin/archify.mjs" ]]; then
      printf '%s\n' "$dir/bin/archify.mjs"
      return 0
    fi
    dir="$(dirname "$dir")"
  done

  if [[ -n "${HOME:-}" && -d "$HOME" ]]; then
    local found
    found="$(find "$HOME" -maxdepth 8 -path "*/archify/archify/bin/archify.mjs" 2>/dev/null | head -n 1 || true)"
    if [[ -n "$found" ]]; then
      printf '%s\n' "$found"
      return 0
    fi
  fi

  local default_cli="/home/hadi/5ec0ndbr42n/biological_system/nervous_system/central_nervous_system/brain/mind/learning/hard_skills/tools/Archify - Turn anything you want to understand, plan, or share into an interactive visual/archify/archify/bin/archify.mjs"
  if [[ -f "$default_cli" ]]; then
    printf '%s\n' "$default_cli"
    return 0
  fi

  return 1
}

# Initializes ANSI color variables unless NO_COLOR is set or stdout is not a TTY.
if [[ -z "${NO_COLOR:-}" && -t 1 ]]; then
  C_RESET=$'\033[0m'
  C_BOLD=$'\033[1m'
  C_DIM=$'\033[2m'
  C_RED=$'\033[31m'
  C_GREEN=$'\033[32m'
  C_YELLOW=$'\033[33m'
  C_CYAN=$'\033[36m'
else
  C_RESET=""
  C_BOLD=""
  C_DIM=""
  C_RED=""
  C_GREEN=""
  C_YELLOW=""
  C_CYAN=""
fi

START_TS="${SECONDS:-0}"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
DEFAULT_REPO_DIR="$(cd "$SCRIPT_DIR/../../.." && pwd)"
RAW_REPO_DIR="${1:-$DEFAULT_REPO_DIR}"

if [[ ! -d "$RAW_REPO_DIR" ]]; then
  printf '%sError:%s Target repository directory does not exist: %s\n' "$C_RED$C_BOLD" "$C_RESET" "$RAW_REPO_DIR" >&2
  exit 1
fi
REPO_DIR="$(cd "$RAW_REPO_DIR" && pwd)"

QUALITY="${ARCHIFY_QUALITY:-showcase}"
ARCH_BASE="$REPO_DIR/upupa_docs/architecture/archify"
JSON_DIR="$ARCH_BASE/json"
HTML_DIR="$ARCH_BASE/html"

ARCHIFY_CLI="$(find_archify_cli "$REPO_DIR")"

if [[ -z "$ARCHIFY_CLI" || ! -f "$ARCHIFY_CLI" ]]; then
  printf '%sError:%s archify.mjs not found. Set ARCHIFY_CLI or pass repo_dir.\n' "$C_RED$C_BOLD" "$C_RESET" >&2
  exit 1
fi

if [[ ! -d "$JSON_DIR" ]]; then
  printf '%sError:%s Source JSON directory does not exist: %s\n' "$C_RED$C_BOLD" "$C_RESET" "$JSON_DIR" >&2
  exit 1
fi

mkdir -p "$HTML_DIR"
print_banner "$REPO_DIR" "$QUALITY" "$ARCHIFY_CLI"

VIEW_NAMES=()
VIEW_STATUSES=()
TOTAL_VIEWS=0
SUCCEEDED_VIEWS=0
FAILED_VIEWS=0
PIPELINE_EXIT_CODE=0

# Validate and render every architecture JSON view into HTML_DIR.
for src in "$JSON_DIR"/*.architecture.json; do
  [[ -e "$src" ]] || continue
  base="$(basename "$src" .architecture.json)"
  out="$HTML_DIR/${base}.html"
  TOTAL_VIEWS=$((TOTAL_VIEWS + 1))
  VIEW_NAMES+=("$base")

  printf '%s[%d]%s %sValidating%s %s...\n' "$C_CYAN" "$TOTAL_VIEWS" "$C_RESET" "$C_BOLD" "$C_RESET" "$base"
  if ! node "$ARCHIFY_CLI" validate architecture "$src" --quality "$QUALITY" --json; then
    printf '%s  -> Validation failed for %s%s\n' "$C_RED" "$base" "$C_RESET" >&2
    VIEW_STATUSES+=("validate failed")
    FAILED_VIEWS=$((FAILED_VIEWS + 1))
    PIPELINE_EXIT_CODE=1
    continue
  fi

  printf '%s[%d]%s %sDelivering%s %s -> %s\n' "$C_CYAN" "$TOTAL_VIEWS" "$C_RESET" "$C_BOLD" "$C_RESET" "$base" "$out"
  if ! node "$ARCHIFY_CLI" deliver architecture "$src" "$out" --quality "$QUALITY" --json; then
    printf '%s  -> Delivery failed for %s%s\n' "$C_RED" "$base" "$C_RESET" >&2
    VIEW_STATUSES+=("deliver failed")
    FAILED_VIEWS=$((FAILED_VIEWS + 1))
    PIPELINE_EXIT_CODE=1
    continue
  fi

  VIEW_STATUSES+=("OK")
  SUCCEEDED_VIEWS=$((SUCCEEDED_VIEWS + 1))
done

if [[ "$TOTAL_VIEWS" -eq 0 ]]; then
  printf '%sWarning:%s No *.architecture.json files found in %s\n' "$C_YELLOW" "$C_RESET" "$JSON_DIR" >&2
fi

# Generate index.html for all delivered HTML views.
INDEX_STATUS="skipped"
if python3 - "$JSON_DIR" "$HTML_DIR" <<'PY'
"""Generates an index.html page for delivered Archify HTML views."""

import glob
import html
import json
import os
import sys

SUFFIX = ".architecture.json"

INDEX_TEMPLATE = '''<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>Architecture Views Index</title>
  <style>
    :root {
      color-scheme: dark;
      --bg: #0b0f17;
      --panel: #121826;
      --border: #243047;
      --text: #e6edf7;
      --muted: #93a4be;
      --accent: #38bdf8;
    }
    * { box-sizing: border-box; }
    body {
      margin: 0;
      padding: 32px 20px;
      font-family: ui-sans-serif, system-ui, -apple-system, Segoe UI, Roboto, sans-serif;
      background: var(--bg);
      color: var(--text);
    }
    .wrap { max-width: 960px; margin: 0 auto; }
    h1 { margin: 0 0 8px; font-size: 24px; }
    p.lead { margin: 0 0 24px; color: var(--muted); font-size: 14px; }
    .grid {
      display: grid;
      grid-template-columns: repeat(auto-fit, minmax(270px, 1fr));
      gap: 14px;
    }
    .card {
      display: block;
      text-decoration: none;
      color: inherit;
      background: var(--panel);
      border: 1px solid var(--border);
      border-radius: 12px;
      padding: 16px;
      transition: border-color .15s ease, transform .15s ease;
    }
    .card:hover {
      border-color: var(--accent);
      transform: translateY(-2px);
    }
    .slug { font-size: 12px; color: var(--accent); margin-bottom: 6px; font-family: ui-monospace, monospace; }
    .title { font-size: 16px; font-weight: 600; margin-bottom: 6px; }
    .sub { font-size: 13px; color: var(--muted); line-height: 1.45; }
  </style>
</head>
<body>
  <div class="wrap">
    <h1>Architecture Views</h1>
    <p class="lead">Generated Archify HTML views (__VIEW_COUNT__ views)</p>
    <div class="grid">__CARDS__
    </div>
  </div>
</body>
</html>
'''


def _strip_suffix(filename):
  """Removes the .architecture.json suffix in a Python 3.8+ compatible way."""
  if filename.endswith(SUFFIX):
    return filename[: -len(SUFFIX)]
  return filename


def build_index(json_dir, html_dir):
  """Writes index.html inside html_dir and returns the indexed view count."""
  entries = []

  for path in sorted(glob.glob(os.path.join(json_dir, "*" + SUFFIX))):
    base = _strip_suffix(os.path.basename(path))
    html_file = "%s.html" % base
    if not os.path.exists(os.path.join(html_dir, html_file)):
      continue

    with open(path, encoding="utf-8") as f:
      data = json.load(f)

    meta = data.get("meta") or {}
    title = meta.get("title") or base
    subtitle = meta.get("subtitle") or ""
    entries.append((base, html_file, str(title), str(subtitle)))

  cards = []
  for base, html_file, title, subtitle in entries:
    cards.append(
        '''
      <a class="card" href="%s" target="_blank" rel="noopener">
        <div class="slug">%s · %s</div>
        <div class="title">%s</div>
        <div class="sub">%s</div>
      </a>'''
        % (
            html.escape(html_file),
            html.escape(base),
            html.escape(html_file),
            html.escape(title),
            html.escape(subtitle),
        )
    )

  index_html = (
      INDEX_TEMPLATE.replace("__VIEW_COUNT__", str(len(entries)))
      .replace("__CARDS__", "".join(cards))
  )

  os.makedirs(html_dir, exist_ok=True)
  index_path = os.path.join(html_dir, "index.html")
  with open(index_path, "w", encoding="utf-8") as f:
    f.write(index_html)

  print("%s (%d views)" % (index_path, len(entries)))
  return len(entries)


if __name__ == "__main__":
  build_index(sys.argv[1], sys.argv[2])
PY
then
  INDEX_STATUS="$HTML_DIR/index.html"
else
  INDEX_STATUS="failed"
  PIPELINE_EXIT_CODE=1
fi

ELAPSED_SEC=$((${SECONDS:-0} - START_TS))
print_summary "$HTML_DIR" "$TOTAL_VIEWS" "$SUCCEEDED_VIEWS" "$FAILED_VIEWS" "$ELAPSED_SEC" "$INDEX_STATUS"
exit "$PIPELINE_EXIT_CODE"
