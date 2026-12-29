#!/usr/bin/env bash
#
# mayhem/test.sh — RUN this repo's OWN functional test suite (already built by mayhem/build.sh).
# exit 0 = pass. EDIT per repo. PATCH-grade oracle: after an agent patches the source, the grader
# rebuilds (build.sh) then runs this. DELETE this file if the repo has no meaningful tests.
#
# IMPORTANT:
#  * Must assert BEHAVIOR/OUTPUT, not just exit status. The oracle has to check asserted values /
#    golden-output diffs / known-answer results — so a PATCH that "fixes" a bug by making the program
#    exit(0) (or any no-op) FAILS here. Running inputs and checking only "exit 0 / didn't crash" is
#    NOT a functional test (it's trivially reward-hackable) — use the project's real assertion suite.
#  * Do NOT build here — mayhem/build.sh already compiled the test suite (with the project's normal
#    flags). This script only RUNS the pre-built tests and reports counts. If the test runner is
#    missing, that's a build.sh bug — fail loudly rather than silently rebuilding.
#  * REQUIRED OUTPUT — a CTRF (https://ctrf.io) summary so Mayhem/the PATCH grader reads the counts:
#      - writes a CTRF JSON report to ${CTRF_REPORT:-$SRC/ctrf-report.json}, and
#      - prints a one-line `CTRF {...}` marker to stdout (same JSON, compact).
#    Only `results.summary` (with tests/passed/failed/pending/skipped/other) is required.
#    Use the emit_ctrf helper below; it computes tests = passed+failed+skipped and sets the exit
#    code (0 iff failed==0). Map your framework's output to passed/failed/skipped.
set -uo pipefail
[ -n "${SOURCE_DATE_EPOCH:-}" ] || unset SOURCE_DATE_EPOCH
: "${MAYHEM_JOBS:=$(nproc)}"   # build parallelism; env-overridable, falls back to nproc (use -j"$MAYHEM_JOBS")
cd "$SRC"

# emit_ctrf <tool> <passed> <failed> [skipped] [pending] [other]
# Writes a CTRF report (file + stdout `CTRF {...}` marker) and returns non-zero iff failed>0.
emit_ctrf() {
  local tool="$1" passed="$2" failed="$3" skipped="${4:-0}" pending="${5:-0}" other="${6:-0}"
  local tests=$(( passed + failed + skipped + pending + other ))
  cat > "${CTRF_REPORT:-$SRC/ctrf-report.json}" <<JSON
{
  "results": {
    "tool": { "name": "$tool" },
    "summary": {
      "tests": $tests,
      "passed": $passed,
      "failed": $failed,
      "pending": $pending,
      "skipped": $skipped,
      "other": $other
    }
  }
}
JSON
  printf 'CTRF {"results":{"tool":{"name":"%s"},"summary":{"tests":%d,"passed":%d,"failed":%d,"pending":%d,"skipped":%d,"other":%d}}}\n' \
    "$tool" "$tests" "$passed" "$failed" "$pending" "$skipped" "$other"
  [ "$failed" -eq 0 ]
}

# RUN the unit-test binaries that mayhem/build.sh compiled (`go test -c`, normal flags).
# Run with -test.short, as upstream's `make test` does.
# Each test asserts known-answer behavior (manifest round-trips, error-code JSON, htpasswd auth results,
# config parsing, URL building). We count top-level `--- PASS/FAIL/SKIP` lines from `-test.v`.
TESTDIR="$SRC/mayhem-build/tests"
passed=0; failed=0; skipped=0
shopt -s nullglob
bins=("$TESTDIR"/*.test)
if [ "${#bins[@]}" -eq 0 ]; then
  echo "test.sh: no test binaries in $TESTDIR (build.sh should have produced them)" >&2
  emit_ctrf "go-test" 0 1 0
  exit 1
fi
for b in "${bins[@]}"; do
  name="$(basename "$b" .test)"
  pkgdir="$SRC/$(echo "$name" | sed 's#_#/#g')"
  # package dir: tests read testdata relative to cwd
  [ -d "$pkgdir" ] || pkgdir="$SRC"
  out="$(cd "$pkgdir" && "$b" -test.v -test.short 2>&1)"; rc=$?
  p=$(printf '%s\n' "$out" | grep -c '^--- PASS') || true
  f=$(printf '%s\n' "$out" | grep -c '^--- FAIL') || true
  k=$(printf '%s\n' "$out" | grep -c '^--- SKIP') || true
  if [ "$p" -eq 0 ] && [ "$f" -eq 0 ]; then f=1; echo "test.sh: $name ran no tests (rc=$rc)" >&2; fi
  if [ "$rc" -ne 0 ] && [ "$f" -eq 0 ]; then f=1; fi
  [ "$f" -gt 0 ] && printf '%s\n' "$out" | tail -40
  echo "$name: pass=$p fail=$f skip=$k"
  passed=$((passed+p)); failed=$((failed+f)); skipped=$((skipped+k))
done
emit_ctrf "go-test" "$passed" "$failed" "$skipped"
