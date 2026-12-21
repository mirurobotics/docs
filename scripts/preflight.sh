#!/usr/bin/env bash
set -euo pipefail

REPO_ROOT=$(git rev-parse --show-toplevel)
cd "$REPO_ROOT"

echo "=== Lint Smoke Tests ==="
pnpm run test:lint
echo ""

echo "=== Go Lint (tools/lint) ==="
go -C tools/lint tool miru lint --fix=false
echo ""

echo "=== Go Coverage (tools/lint) ==="
go -C tools/lint tool miru covgate
echo ""

echo "=== Lint ==="
./scripts/lint.sh
echo ""

echo "=== Audit ==="
./scripts/audit.sh
