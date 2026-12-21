#!/usr/bin/env bash
set -euo pipefail

usage() {
    cat <<'EOF'
Usage: ./tools/assets/scripts/covgate.sh

Checks per-package test coverage against thresholds for docs/tools/assets/.
Uses .covgate files per package; falls back to covgate's default threshold.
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
exec go tool miru covgate \
    --packages="./..." \
    --src-prefix="."
