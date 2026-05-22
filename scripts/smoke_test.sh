#!/usr/bin/env bash
# Run a small set of .dvn programs and fail on non-zero exit.
set -euo pipefail

LAYMAN="${1:-./layman}"
ROOT="$(cd "$(dirname "$0")/.." && pwd)"

if [[ ! -x "$LAYMAN" ]] && ! command -v "$LAYMAN" >/dev/null 2>&1; then
  echo "smoke_test: layman binary not found: $LAYMAN" >&2
  exit 1
fi

run() {
  local script="$1"
  local expected="${2:-}"
  echo "==> $script"
  local out
  out="$("$LAYMAN" run "$ROOT/tests/$script" 2>&1)" || {
    echo "FAILED: $script" >&2
    exit 1
  }
  if [[ -n "$expected" && "$out" != *"$expected"* ]]; then
    echo "FAILED: $script — expected output containing: $expected" >&2
    echo "Got: $out" >&2
    exit 1
  fi
}

run hello.dvn "Hello, World!"
run test_factorial.dvn "120"
run test_nothing.dvn
run test_math.dvn

echo "All smoke tests passed."
