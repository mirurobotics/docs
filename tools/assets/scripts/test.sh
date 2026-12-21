#!/usr/bin/env bash
set -euo pipefail

usage() {
    cat <<'EOF'
Usage: ./tools/assets/scripts/test.sh [-- extra args]

Runs Go tests for docs/tools/assets/ via go tool miru test.
Arguments after -- are passed through to go test.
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

cd "${images_dir}"
exec go tool miru test -- "$@"
