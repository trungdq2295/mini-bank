#!/usr/bin/env bash
# run.sh FEATURE_FILE: runs Given/When/Then scenarios against BASE_URL (bank) and BILLING_URL.
# DRY_RUN=1 only checks that every line matches a step in steps_test.go.
set -euo pipefail
feature=$(realpath "$1")
# Billing runs next to the bank in docker-compose.yml.
export BILLING_URL="${BILLING_URL:-http://localhost:8081}"
cd "$(dirname "$0")"
FEATURE_FILE="$feature" go test -count=1 -v -run '^TestFeatures$' .
