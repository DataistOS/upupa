#!/usr/bin/env bash
#
# Runs static analysis (go vet, flutter analyze, dart analyze) and test suites
# across Upupa modules, prints a summary report, and lists problematic files.

set -uo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
SCRIPT_START_TS=$(date +%s)
TMP_DIR="$(mktemp -d "${TMPDIR:-/tmp}/upupa_checks.XXXXXX")"
PROBLEM_FILES_RAW="$TMP_DIR/problem_files.raw"
touch "$PROBLEM_FILES_RAW"

cleanup() {
  rm -rf "$TMP_DIR"
}
trap cleanup EXIT

# Enable ANSI colors only when stdout is a TTY and NO_COLOR is unset.
if [ -t 1 ] && [ -z "${NO_COLOR:-}" ]; then
  C_RESET="\033[0m"
  C_BOLD="\033[1m"
  C_DIM="\033[2m"
  C_RED="\033[31m"
  C_GREEN="\033[32m"
  C_YELLOW="\033[33m"
  C_BLUE="\033[34m"
  C_CYAN="\033[36m"
else
  C_RESET=""
  C_BOLD=""
  C_DIM=""
  C_RED=""
  C_GREEN=""
  C_YELLOW=""
  C_BLUE=""
  C_CYAN=""
fi

GO_ANALYZE="SKIPPED"
GO_TEST="SKIPPED"
FLUTTER_ANALYZE="SKIPPED"
FLUTTER_TEST="SKIPPED"
DART_ANALYZE="SKIPPED"
DART_TEST="SKIPPED"

GO_DURATION="0s"
FLUTTER_DURATION="0s"
DART_DURATION="0s"

FLUTTER_TEST_COUNT=0
DART_TEST_COUNT=0

format_duration() {
  local sec="$1"
  if [ "$sec" -ge 60 ]; then
    printf "%dm %ds" "$((sec / 60))" "$((sec % 60))"
  else
    printf "%ds" "$sec"
  fi
}

color_status() {
  case "$1" in
    PASSED)       printf "%b[PASSED]%b" "$C_GREEN$C_BOLD" "$C_RESET" ;;
    FAILED)       printf "%b[FAILED]%b" "$C_RED$C_BOLD" "$C_RESET" ;;
    NO_TESTS)     printf "%b[NO_TESTS]%b" "$C_YELLOW$C_BOLD" "$C_RESET" ;;
    MISSING_TOOL) printf "%b[MISSING_TOOL]%b" "$C_YELLOW$C_BOLD" "$C_RESET" ;;
    *)            printf "%b[SKIPPED]%b" "$C_DIM" "$C_RESET" ;;
  esac
}

print_section_banner() {
  local title="$1"
  local subtitle="$2"
  echo ""
  printf "%b━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━%b\n" "$C_CYAN" "$C_RESET"
  printf "%b  %s%b\n" "$C_BOLD$C_CYAN" "$title" "$C_RESET"
  printf "%b  %s%b\n" "$C_DIM" "$subtitle" "$C_RESET"
  printf "%b━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━%b\n" "$C_CYAN" "$C_RESET"
}

count_dart_test_files() {
  local test_dir="$1"
  if [ ! -d "$test_dir" ]; then
    echo 0
    return
  fi
  find "$test_dir" -maxdepth 5 -type f -name "*_test.dart" | wc -l | tr -d ' '
}

