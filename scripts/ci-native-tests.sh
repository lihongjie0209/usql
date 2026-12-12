#!/usr/bin/env bash
# Run the native database tests with binaries built by GitHub Actions.
set -euo pipefail

repo=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
bin_dir=${NATIVE_TEST_BIN_DIR:-"$repo/.ci/bin"}
meta_dir=${NATIVE_DBMETA_TEST_DIR:-"$repo/.ci/dbmeta/test"}
results=${NATIVE_TEST_RESULTS_DIR:-"$repo/.ci/native-results"}

usql=$(realpath "${USQL_BINARY:-$bin_dir/usql}")
dbrun=$(realpath "${DBRUN_BINARY:-$bin_dir/dbrun}")
drivers_test=$(realpath "${USQL_DRIVERS_TEST_BINARY:-$bin_dir/drivers.test}")
dm_test=$(realpath "${USQL_DM_TEST_BINARY:-$bin_dir/dm.test}")
meta_test=$(realpath "${DBMETA_TEST_BINARY:-$bin_dir/dbmeta.test}")
for binary in "$usql" "$dbrun" "$drivers_test" "$dm_test" "$meta_test"; do
  test -f "$binary"
  chmod +x "$binary"
done
test -d "$meta_dir"
mkdir -p "$results"

# Use the engine that loads the pinned test images.
export DBMETA_RUNNER=docker
export DBMETA_OWNER_NAME=${DBMETA_OWNER_NAME:-"usql-native-${GITHUB_RUN_ID:-$$}-${GITHUB_RUN_ATTEMPT:-1}"}
work=$(mktemp -d "${RUNNER_TEMP:-${TMPDIR:-/tmp}}/usql-native-ci.XXXXXX")
mkdir -p "$work/bin"
ln -s "$usql" "$work/bin/usql"
export PATH="$work/bin:$PATH"
started=()
cleanup() {
  cleanup_exit=$?
  trap - EXIT
  for server in "${started[@]}"; do
    "$dbrun" remove "$server" || cleanup_exit=1
  done
  rm -rf "$work"
  exit "$cleanup_exit"
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

read -r -a servers <<< "${NATIVE_SERVERS:-dameng-8 kingbase-8}"
if [ "${#servers[@]}" -eq 0 ]; then
  echo 'NATIVE_SERVERS names no test server.' >&2
  exit 1
fi
for server in "${servers[@]}"; do
  case "$server" in
    dameng-8|kingbase-8) ;;
    *) echo "Unsupported native test server: $server" >&2; exit 1 ;;
  esac
done

"$usql" --version
for server in "${servers[@]}"; do
  started+=("$server")
  "$dbrun" start "$server"
  "$dbrun" fixture examples "$server"
  connections=$("$dbrun" dsn --json "$server")
  url=$(jq -er '.[0].url' <<< "$connections")
  dsn=$(jq -er '.[0].dsn' <<< "$connections")
  if [ "${GITHUB_ACTIONS:-}" = true ]; then
    printf '::add-mask::%s\n' "$url" "$dsn"
  fi

  (
    cd "$repo/drivers"
    USQL_TEST_URL="$url" USQL_TEST_NAME="$server" \
      "$drivers_test" -test.v -test.timeout=15m \
      -test.run='^(TestConnect|TestDescribe|TestCopy|TestCopyValues)$'
  ) 2>&1 | tee "$results/$server-usql.log"

  case "$server" in
    dameng-8)
      user_dsn=$(jq -er 'first(.[0].principals[] | select(.role == "user") | .dsn)' <<< "$connections")
      if [ "${GITHUB_ACTIONS:-}" = true ]; then
        printf '::add-mask::%s\n' "$user_dsn"
      fi
      separator='?'
      if [[ "$url" == *\?* ]]; then
        separator='&'
      fi
      for lob_mode in 1 2; do
        USQL_TEST_URL="${url}${separator}LobMode=$lob_mode" \
          "$dm_test" -test.v -test.timeout=10m -test.run='^TestLiveLobs$' \
          2>&1 | tee "$results/$server-lobs-$lob_mode.log"
      done
      # Catalog tests clean up their metadata fixture after the run.
      if [ "${NATIVE_METADATA_FIXTURE_READY:-0}" = 1 ]; then
        "$usql" "$url" -X -w -c '\sf DBMETA_FIXTURE.SHOUT' \
          2>&1 | tee "$results/$server-source.log"
      fi
      (
        cd "$meta_dir"
        DBMETA_DM="$dsn" DBMETA_DM_USER="$user_dsn" \
          "$meta_test" -test.v -test.timeout=20m -test.run='^TestDameng'
      ) 2>&1 | tee "$results/$server-dbmeta.log"
      ;;
    kingbase-8)
      (
        cd "$meta_dir"
        DBMETA_KINGBASE="$dsn" "$meta_test" -test.v -test.timeout=20m \
          -test.run='^TestKingbase'
      ) 2>&1 | tee "$results/$server-dbmeta.log"
      ;;
  esac
done
