# Native Dameng support

usql connects to Dameng with the official native Go driver. The pinned driver
is `8.1.5.88`, built on `2026-09-23`, with SVN revision `55227`. The source is
committed in `third_party/dm`, including its original license and version file.
CI does not download the driver.

## Source and platforms

The source came from the [official archive](https://download.dameng.com/eco/adapter/resource/go/go-20260923.zip).
`SOURCE-ORIGIN.txt` records the archive hashes. `SOURCE-MANIFEST.sha256` records
each source file. Git preserves those bytes on every platform.

The vendor supplies Linux and Windows cipher loaders. The Darwin build uses
an unchanged copy of the platform-neutral Go plugin loader under a Darwin
filename. Two byte-length comparisons use an unsigned type to compile on
32-bit ARM. These changes add no database client library.
The native driver is selected
on Linux, Windows and Darwin.

The `dm v0.0.0` requirement selects the local `third_party/dm` module through
`go.mod`. The version placeholder does not describe a public Go module release.
The source manifest and vendor version identify the actual driver.

## GitHub Actions

GitHub Actions checks the vendored source with `scripts/prepare-dameng.sh`.
This command only checks files and hashes. It does not download or rewrite them.
The workflow then checks generated files, builds, tests, lints and packages usql.
The release workflow uses the same source commit on every runner.

The integration jobs use dbmeta's `dbrun` to start and remove test databases.
The Dameng baseline is the official image
`dm8:dm8_20250506_rev270902_x86_rh6_64`. The Kingbase baseline is V8.
The vendor CDN blocks hosted runners outside China, so the fixed Dameng test
image is held in a private draft release for CI. This is separate from the
public application release. The driver itself is part of the source checkout.

Local work changes source files. GitHub Actions performs builds and tests.

## Connections and checks

The accepted schemes are `dm://`, `dameng://` and `dm8://`:

```sh
usql 'dm://USER:PASSWORD@HOST:5236'
```

The connection generator supplies the default port when it is absent and
decodes credentials for the native parser. It rejects query values containing
`&` or `?` when the driver cannot preserve their meaning.

Live tests cover authentication errors, transactions, Unicode CLOBs, binary
BLOBs, NULL and empty values. Large fields survive a complete copy through
SQLite and back. Native dump and restore preserve decimal and floating point
values, identity seeds and increments, routines and triggers. Restored routines
and triggers also pass execution tests.

The commands `\conninfo`, `\errverbose`, `\gset`, `\dt`, `\d`, `\di`,
`\dn`, `\du`, `\dp`, `\l`, `\db` and `\sf` are tested against DM8.
Own-schema metadata works with only `CREATE SESSION` and `PUBLIC` privileges.
All metadata comes from dbmeta.

The native identity functions cannot read some names combining dots and
embedded quotes. Metadata still reads those columns. A native dump refuses an
identity definition whose seed or increment is unknown.
