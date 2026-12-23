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
