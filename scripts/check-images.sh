#!/usr/bin/env bash
set -euo pipefail

script_dir="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
repo_root="$(cd -- "${script_dir}/.." && pwd)"
source "${script_dir}/lib/images.sh"

usage() {
  cat <<USAGE
Usage: $(basename "$0") <base> [images]

Check that the Publish images workflow can publish, on merge, every
${assets_url} image that pages changed since <base> use. Each must be
either published already or on the PR's images branch, fetched as the ref
[images], under a URL that is still free: published images are never
overwritten. Every file on the images branch must be a PNG, JPEG, GIF or
WebP image under docs/.
USAGE
}

if [[ "${1:-}" == "-h" || "${1:-}" == "--help" || $# -lt 1 || $# -gt 2 ]]; then
  usage
  exit 0
fi

base="$1"
images="${2:-}"

cd "${repo_root}"

staged=()
if [[ -n "${images}" ]]; then
  mapfile -t staged < <(branch_images "${images}")
fi

failures=0

for key in "${staged[@]}"; do
  if ! image_content_type "${key}" > /dev/null; then
    echo "::error::${key}: only .png, .jpg, .jpeg, .gif and .webp images can be published."
    failures=$((failures + 1))
  fi
done

while IFS= read -r key; do
  is_staged=false
  for staged_key in "${staged[@]}"; do
    if [[ "${staged_key}" == "${key}" ]]; then
      is_staged=true
    fi
  done
  code="$(curl --silent --output /dev/null --write-out '%{http_code}' --head "${assets_url}/${key}")"
  if [[ "${code}" == 200 && "${is_staged}" == true ]]; then
    echo "::error::${assets_url}/${key} is already published and is never overwritten: put the new image on the images branch under a new name."
    failures=$((failures + 1))
  elif [[ "${code}" != 200 && "${is_staged}" == false ]]; then
    echo "::error::${assets_url}/${key} is neither published nor on the images branch."
    failures=$((failures + 1))
  fi
done < <(changed_image_keys "${base}...HEAD")

if [[ "${failures}" -gt 0 ]]; then
  exit 1
fi

echo "Every image the changed pages use is published or on the images branch."
