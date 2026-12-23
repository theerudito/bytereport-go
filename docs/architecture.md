# Go adapter architecture

```text
Application
    |
    v
pkg/bytereport
    |
    v
internal/ffi
    |
    v
bytereport_ffi (C ABI)
    |
    v
bytereport_engine
```

`pkg/bytereport` is the public Go API. `internal/ffi` is deliberately private so
application code cannot depend on C pointers, native buffer ownership, or the
loading mechanism.

The native library for each platform is embedded in the module (`native/`). On first
use, `internal/ffi` writes it to the user cache, checks its SHA-256 and loads it with
`purego`, without cgo. The Go API never exposes any of this.

The Go module owns its tests and documentation. `scripts/build-native.sh` rebuilds the
libraries from the engine source for local development.
