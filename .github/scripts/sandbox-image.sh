image_digest() {
  local image=$1
  local manifest platforms platform

  manifest=$(docker buildx imagetools inspect "$image" --format '{{json .Manifest}}') || return 1
  platforms=$(jq -r '.manifests[].platform | "\(.os)/\(.architecture)"' <<< "$manifest") || return 1

  for platform in linux/amd64 linux/arm64; do
    if ! grep -Fxq "$platform" <<< "$platforms"; then
      echo "$image is missing the $platform build" >&2
      return 1
    fi
  done

  jq -er '.digest' <<< "$manifest"
}
