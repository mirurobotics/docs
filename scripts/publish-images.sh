#!/usr/bin/env bash
set -euo pipefail

script_dir="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
repo_root="$(cd -- "${script_dir}/.." && pwd)"
source "${script_dir}/lib/images.sh"

usage() {
  cat <<USAGE
Usage: $(basename "$0") <range> [images]

Publish the images that pages changed between <before> and <after> use:
upload each one not yet in the R2 bucket behind ${assets_url} from the
merged PR's images branch, fetched as the ref [images]. Published images
are never overwritten.

Environment:
  R2_ACCOUNT_ID          Cloudflare account that owns the bucket.
  R2_BUCKET              Bucket behind ${assets_url}.
  AWS_ACCESS_KEY_ID      R2 API token access key ID.
  AWS_SECRET_ACCESS_KEY  R2 API token secret access key.
USAGE
}

if [[ "${1:-}" == "-h" || "${1:-}" == "--help" || $# -lt 1 || $# -gt 2 ]]; then
  usage
  exit 0
fi

range="$1"
images="${2:-}"

: "${R2_ACCOUNT_ID:?R2_ACCOUNT_ID is required}"
: "${R2_BUCKET:?R2_BUCKET is required}"
: "${AWS_ACCESS_KEY_ID:?AWS_ACCESS_KEY_ID is required}"
: "${AWS_SECRET_ACCESS_KEY:?AWS_SECRET_ACCESS_KEY is required}"
export AWS_DEFAULT_REGION=auto

r2() {
  aws s3api --endpoint-url "https://${R2_ACCOUNT_ID}.r2.cloudflarestorage.com" "$@"
}

cd "${repo_root}"

tmp="$(mktemp -d)"
trap 'rm -rf "${tmp}"' EXIT

published=0
failures=0

while IFS= read -r key; do
  if etag="$(r2 head-object --bucket "${R2_BUCKET}" --key "${key}" \
    --query ETag --output text 2> /dev/null)"; then
    if [[ -n "${images}" ]] && git show "${images}:${key}" > "${tmp}/image" 2> /dev/null \
      && [[ "$(openssl dgst -md5 -r "${tmp}/image" | cut -d' ' -f1)" != "${etag//\"/}" ]]; then
      echo "::error::${assets_url}/${key} is already published and is never overwritten: the image on the images branch was not published."
      failures=$((failures + 1))
    fi
    continue
  fi
  if ! type="$(image_content_type "${key}")"; then
    echo "::error::${key}: only .png, .jpg, .jpeg, .gif and .webp images can be published."
    failures=$((failures + 1))
    continue
  fi
  if [[ -z "${images}" ]] || ! git show "${images}:${key}" > "${tmp}/image" 2> /dev/null; then
    echo "::error::${assets_url}/${key} is neither published nor on the images branch."
    failures=$((failures + 1))
    continue
  fi
  r2 put-object --bucket "${R2_BUCKET}" --key "${key}" --body "${tmp}/image" \
    --content-type "${type}" --if-none-match '*' > /dev/null
  echo "Published ${assets_url}/${key}"
  published=$((published + 1))
done < <(changed_image_keys "${range}")

echo "Published ${published} images, ${failures} failed."

if [[ "${failures}" -gt 0 ]]; then
  exit 1
fi
