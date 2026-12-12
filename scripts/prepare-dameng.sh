#!/usr/bin/env bash

set -euo pipefail

# Check the vendored official source without downloading or changing files.
root=$(cd -P "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
source_dir="$root/third_party/dm"
manifest_sha=d8915f0c67d37d0263cfad26f6671a396a92d2963c51d9ba5b7988c7b1afb886

fail() {
  printf 'error: %s\n' "$*" >&2
  exit 1
}

if [[ ! -d "$source_dir" && -d "$root/../third_party/dm" ]]; then
  source_dir="$root/../third_party/dm"
fi
[[ -d "$source_dir" && ! -L "$source_dir" ]] ||
  fail "the vendored Dameng source directory is missing: $source_dir"
for file in LICENSE VERSION go.mod security/zzg_darwin.go SOURCE-ORIGIN.txt SOURCE-MANIFEST.sha256; do
  [[ -f "$source_dir/$file" ]] || fail "the vendored Dameng source lacks $file"
done
[[ -z "$(find "$source_dir" -type l -print)" ]] ||
  fail 'the vendored Dameng source contains a symbolic link'

if command -v sha256sum >/dev/null 2>&1; then
  hash_command=(sha256sum)
elif command -v shasum >/dev/null 2>&1; then
  hash_command=(shasum -a 256)
else
  fail 'install sha256sum or shasum before checking the Dameng driver'
fi

hash_file() {
  "${hash_command[@]}" "$1" | awk '{print $1}'
}

[[ "$(hash_file "$source_dir/SOURCE-MANIFEST.sha256")" == "$manifest_sha" ]] ||
  fail 'the vendored Dameng source manifest differs from the pinned manifest'
actual=$(
  cd "$source_dir"
  find . -type f ! -name SOURCE-MANIFEST.sha256 -print | LC_ALL=C sort |
    while IFS= read -r file; do
      printf '%s  %s\n' "$(hash_file "$file")" "${file#./}"
    done |
    "${hash_command[@]}" | awk '{print $1}'
)
[[ "$actual" == "$manifest_sha" ]] ||
  fail 'the vendored Dameng source differs from the pinned manifest'
printf 'Dameng driver 8.1.5.88 matches its source manifest.\n'
