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
application code cannot depend on C pointers, native buffer ownership, or cgo
details.

The Go module owns its tests and documentation. `scripts/build-native.sh`
generates the native libraries into `native/`, which the Go API never exposes.
Release binaries for each platform are meant to come from a release pipeline
that is not written yet.
