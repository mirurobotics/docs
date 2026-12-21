#!/usr/bin/env bash
set -euo pipefail

usage() {
    cat <<'EOF'
Usage: LINT_FIX=0 ./tools/assets/scripts/lint.sh

Runs gotools (custom linter + gofumpt + golangci-lint + deadcode)
against docs/tools/assets/, excluding the tempdir rule. Set LINT_FIX=0
to run in check-only mode (for CI); omit or set
LINT_FIX=1 for auto-fix mode (default for local runs).
EOF
}

case "${1:-}" in
    -h | --help)
        usage
        exit 0
        ;;
esac

script_dir="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
images_dir="$(cd -- "${script_dir}/.." && pwd)"

FIX="--fix"
if [ "${LINT_FIX:-1}" = "0" ]; then
    FIX="--fix=false"
fi

cd "${images_dir}"
exec go tool miru lint --paths="${images_dir}" --exclude=tempdir ${FIX}
