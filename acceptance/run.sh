#!/usr/bin/env bash
# run.sh FEATURE_FILE: runs Given/When/Then scenarios against BASE_URL.
# DRY_RUN=1 only checks that every line matches a step in steps_test.go.
set -euo pipefail
feature=$(realpath "$1")
cd "$(dirname "$0")"
FEATURE_FILE="$feature" go test -count=1 -v -run '^TestFeatures$' .