normalize_candidate_path() {
  local module_prefix="$1"
  local raw_path="$2"

  raw_path="${raw_path#file://}"
  raw_path="${raw_path#./}"

  if [[ "$raw_path" == "$ROOT_DIR/"* ]]; then
    printf "%s\n" "${raw_path#"$ROOT_DIR/"}"
    return
  fi

  case "$raw_path" in
    upupa_backend/*|upupa_frontend/*|upupa_dart/*)
      printf "%s\n" "$raw_path"
      ;;
    *)
      printf "%s/%s\n" "$module_prefix" "$raw_path"
      ;;
  esac
}

# Extracts .go and .dart file paths from a failed command's combined log.
extract_problem_files() {
  local module_prefix="$1"
  local log_file="$2"

  [ -f "$log_file" ] || return 0

  sed -E 's/\x1B\[[0-9;]*[mK]//g' "$log_file" \
    | grep -Eo '(file://)?([A-Za-z0-9_./-]+\.(go|dart))(:[0-9]+)?' \
    | sed -E 's/:[0-9]+$//' \
    | while IFS= read -r candidate; do
        norm="$(normalize_candidate_path "$module_prefix" "$candidate")"
        if [ -f "$ROOT_DIR/$norm" ]; then
          printf "%s\n" "$norm"
        fi
      done >> "$PROBLEM_FILES_RAW" || true
}

# Runs a command inside work_dir, streams output to terminal and log_file,
# and returns the real exit status of the command (not tee).
run_logged_step() {
  local work_dir="$1"
  local module_prefix="$2"
  local step_name="$3"
  local log_file="$TMP_DIR/${step_name}.log"
  shift 3

  (
    cd "$work_dir" || exit 1
    "$@"
  ) 2>&1 | tee "$log_file"
  local cmd_exit=${PIPESTATUS[0]}

  if [ "$cmd_exit" -eq 0 ]; then
    return 0
  else
    extract_problem_files "$module_prefix" "$log_file"
    return 1
  fi
}

# 1. Go Backend
if [ -d "$ROOT_DIR/upupa_backend" ] && [ -f "$ROOT_DIR/upupa_backend/go.mod" ]; then
  print_section_banner "GO BACKEND" "upupa_backend  |  go vet ./...  &  go test -race ./..."
  start_ts=$(date +%s)

  printf "%b[STEP 1/2]%b Running go vet ./... in upupa_backend\n" "$C_BOLD" "$C_RESET"
  if run_logged_step "$ROOT_DIR/upupa_backend" "upupa_backend" "go_vet" go vet ./...; then
    GO_ANALYZE="PASSED"
  else
    GO_ANALYZE="FAILED"
  fi

  printf "\n%b[STEP 2/2]%b Running go test -race ./... in upupa_backend\n" "$C_BOLD" "$C_RESET"
  if run_logged_step "$ROOT_DIR/upupa_backend" "upupa_backend" "go_test" go test -race ./...; then
    GO_TEST="PASSED"
  else
    GO_TEST="FAILED"
  fi

  GO_DURATION=$(format_duration "$(( $(date +%s) - start_ts ))")
  printf "\n%b-> Go finished:%b vet=%b  test=%b  (%s)\n" \
    "$C_BOLD" "$C_RESET" "$(color_status "$GO_ANALYZE")" "$(color_status "$GO_TEST")" "$GO_DURATION"
fi

# 2. Flutter App
if [ -d "$ROOT_DIR/upupa_frontend" ] && [ -f "$ROOT_DIR/upupa_frontend/pubspec.yaml" ]; then
  print_section_banner "FLUTTER APP" "upupa_frontend  |  flutter analyze  &  flutter test"
  start_ts=$(date +%s)
  FLUTTER_TEST_COUNT=$(count_dart_test_files "$ROOT_DIR/upupa_frontend/test")
  printf "%b[INFO]%b Discovered %s test file(s) in upupa_frontend/test\n" "$C_DIM" "$C_RESET" "$FLUTTER_TEST_COUNT"

  if ! command -v flutter >/dev/null 2>&1; then
    printf "%b[WARN]%b flutter command not found in PATH\n" "$C_YELLOW" "$C_RESET"
    FLUTTER_ANALYZE="MISSING_TOOL"
    FLUTTER_TEST="MISSING_TOOL"
  else
    printf "%b[STEP 1/2]%b Running flutter analyze in upupa_frontend\n" "$C_BOLD" "$C_RESET"
    if run_logged_step "$ROOT_DIR/upupa_frontend" "upupa_frontend" "flutter_analyze" flutter analyze; then
      FLUTTER_ANALYZE="PASSED"
    else
      FLUTTER_ANALYZE="FAILED"
    fi

    printf "\n%b[STEP 2/2]%b Running flutter test in upupa_frontend\n" "$C_BOLD" "$C_RESET"
    if [ "$FLUTTER_TEST_COUNT" -eq 0 ]; then
      printf "%b[INFO]%b Skipping flutter test because no *_test.dart files were found\n" "$C_YELLOW" "$C_RESET"
      FLUTTER_TEST="NO_TESTS"
    elif run_logged_step "$ROOT_DIR/upupa_frontend" "upupa_frontend" "flutter_test" flutter test --no-pub; then
      FLUTTER_TEST="PASSED"
    else
      FLUTTER_TEST="FAILED"
    fi
  fi

  FLUTTER_DURATION=$(format_duration "$(( $(date +%s) - start_ts ))")
  printf "\n%b-> Flutter finished:%b analyze=%b  test=%b  (%s)\n" \
    "$C_BOLD" "$C_RESET" "$(color_status "$FLUTTER_ANALYZE")" "$(color_status "$FLUTTER_TEST")" "$FLUTTER_DURATION"
fi

# 3. Dart SDK
if [ -d "$ROOT_DIR/upupa_dart" ] && [ -f "$ROOT_DIR/upupa_dart/pubspec.yaml" ]; then
  print_section_banner "DART SDK" "upupa_dart  |  analyze  &  test"
  start_ts=$(date +%s)
  DART_TEST_COUNT=$(count_dart_test_files "$ROOT_DIR/upupa_dart/test")
  printf "%b[INFO]%b Discovered %s test file(s) in upupa_dart/test\n" "$C_DIM" "$C_RESET" "$DART_TEST_COUNT"

  if command -v dart >/dev/null 2>&1; then
    printf "%b[STEP 1/2]%b Running dart analyze in upupa_dart\n" "$C_BOLD" "$C_RESET"
    if run_logged_step "$ROOT_DIR/upupa_dart" "upupa_dart" "dart_analyze" dart analyze; then
      DART_ANALYZE="PASSED"
    else
      DART_ANALYZE="FAILED"
    fi

    printf "\n%b[STEP 2/2]%b Running dart test in upupa_dart\n" "$C_BOLD" "$C_RESET"
    if [ "$DART_TEST_COUNT" -eq 0 ]; then
      printf "%b[INFO]%b Skipping dart test because no *_test.dart files were found\n" "$C_YELLOW" "$C_RESET"
      DART_TEST="NO_TESTS"
    elif run_logged_step "$ROOT_DIR/upupa_dart" "upupa_dart" "dart_test" dart test --no-pub; then
      DART_TEST="PASSED"
    else
      DART_TEST="FAILED"
    fi
  elif command -v flutter >/dev/null 2>&1; then
    DART_ANALYZE="SKIPPED"
    printf "%b[STEP 1/1]%b Running flutter test in upupa_dart\n" "$C_BOLD" "$C_RESET"
    if [ "$DART_TEST_COUNT" -eq 0 ]; then
      printf "%b[INFO]%b Skipping flutter test because no *_test.dart files were found\n" "$C_YELLOW" "$C_RESET"
      DART_TEST="NO_TESTS"
    elif run_logged_step "$ROOT_DIR/upupa_dart" "upupa_dart" "dart_flutter_test" flutter test --no-pub; then
      DART_TEST="PASSED"
    else
      DART_TEST="FAILED"
    fi
  else
    printf "%b[WARN]%b dart/flutter command not found in PATH\n" "$C_YELLOW" "$C_RESET"
    DART_ANALYZE="MISSING_TOOL"
    DART_TEST="MISSING_TOOL"
  fi

  DART_DURATION=$(format_duration "$(( $(date +%s) - start_ts ))")
  printf "\n%b-> Dart finished:%b analyze=%b  test=%b  (%s)\n" \
    "$C_BOLD" "$C_RESET" "$(color_status "$DART_ANALYZE")" "$(color_status "$DART_TEST")" "$DART_DURATION"
fi

TOTAL_DURATION=$(format_duration "$(( $(date +%s) - SCRIPT_START_TS ))")

# Print summary table.
echo ""
printf "%b╔═══════════════════════════════╦══════════════╦══════════════╦═════════════╣%b\n" "$C_BLUE$C_BOLD" "$C_RESET"
printf "%b║ %-29s ║ %-12s ║ %-12s ║ %-11s ║%b\n" "$C_BOLD" "Module" "Analyze/Vet" "Tests" "Duration" "$C_RESET"
printf "%b╠═══════════════════════════════╬══════════════╬══════════════╬═════════════╣%b\n" "$C_BLUE" "$C_RESET"
printf "║ %-29s ║ %-23b ║ %-23b ║ %-11s ║\n" \
  "Go Backend (upupa_backend)" "$(color_status "$GO_ANALYZE")" "$(color_status "$GO_TEST")" "$GO_DURATION"
printf "║ %-29s ║ %-23b ║ %-23b ║ %-11s ║\n" \
  "Flutter App (upupa_frontend)" "$(color_status "$FLUTTER_ANALYZE")" "$(color_status "$FLUTTER_TEST")" "$FLUTTER_DURATION"
printf "║ %-29s ║ %-23b ║ %-23b ║ %-11s ║\n" \
  "Dart SDK (upupa_dart)" "$(color_status "$DART_ANALYZE")" "$(color_status "$DART_TEST")" "$DART_DURATION"
printf "%b╠═══════════════════════════════╩══════════════╩══════════════╬═════════════╣%b\n" "$C_BLUE$C_BOLD" "$C_RESET"
printf "%b║ %-43s Total: %-11s ║%b\n" "$C_BOLD" "" "$TOTAL_DURATION" "$C_RESET"
printf "%b╚══════════════════════════════════════════════════════════════╩═════════════╝%b\n" "$C_BLUE$C_BOLD" "$C_RESET"

# Print concise list of problematic files if any step failed.
PROBLEM_FILES_UNIQUE="$TMP_DIR/problem_files.unique"
sort -u "$PROBLEM_FILES_RAW" | sed '/^$/d' > "$PROBLEM_FILES_UNIQUE"

HAS_FAILURE=0
for status_var in \
  "$GO_ANALYZE" "$GO_TEST" \
  "$FLUTTER_ANALYZE" "$FLUTTER_TEST" \
  "$DART_ANALYZE" "$DART_TEST"
do
  if [ "$status_var" = "FAILED" ]; then
    HAS_FAILURE=1
    break
  fi
done

if [ "$HAS_FAILURE" -eq 1 ]; then
  echo ""
  printf "%bProblematic files:%b\n" "$C_RED$C_BOLD" "$C_RESET"
  if [ -s "$PROBLEM_FILES_UNIQUE" ]; then
    while IFS= read -r fpath; do
      printf "  - %s\n" "$fpath"
    done < "$PROBLEM_FILES_UNIQUE"
  else
    printf "  - (No specific .go/.dart file path detected in error output)\n"
  fi
  exit 1
fi

exit 0