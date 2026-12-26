#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Copyright 2026 The garm-provider-proxmox Authors
#
# Runs every test with the race detector, and writes the coverage to coverage.txt.
# It fails when the coverage or the number of tests is below .github/metrics.json.
# With --write it puts the new numbers there. The mock Proxmox API does not count.
# It needs Go and jq.
set -euo pipefail

cd "$(dirname "$(realpath "${BASH_SOURCE[0]}")")/.."
metrics=.github/metrics.json
work="$(mktemp -d)"
trap 'rm -rf "${work:?}"' EXIT

go test -race -json -covermode=atomic -coverpkg=./... -coverprofile="$work/all" ./... > "$work/results" || {
  jq -r 'select(.Action == "output") | .Output' "$work/results" | grep -vE '^(=== |ok |\?|PASS|coverage:)' >&2
  exit 1
}
grep -v '/internal/pvefake/' "$work/all" > coverage.txt

coverage="$(go tool cover -func=coverage.txt | awk '$1 == "total:" { sub("%", "", $3); print $3 }')"
tests="$(jq -s '[.[] | select(.Action == "pass" and .Test != null)] | length' "$work/results")"
echo "Coverage: $coverage percent. Tests: $tests."

if [[ "${1:-}" == --write ]]; then
  jq --argjson coverage "$coverage" --argjson tests "$tests" '.coverage = $coverage | .tests = $tests' "$metrics" > "$work/metrics"
  cp "$work/metrics" "$metrics"
fi
jq -e --argjson coverage "$coverage" --argjson tests "$tests" '.coverage <= $coverage and .tests <= $tests' "$metrics" > /dev/null || {
  echo "$metrics asks for at least $(jq -r '"\(.coverage) percent and \(.tests) tests"' "$metrics")." >&2
  exit 1
}
