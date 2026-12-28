# Native libraries

Each platform folder holds the library that its build embeds with `go:embed`. A build
includes only the file for its own GOOS and GOARCH.

- `include/bytereport_ffi/bytereport_ffi.h`: the C header, kept as the ABI reference.
- `windows_amd64/bytereport_ffi.dll`
- `linux_amd64/libbytereport_ffi.so`, `linux_arm64/libbytereport_ffi.so`
- `darwin_amd64/libbytereport_ffi.dylib`, `darwin_arm64/libbytereport_ffi.dylib`

These files are versioned on purpose: `go get` must deliver them. They are built from
`bytereport_ffi`, either per platform with `scripts/build-native.sh` (with `signing`) or by
the `native-libs` GitHub Actions workflow (`.github/workflows/native-libs.yml` at the
repository root, also with `signing`), and checked in with the release that uses them. Do not edit them by hand.

The `.gitignore` ignores all other binaries, and keeps these five named exceptions.

## ABI status in this checkout

| Platform | Tracked library ABI |
| --- | --- |
| Linux amd64, Linux arm64, macOS amd64/arm64, Windows amd64 | v5 with `signing`: signature component, licence and layout JSON functions, signed PDF and Excel exports (built by the `native-libs` CI workflow, run 51873244430, commit 2555922; Linux amd64 also tested locally) |

The checked-in header describes ABI v5, and every tracked library implements it. To refresh
them, run the `native-libs` workflow (`gh workflow run native-libs.yml`) and copy each artifact
into `native/<platform>/`; the host build script alone cannot cross-compile the other
platforms. `scripts/build-native.sh` builds `bytereport_ffi`
with the `signing` feature.
