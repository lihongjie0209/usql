# Local Dameng integration

This integration uses the official native Go driver from the vendor archive.
The tested driver is `8.1.5.88`, built on `2026-09-23`, with SVN revision
`55227`. The module path is `dm`. The vendor provides a source archive rather
than a versioned public Go module.

This is a local feasibility build. Keep the vendor source outside the Git
repositories. The archive's `LICENSE` restricts modification and redistribution
in clauses `3.3(a)` and `3.3(b)`. This work does not publish the driver source or
promise a public release.

## Prepare the source

Use the Go toolchain that `go.mod` names. Install `curl`, `unzip` and
`sha256sum` to download and extract the driver. The following commands use a
new temporary directory and leave its path in `dameng_dir`:

```sh
dameng_dir=$(mktemp -d)
curl --fail --location \
  https://download.dameng.com/eco/adapter/resource/go/go-20260923.zip \
  --output "$dameng_dir/go-20260923.zip"
printf '%s  %s\n' \
  3ec9eb831a5186a8c0db829327d610f5c44fbf8380bcc105e3e119c80ade3e56 \
  "$dameng_dir/go-20260923.zip" | sha256sum --check -
unzip -q "$dameng_dir/go-20260923.zip" -d "$dameng_dir/archive"
printf '%s  %s\n' \
  442373c946ef3eb0eb1740730483a597c70d636a1d7977e309e6b93658e4c94f \
  "$dameng_dir/archive/go/dm-go-driver.zip" | sha256sum --check -
unzip -q "$dameng_dir/archive/go/dm-go-driver.zip" -d "$dameng_dir/source"
dm_driver_dir="$dameng_dir/source/dm"
cat "$dm_driver_dir/VERSION"
```

Use the local `dburl` checkout with the `dm` scheme and the local `dbmeta`
checkout with the Dameng model. These checkouts hold the staged Dameng
changes. This build does not fetch those changes from public module releases.

Set `dburl_dir` and `dbmeta_dir` to the absolute paths of those checkouts.
Then run these commands in the usql checkout that holds the Dameng integration:

```sh
dburl_dir=/absolute/path/to/dburl
dbmeta_dir=/absolute/path/to/dbmeta
go mod edit -require=dm@v0.0.0
go mod edit -replace="dm=$dm_driver_dir"
go mod edit -replace="github.com/xo/dburl=$dburl_dir"
go mod edit -replace="github.com/xo/dbmeta=$dbmeta_dir"
go mod tidy
go run gen.go
go build -tags 'no_drivers dm' -o ./usql-dm .
go test ./drivers/dm
```

The `dm v0.0.0` requirement is a local placeholder. Its `replace` directive
selects the extracted source. Keep all local replacements when reproducing
this build. The build without tags also includes Dameng on supported systems.

## Connect and test

Linux and Windows connections were tested against the official DM8 image
`dm8:dm8_20250506_rev270902_x86_rh6_64`. Its vendor archive is
[dm8_20250506_x86_rh6_rq_single.tar](https://download.dameng.com/eco/dm8/dm8_20250506_x86_rh6_rq_single.tar).
Import that image into Docker before starting it. Start the database only with
the `dbrun` command from the local dbmeta checkout. dbmeta's
`docs/DBRUN.md` describes its ownership and cleanup rules.

From the `test` directory of that dbmeta checkout, run:

```sh
DBMETA_OWNER_NAME=usql go run ./cmd/dbrun start dameng-8
DBMETA_OWNER_NAME=usql go run ./cmd/dbrun dsn --json dameng-8
```

Use the `url` field from that output with usql. The `dsn` field is the raw
form for the native driver and handles escaped credentials differently.
The accepted usql schemes are `dm://`, `dameng://` and `dm8://`.

```sh
./usql-dm 'dm://USER:PASSWORD@HOST:5236'
```

From the usql checkout, set the connection URL to run the live large-field test.
The test creates and drops only its own table. It skips when
`USQL_TEST_URL` is not set:

```sh
export USQL_TEST_URL='dm://USER:PASSWORD@HOST:5236'
go test -count=1 -run TestLiveLobs -v ./drivers/dm
```

Live checks cover connections, authentication errors, native error messages,
and character and binary large fields. The large-field checks include Unicode,
NULL and empty values. Both `LobMode` settings were tested. The commands
`\conninfo`, `\errverbose`, `\gset`, `\dt`, `\d`, `\dn`, `\du`, `\dp` and `\sf`
were tested against DM8. Describe commands read the model in dbmeta.

Live checks also cover transaction commit and rollback, native dump and restore,
large-field copies through SQLite, and exports to DuckDB. Native dump tests
preserve identity seeds and increments, floating point values, routines and
triggers. A restored function, procedure and trigger also passed execution tests.

The connection generator supplies the driver's default port when it is absent.
It decodes escaped credentials for the native parser. It rejects query values
with `&` or `?` delimiters that the native parser cannot represent without
changing their meaning.

The native identity functions cannot read some names that combine dots and
embedded quotes. Metadata still reads those columns. A native dump refuses an
identity definition whose seed or increment is unknown.

The integration permits the vendor's Linux and Windows source implementations.
The vendor archive has no Darwin security implementation, so this native driver
is excluded on macOS. Its Linux security package imports Go's `plugin` package.
This local test does not establish support for every release platform.
