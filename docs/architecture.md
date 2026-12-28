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

- **`pkg/bytereport`** owns the Go types (`ByteReport`, `Source`, `FileSource`, `SignatureComponent`,
  `SignatureComponentBase64`, `Layout`, `Error`). It encodes
  values as JSON, reads and writes files on the Go host, and never touches C pointers.
- **`internal/ffi`** owns the native calls. `load.go` writes the embedded library to the user
  cache, checks its SHA-256 and loads it. `bindings.go` resolves each symbol by name and checks the
  ABI version. `ffi.go` turns Go slices into the pointer and length pairs the ABI expects;
  `signature.go` holds the signature item passed to the native array. `call_unix.go` opens the
  library with `dlopen` through cgo on Linux and macOS (`call_unix_nocgo.go` reports that cgo is
  needed); `call_windows.go` uses `LoadLibrary` without cgo.
- **The native library** exposes a handle (`ByteReportReport`) and functions that take bytes.
- The signature component and licence functions are additive in ABI v5 and are bound as
  optional symbols: a v5 library without them still loads, and only those methods return an
  error. `SetSignatureComponentFrom*` builds the native `ByteReportSignatureComponent` array in Go
  memory and pins it (`runtime.Pinner`) for the duration of the call. There is no separate signed
  export: `ExportToPDF` and `ExportToExcel` sign the components set (the workbook with one OOXML
  package signature per printed listed component).

- `bytereport_report_layout_json` is additive in ABI v5 too and bound as an optional symbol.
  `LayoutJSON` copies the native JSON buffer into Go memory and frees it; `Layout` decodes it
  with `encoding/json` (`LayoutOp` reads the `kind` field and fills the matching typed value).

## Lifecycle

`NewByteReport()` creates an empty native handle. `LoadReport` validates the template in the native
library and replaces it only on success. `Close` frees the handle; a finalizer frees it too if the
caller forgets.

Files never cross the boundary: `LoadReportFile` and `SetDataSourceFromFile` read the file in Go,
then pass the bytes down.

## Errors

Each native call returns a status code. On failure the message is read with
`bytereport_last_error_message` on the same thread and returned as a Go `error`.
