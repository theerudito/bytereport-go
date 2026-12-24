# Architecture

The Go module has three layers. Each one knows only the layer below it.

```
pkg/bytereport      public API: NewByteReport, LoadReport, SetVariable, ExportToPDF() ([]byte, error), ...
    |
internal/ffi        loads the native library, binds its functions, converts Go values to bytes
    |
native library      bytereport_ffi (C ABI, version 5), embedded per platform
    |
bytereport_engine   headless engine: accepts bytes only
```

## Layers

- **`pkg/bytereport`** owns the Go types (`ByteReport`, `Source`, `FileSource`, `Error`). It encodes
  values as JSON, reads and writes files on the Go host, and never touches C pointers.
- **`internal/ffi`** owns the native calls. `load.go` writes the embedded library to the user
  cache, checks its SHA-256 and loads it. `bindings.go` resolves each symbol by name and checks the
  ABI version. `ffi.go` turns Go slices into the pointer and length pairs the ABI expects.
- **The native library** exposes a handle (`ByteReportReport`) and functions that take bytes.

## Lifecycle

`NewByteReport()` creates an empty native handle. `LoadReport` validates the template in the native
library and replaces it only on success. `Close` frees the handle; a finalizer frees it too if the
caller forgets.

Files never cross the boundary: `LoadReportFile` and `SetDataSourceFromFile` read the file in Go,
then pass the bytes down.

## Errors

Each native call returns a status code. On failure the message is read with
`bytereport_last_error_message` on the same thread and returned as a Go `error`.
