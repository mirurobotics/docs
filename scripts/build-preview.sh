#!/usr/bin/env bash
set -euo pipefail

script_dir="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
repo_root="$(cd -- "${script_dir}/.." && pwd)"
source "${script_dir}/lib/images.sh"

usage() {
  cat <<USAGE
Usage: $(basename "$0") <images>

Rewrite this checkout so its Mintlify preview shows the images on a PR's
images branch, fetched as the ref <images>. Copies each image at
docs/<path> on that branch to docs/assets/docs/<path>, which Mintlify
serves at /assets/docs/<path>, and points every ${assets_url}/docs/<path>
URL under docs/ at that copy.

Only for preview branches: never commit the result to a pull request.
USAGE
}

if [[ "${1:-}" == "-h" || "${1:-}" == "--help" || $# -ne 1 ]]; then
  usage
  exit 0
fi

images="$1"

cd "${repo_root}"

while IFS= read -r key; do
  mkdir -p "docs/assets/$(dirname -- "${key}")"
  git show "${images}:${key}" > "docs/assets/${key}"
done < <(branch_images "${images}")

grep -rlIFZ "${assets_url}/docs/" docs \
  | ASSETS_URL="${assets_url}" xargs -0 -r perl -pi -e \
    's{\Q$ENV{ASSETS_URL}\E/(docs/[^\s"'"'"'()<>]+)}{-f "docs/assets/$1" ? "/assets/$1" : $&}ge'
