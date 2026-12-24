# Native libraries

Each platform folder holds the library that its build embeds with `go:embed`. A build
includes only the file for its own GOOS and GOARCH.

- `include/bytereport_ffi/bytereport_ffi.h`: the C header, kept as the ABI reference.
- `windows_amd64/bytereport_ffi.dll`
- `linux_amd64/libbytereport_ffi.so`, `linux_arm64/libbytereport_ffi.so`
- `darwin_amd64/libbytereport_ffi.dylib`, `darwin_arm64/libbytereport_ffi.dylib`

These files are versioned on purpose: `go get` must deliver them. They are copied from the
GitHub Actions build of `bytereport_ffi` (the `native-libs` workflow in the engine repo) and
checked in with the release that uses them. Do not edit them by hand.

The `.gitignore` ignores all other binaries, and keeps these five named exceptions.

## ABI status in this checkout

| Platform | Tracked library ABI |
| --- | --- |
| Linux amd64 | v4 (rebuilt and tested locally) |
| Linux arm64, macOS amd64/arm64, Windows amd64 | v1 (not compatible with the v4 Go adapter) |

The checked-in header describes ABI v4. It does not upgrade the four older
libraries. Rebuild and verify each remaining platform with its own target
toolchain before distributing it; the host build script alone cannot
cross-compile those artifacts.
