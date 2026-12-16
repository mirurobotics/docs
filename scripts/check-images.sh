#!/usr/bin/env bash
set -euo pipefail

script_dir="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
repo_root="$(cd -- "${script_dir}/.." && pwd)"

usage() {
  cat <<USAGE
Usage: $(basename "$0") <base>

Check the images a pull request adds under assets/docs/, compared with the
commit <base>, before the Upload images workflow publishes them on merge.
Each must be a PNG, JPEG, GIF or WebP image whose URL on
https://assets.mirurobotics.com is still free. Published images are never
overwritten, so changing an image already under assets/docs/ fails too.
USAGE
}

if [[ "${1:-}" == "-h" || "${1:-}" == "--help" ]]; then
  usage
  exit 0
fi

base="${1:?$(usage)}"

cd "${repo_root}"

failures=0

while IFS=$'\t' read -r status path; do
  [[ -n "${path}" ]] || continue
  if [[ "${status}" == D ]]; then
    continue
  fi
  if [[ "${status}" != A ]]; then
    echo "::error file=${path}::Published images are never overwritten: add the new image under a new name."
    failures=$((failures + 1))
    continue
  fi
  case "$(printf '%s' "${path}" | tr '[:upper:]' '[:lower:]')" in
    *.png | *.jpg | *.jpeg | *.gif | *.webp) ;;
    *)
      echo "::error file=${path}::Only .png, .jpg, .jpeg, .gif and .webp images can be uploaded."
      failures=$((failures + 1))
      continue
      ;;
  esac
  url="https://assets.mirurobotics.com/${path#assets/}"
  code="$(curl --silent --output /dev/null --write-out '%{http_code}' --head "${url}")"
  if [[ "${code}" != 404 ]]; then
    echo "::error file=${path}::${url} is already taken (HTTP ${code}): add the image under a new name."
    failures=$((failures + 1))
  fi
done < <(git diff --name-status --no-renames "${base}...HEAD" -- assets/docs/)

if [[ "${failures}" -gt 0 ]]; then
  exit 1
fi

echo "Images under assets/docs/ are ready to upload."
