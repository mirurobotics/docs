assets_url="https://assets.mirurobotics.com"

image_content_type() {
  case "$(printf '%s' "$1" | tr '[:upper:]' '[:lower:]')" in
    *.png) echo "image/png" ;;
    *.jpg | *.jpeg) echo "image/jpeg" ;;
    *.gif) echo "image/gif" ;;
    *.webp) echo "image/webp" ;;
    *) return 1 ;;
  esac
}

changed_image_keys() {
  local range="$1"
  local pattern="${assets_url//./\\.}/docs/[^][:space:]\"'()<>]+"
  {
    git diff --name-only --diff-filter=AM -z "${range}" -- docs/ \
      | xargs -0 -r grep -ohE "${pattern}" || [[ $? -eq 123 ]]
  } | sed "s#^${assets_url}/##" | sort -u
}

branch_images() {
  git ls-tree -r --name-only "$1" -- docs/
}
