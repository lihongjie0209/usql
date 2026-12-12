#!/usr/bin/env bash
# Load the pinned database images used by native integration tests.
set -euo pipefail

test_repo=${GH_REPO:-${GITHUB_REPOSITORY:-lihongjie0209/usql}}
image_sha=c7476682338b0e00d3a6fd556934f1b570750b9a66a8420aac9277009c7826ed
kingbase_image=lihongjie0209/kingbase:v8@sha256:9f713f8ec943be81bd4dbb321e2158b0ba24e67cd95f2c2864225c37c2ce8d9e
image_file=$(mktemp "${RUNNER_TEMP:-/tmp}/dm8-native.XXXXXX.tar")
trap 'rm -f "$image_file"' EXIT

# The vendor CDN rejects hosted runners outside China. The draft keeps the
# exact test image private while making the build independent of that CDN.
release=$(gh api "repos/$test_repo/releases/tags/native-ci-inputs")
test "$(jq -r .draft <<< "$release")" = true
asset=$(jq -er '.assets[] | select(.name == "dameng-official-image.tar") | .id' <<< "$release")
gh api -H 'Accept: application/octet-stream' \
  "repos/$test_repo/releases/assets/$asset" > "$image_file"
printf '%s  %s\n' "$image_sha" "$image_file" | sha256sum --check -
docker load --input "$image_file"
docker pull "$kingbase_image"
