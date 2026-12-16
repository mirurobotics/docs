#!/usr/bin/env bash
set -euo pipefail

script_dir="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
repo_root="$(cd -- "${script_dir}/.." && pwd)"

usage() {
  cat <<USAGE
Usage: $(basename "$0")

Rewrite this checkout so its Mintlify preview shows images that are not
uploaded yet. Copies assets/docs/ to docs/assets/docs/, which Mintlify
serves at /assets/docs/, and points every https://assets.mirurobotics.com/docs/
URL under docs/ that has a file under assets/docs/ at that copy.

Only for preview branches: never commit the result to a pull request.
USAGE
}

if [[ "${1:-}" == "-h" || "${1:-}" == "--help" ]]; then
  usage
  exit 0
fi

cd "${repo_root}"

if [[ ! -d assets/docs ]]; then
  echo "No images under assets/docs/."
  exit 0
fi

mkdir -p docs/assets
cp -R assets/docs docs/assets/

grep -rlIZ 'https://assets.mirurobotics.com/docs/' docs \
  | xargs -0 -r perl -pi -e \
    's{https://assets\.mirurobotics\.com/(docs/[^\s"'"'"'()<>]+)}{-f "assets/$1" ? "/assets/$1" : $&}ge'
