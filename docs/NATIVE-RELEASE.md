# Native database releases

The `Native database release` workflow builds and publishes the fork release.
It includes the official native KingbaseES and Dameng drivers in the default
build. The Dameng SDK lives in `third_party/dm`. Its preparation script checks
the recorded source manifest without downloading or changing the SDK.

Start the workflow on the branch that holds the release workflow. Set
`release_tag` to a stable tag such as `v1.0.0`. Set `source_ref` to the commit
that the packages must contain. An empty `source_ref` selects the workflow
commit. The source job resolves it once, and every build checks out that SHA.
If the tag exists, it must point at that commit.

For example, dispatch the workflow through GitHub Actions:

```sh
gh workflow run native-release.yml --ref main \
  -f release_tag=v1.0.0 -f source_ref=COMMIT_SHA
```

The archive matrix follows the repository release platforms:

| Platform | Archives |
| --- | --- |
| Linux amd64 | Normal and static |
| Linux arm64 | Normal and static |
| Linux arm | Normal |
| macOS amd64 | Normal |
| macOS arm64 | Normal |
| macOS Universal | Both macOS architectures in one executable |
| Windows amd64 | Normal ZIP |

Every platform job checks the Go build information for both native drivers
and the source SHA. It then executes `\drivers` and requires both registrations.
The Linux arm job runs the executable through QEMU. Each native macOS runner
executes its own architecture. The Universal job joins those binaries with
`lipo`, checks both slices and executes the result on the Intel runner.

The workflow calls `native-ci.yml` with the resolved source SHA. That workflow
checks the default build and the Dameng build in isolation, then tests both
native databases. The release smoke job downloads the built Linux amd64
normal and static archives. It runs `scripts/ci-native-tests.sh` with each
release executable. The database images come from
`scripts/load-native-test-images.sh`, which checks their pinned source hashes.
Only dbrun starts or removes the databases.

The image loader reads the private draft that holds the test image. GitHub
requires a token with write access to repository contents to read that draft.
The validation, smoke and publication jobs receive that permission.

Live database checks run on Linux amd64. The remaining platforms execute the
binaries and check driver registration. The macOS builds use the Darwin
compatibility file recorded in the vendored SDK source manifest.

Publication requires validation, every platform build and both release smoke
runs to succeed. The publisher creates a draft, uploads the packages, build
information, registration output and SDK provenance, then writes `SHA256SUMS`.
It compares each uploaded digest with the local artifact before publishing a
stable release and marking it latest. Each archive also holds the SDK license,
source record and source manifest beside the manual pages.

A failed upload leaves a draft. Rerun against the same source SHA to finish
it. The publisher can replace files while that release remains a draft. It
refuses to replace a public release or move an existing tag to another commit.
For a change after publication, choose a new version.
