#!/usr/bin/env bash

set -euo pipefail

# Prepare the official source outside Git. The archive hashes pin the vendor
# release, and the manifest also checks the added Darwin file and source record.
root=$(cd -P "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
source_url=https://download.dameng.com/eco/adapter/resource/go/go-20260923.zip
archive_sha=3ec9eb831a5186a8c0db829327d610f5c44fbf8380bcc105e3e119c80ade3e56
driver_sha=442373c946ef3eb0eb1740730483a597c70d636a1d7977e309e6b93658e4c94f
manifest_sha=d04003c802f4b9bca1474618beb127ee54034a91d8ed984825631ddc4d75af07
source_dir="$root/.drivers/dm"
stage=
locked=false

fail() {
  printf 'error: %s\n' "$*" >&2
  exit 1
}

if command -v sha256sum >/dev/null 2>&1; then
  hash_command=(sha256sum)
elif command -v shasum >/dev/null 2>&1; then
  hash_command=(shasum -a 256)
else
  fail 'install sha256sum or shasum before preparing the Dameng driver'
fi

hash_file() {
  "${hash_command[@]}" "$1" | awk '{print $1}'
}

hash_stream() {
  "${hash_command[@]}" | awk '{print $1}'
}

check_hash() {
  [[ "$(hash_file "$1")" == "$2" ]] || fail "SHA256 does not match for $1"
}

manifest() {
  (
    cd "$1"
    if [[ -n "$(find . -type l -print)" ]]; then
      fail 'the Dameng source contains a symbolic link'
    fi
    find . -type f ! -name SOURCE-MANIFEST.sha256 -print | LC_ALL=C sort |
      while IFS= read -r file; do
        printf '%s  %s\n' "$(hash_file "$file")" "${file#./}"
      done
  )
}

check_source() {
  [[ -d "$1" && ! -L "$1" && -f "$1/SOURCE-MANIFEST.sha256" ]] ||
    fail "the existing Dameng path is not a prepared source directory: $1"
  check_hash "$1/SOURCE-MANIFEST.sha256" "$manifest_sha"
  [[ "$(manifest "$1" | hash_stream)" == "$manifest_sha" ]] ||
    fail "the Dameng source differs from the pinned manifest: $1"
}

cleanup() {
  if [[ -n "$stage" ]]; then
    rm -rf "$stage"
  fi
  if [[ "$locked" == true ]]; then
    rmdir "$root/.drivers/.prepare-dameng.lock"
  fi
}
trap cleanup EXIT

[[ ! -L "$root/.drivers" ]] || fail 'the .drivers directory must not be a symbolic link'
mkdir -p "$root/.drivers"
mkdir "$root/.drivers/.prepare-dameng.lock" 2>/dev/null ||
  fail 'another Dameng preparation owns .drivers/.prepare-dameng.lock'
locked=true

if [[ -e "$source_dir" || -L "$source_dir" ]]; then
  check_source "$source_dir"
  printf 'Dameng driver 8.1.5.88 is ready at %s\n' "$source_dir"
  exit 0
fi

for command in curl unzip; do
  command -v "$command" >/dev/null 2>&1 || fail "install $command before preparing the Dameng driver"
done
stage=$(mktemp -d "$root/.drivers/.prepare-dameng.XXXXXX")
curl --fail --location --silent --show-error --retry 3 --connect-timeout 30 \
  --max-time 900 --output "$stage/vendor.zip" "$source_url"
check_hash "$stage/vendor.zip" "$archive_sha"
unzip -p "$stage/vendor.zip" go/dm-go-driver.zip > "$stage/driver.zip"
check_hash "$stage/driver.zip" "$driver_sha"
unzip -q "$stage/driver.zip" -d "$stage/source"
prepared="$stage/source/dm"
[[ -f "$prepared/LICENSE" && -f "$prepared/VERSION" && -f "$prepared/go.mod" ]] ||
  fail 'the official driver archive lacks its license, version or module file'

# This file uses only Go plugin APIs. Its contents stay unchanged. The new
# filename lets Go select the same implementation on Darwin.
[[ ! -e "$prepared/security/zzg_darwin.go" ]] || fail 'the archive already contains a Darwin cipher file'
cp "$prepared/security/zzg_linux.go" "$prepared/security/zzg_darwin.go"
cat > "$prepared/SOURCE-ORIGIN.txt" <<'ORIGIN'
Source: https://download.dameng.com/eco/adapter/resource/go/go-20260923.zip
Archive-SHA256: 3ec9eb831a5186a8c0db829327d610f5c44fbf8380bcc105e3e119c80ade3e56
Driver-Archive-SHA256: 442373c946ef3eb0eb1740730483a597c70d636a1d7977e309e6b93658e4c94f
Module: dm
Version: 8.1.5.88
Build-Date: 2026.09.23
Revision: 55227
Darwin: security/zzg_darwin.go is an unchanged copy of security/zzg_linux.go.
ORIGIN
manifest "$prepared" > "$prepared/SOURCE-MANIFEST.sha256"
check_source "$prepared"
mv "$prepared" "$source_dir"
printf 'Dameng driver 8.1.5.88 is ready at %s\n' "$source_dir"
