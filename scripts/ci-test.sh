#!/bin/sh
# usage: sh scripts/ci-test.sh <output file> <command that prints "go test -v" output>
# Runs the tests, prints one line per package (everything when they fail), and fails when the
# command fails, when a test was skipped or when no test ran. "go test" exits 0 in the last two.
OUT="${1:?usage: $0 <output file> <command...>}"
shift
"$@" > "$OUT" 2>&1
RC=$?
if [ "$RC" -eq 0 ]; then grep '^ok ' "$OUT"; else grep -vE '^ *(=== (RUN|PAUSE|CONT|NAME)|--- PASS)|no test files' "$OUT"; fi
PASSED=$(grep -c '^--- PASS' "$OUT")
SKIPPED=$(grep -cE '^ *--- SKIP' "$OUT")
FAILED=$(grep -c '^--- FAIL' "$OUT")
echo "tests: $PASSED passed, $FAILED failed, $SKIPPED skipped; exit code $RC"
if [ "$RC" -ne 0 ]; then echo "TESTS FAILED"; grep -E '^ *--- FAIL|^FAIL' "$OUT"; exit "$RC"; fi
if [ "$SKIPPED" -ne 0 ]; then echo "SKIPPED TESTS ARE A FAILURE IN CI:"; grep -E '^ *--- SKIP' "$OUT"; exit 1; fi
if [ "$PASSED" -eq 0 ]; then echo "NO TESTS RAN"; exit 1; fi
