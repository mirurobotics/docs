#!/usr/bin/env bash
set -euo pipefail

# Resolve the repo root relative to this script so it works from any cwd.
script_dir="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
repo_root="$(cd -- "${script_dir}/.." && pwd)"

usage() {
  cat <<USAGE
Usage: $(basename "$0") [checkout]

Upload the images under <checkout>/assets/docs/ to the R2 bucket behind
https://assets.mirurobotics.com, at the same path: assets/docs/x.png is
served at https://assets.mirurobotics.com/docs/x.png.

An image is published once it is uploaded from main, and published images
are never overwritten: one already in the bucket with the same content is
skipped, and one with different content fails the run. Images uploaded
from a pull request stay replaceable, by later pushes to that pull request
or by a merge, but not by other pull requests, so a screenshot can change during review. Images that
were in the bucket before this script count as published. Symlinks are
ignored.

Arguments:
  checkout  Root of the checkout to read images from. Default: this repo.

Environment:
  R2_ACCOUNT_ID          Cloudflare account that owns the bucket.
  R2_BUCKET              Bucket name.
  AWS_ACCESS_KEY_ID      R2 API token access key ID.
  AWS_SECRET_ACCESS_KEY  R2 API token secret access key.
  UPLOADED_BY            main, or pr-<number> for a pull request.
USAGE
}

if [[ "${1:-}" == "-h" || "${1:-}" == "--help" ]]; then
  usage
  exit 0
fi

checkout="$(cd -- "${1:-${repo_root}}" && pwd)"
assets_root="${checkout}/assets"
images_root="${assets_root}/docs"

: "${R2_ACCOUNT_ID:?R2_ACCOUNT_ID is required}"
: "${R2_BUCKET:?R2_BUCKET is required}"
: "${AWS_ACCESS_KEY_ID:?AWS_ACCESS_KEY_ID is required}"
: "${AWS_SECRET_ACCESS_KEY:?AWS_SECRET_ACCESS_KEY is required}"
if [[ ! "${UPLOADED_BY:-}" =~ ^(main|pr-[0-9]+)$ ]]; then
  echo "UPLOADED_BY must be main or pr-<number>" >&2
  exit 1
fi
export AWS_DEFAULT_REGION=auto

endpoint="https://${R2_ACCOUNT_ID}.r2.cloudflarestorage.com"

r2() {
  aws s3api --endpoint-url "${endpoint}" "$@"
}

content_type() {
  case "$(printf '%s' "$1" | tr '[:upper:]' '[:lower:]')" in
    *.png) echo "image/png" ;;
    *.jpg | *.jpeg) echo "image/jpeg" ;;
    *.gif) echo "image/gif" ;;
    *.webp) echo "image/webp" ;;
    *) return 1 ;;
  esac
}

if [[ ! -d "${images_root}" ]]; then
  echo "No images under assets/docs/."
  exit 0
fi

uploaded=0
skipped=0
conflicts=0

while IFS= read -r -d '' file; do
  key="${file#"${assets_root}/"}"

  if ! type="$(content_type "${file}")"; then
    echo "::error file=assets/${key}::Only .png, .jpg, .jpeg, .gif and .webp images can be uploaded."
    exit 1
  fi

  md5="$(openssl dgst -md5 -r "${file}" | cut -d' ' -f1)"

  if head="$(r2 head-object --bucket "${R2_BUCKET}" --key "${key}" \
    --query '[ETag, Metadata."uploaded-by"]' --output text 2>/dev/null)"; then
    etag="$(printf '%s' "${head}" | cut -f1)"
    existing_by="$(printf '%s' "${head}" | cut -f2)"
    same=false
    if [[ "${etag//\"/}" == "${md5}" ]]; then
      same=true
    fi
    if [[ "${existing_by}" != pr-* ]]; then
      if [[ "${same}" == true ]]; then
        skipped=$((skipped + 1))
        continue
      fi
      echo "::error file=assets/${key}::${key} is already published with different content. Published images are never overwritten: add the new image under a new name."
      conflicts=$((conflicts + 1))
      continue
    fi
    if [[ "${UPLOADED_BY}" != "main" && "${UPLOADED_BY}" != "${existing_by}" ]]; then
      echo "::error file=assets/${key}::${key} was uploaded by another pull request (${existing_by}): add this image under a new name."
      conflicts=$((conflicts + 1))
      continue
    fi
    if [[ "${UPLOADED_BY}" != "main" && "${same}" == true ]]; then
      skipped=$((skipped + 1))
      continue
    fi
    r2 put-object --bucket "${R2_BUCKET}" --key "${key}" --body "${file}" \
      --content-type "${type}" --metadata "uploaded-by=${UPLOADED_BY}" \
      --if-match "${etag}" >/dev/null
  else
    r2 put-object --bucket "${R2_BUCKET}" --key "${key}" --body "${file}" \
      --content-type "${type}" --metadata "uploaded-by=${UPLOADED_BY}" \
      --if-none-match '*' >/dev/null
  fi
  echo "Uploaded https://assets.mirurobotics.com/${key}"
  uploaded=$((uploaded + 1))
done < <(find "${images_root}" -type f ! -name '.*' -print0 | sort -z)

if [[ -n "${GITHUB_STEP_SUMMARY:-}" ]]; then
  {
    echo "### Upload images"
    echo ""
    echo "- **Uploaded:** ${uploaded}"
    echo "- **Already published:** ${skipped}"
    echo "- **Conflicts:** ${conflicts}"
  } >> "${GITHUB_STEP_SUMMARY}"
fi

echo "Uploaded ${uploaded}, already published ${skipped}, conflicts ${conflicts}."

if [[ "${conflicts}" -gt 0 ]]; then
  exit 1
fi
