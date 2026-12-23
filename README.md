# bytereport-go

A Go package for the ByteReport headless engine. It generates PDF, Excel and previews
from `.brp` templates, using the same engine as the CLI and the other frontends. It uses
cgo to call the C ABI of `bytereport-ffi`, which lives in `native/`. Only `internal/ffi`
imports `C`; the public API is plain Go.

## What it does

```go
report, err := bytereport.NewReport(template) // template: bytes of the .brp
if err != nil {
    panic(err)
}
defer report.Close()

if err := report.SetDataJSON(data); err != nil { // data: JSON bytes
    panic(err)
}

pdf, err := report.ExportPDF()
if err != nil {
    panic(err)
}
os.WriteFile("report.pdf", pdf, 0o644)
```

This example, and the ones in the sections below, were compiled and run against the
native library in this repository: they produced a 5611-byte PDF (the same size as the
engine and the CLI with `examples/basic`).

## Install and test

```text
bash scripts/build-native.sh   # builds the library and copies it to native/
go test ./...
```

`build-native.sh` needs a C compiler (MinGW gcc on Windows), because cgo compiles
`internal/ffi`. On Windows, put `native/windows_amd64` on the `PATH` before running
binaries or tests, so `bytereport_ffi.dll` can load:

```powershell
bash scripts/build-native.sh
$env:PATH = "$(Resolve-Path native/windows_amd64);$env:PATH"
go test ./...
```

## Using the module

The module links against the native library at build time and loads it at run time. Download the archive for your platform from the [v0.1.1 release](https://github.com/theerudito/bytereport-go/releases/tag/v0.1.1) and extract it.

| Platform | Archive | Files inside |
|---|---|---|
| Windows amd64 | `bytereport-ffi-windows_amd64.zip` | `bytereport_ffi.dll`, `bytereport_ffi.dll.lib` |
| Linux amd64 | `bytereport-ffi-linux_amd64.tar.gz` | `libbytereport_ffi.so` |
| Linux arm64 | `bytereport-ffi-linux_arm64.tar.gz` | `libbytereport_ffi.so` |
| macOS Intel | `bytereport-ffi-darwin_amd64.tar.gz` | `libbytereport_ffi.dylib` |
| macOS Apple Silicon | `bytereport-ffi-darwin_arm64.tar.gz` | `libbytereport_ffi.dylib` |

Windows (PowerShell):

```powershell
go get github.com/theerudito/bytereport-go@v0.1.1
$env:CGO_LDFLAGS = "-L<folder with bytereport_ffi.dll.lib>"
$env:PATH = "<folder with bytereport_ffi.dll>;$env:PATH"
go build ./...
```

Linux and macOS (bash):

```bash
go get github.com/theerudito/bytereport-go@v0.1.1
export CGO_LDFLAGS="-L<folder with the library>"
export LD_LIBRARY_PATH="<folder with the library>:$LD_LIBRARY_PATH"     # Linux
export DYLD_LIBRARY_PATH="<folder with the library>:$DYLD_LIBRARY_PATH" # macOS
go build ./...
```

`CGO_LDFLAGS` is required because the module cache is read-only and the library is not part of the module. You need a C compiler (MinGW gcc on Windows).

The libraries are built by GitHub Actions on native runners. Only Windows amd64 has been run end to end so far; on Linux and macOS, if the loader cannot find the library, check the `*_LIBRARY_PATH` variable above. On macOS, a library downloaded from the internet may be blocked by Gatekeeper: `xattr -d com.apple.quarantine <file>` removes that flag.

## Without variables

Variables are optional. If the template does not use them, do not load them:

```go
report, err := bytereport.NewReport(template)
if err != nil {
    panic(err)
}
defer report.Close()

if err := report.SetDataJSON(data); err != nil {
    panic(err)
}
pdf, err := report.ExportPDF()
```

## With variables

One at a time (each call returns `error`):

```go
if err := report.SetVariable("region", "North"); err != nil {
    panic(err)
}
if err := report.SetVariable("year", 2026); err != nil {
    panic(err)
}
```

All at once, with a map (any value that can be converted to JSON):

```go
err := report.SetVariables(map[string]any{"region": "North", "year": 2026})
```

Or with a JSON object built elsewhere:

```go
err := report.SetVariablesJSON([]byte(`{"region":"North","year":2026}`))
```

A variable is used in the template as `{name}`. The value is JSON: text, number,
boolean, list or object. Numbers get no automatic formatting (`2026` prints as `2026`).
A value that cannot be converted to JSON, such as `NaN`, returns an error and the
variable is not loaded.

## A root data source

`SetDataJSON` loads the whole document as the root data. Its keys are the bindings. With
the sample template `examples/basic/example.brp`, load `examples/basic/countries.json` as the root data:

```go
data, err := os.ReadFile("examples/basic/countries.json")
if err != nil {
    panic(err)
}
report.SetDataJSON(data)
```

## Several named data sources

Each named source is used in the template as `{name}`:

```go
report.AddDataSource("orders", []byte(`[{"code":"1"}]`))                       // JSON bytes
report.AddDataSourceValue("customers", []map[string]string{{"name": "A"}}) // Go value
```

## Replacing or clearing data

`SetDataJSON` replaces the root data. `ClearData` removes the root data and **all**
named sources. Then load the new data:

```go
report.ClearData()
report.SetDataJSON(newData)
pdf, _ := report.ExportPDF() // prints only the new data
```

Variables are not cleared by `ClearData`.

## Exporting

```go
pdf, err := report.ExportPDF()

xlsx, err := report.ExportExcel()
os.WriteFile("report.xlsx", xlsx, 0o644)
```

Signed PDF (requires building the library with the `signing` feature):

```go
signed, err := report.ExportPDFSigned(pkcs12Bytes, "password")
```

## Preview

```go
preview, err := report.Preview()
for _, page := range preview.Pages {
    // page.Width and page.Height in points
    for _, item := range page.Items {
        // item.Type is "text", "path" or "image"; X, Y in points.
        // For text, X, Y is the baseline point.
        // Clip is the area the item is painted in (nil = the whole page).
    }
}
```

The preview carries no fonts: whoever uses it draws the text with their own fonts.

## One-call render

`bytereport.Render` takes a `Request` with `Report`, `Data` and `Variables` (the last two
are optional and separate) and returns the PDF:

```go
pdf, err := bytereport.Render(bytereport.Request{Report: template, Data: data})
```

This function was checked against its signature and its tests (`render_test.go`); it was
not run in the verification example above.

## Errors

Engine errors come back as `*bytereport.Error` with the engine's message. When a render
fails, no partial bytes are returned.

## Layout

- `pkg/bytereport`: public API (`NewReport`, `Report`, `Render`, `Preview`, `Error`).
- `internal/ffi`: the only package that uses cgo.
- `native/`: the library generated by `scripts/build-native.sh`.
- `examples/basic/`: `example.brp` and `countries.json` (the template reads `{@countries}`).
- `docs/architecture.md`: boundaries between the adapter and the engine.

Runnable examples are the `Example…` functions in `pkg/bytereport/example_test.go`.

## License

MIT License. See [LICENSE](LICENSE). The native library it loads (`bytereport-ffi`) is covered by its own license; see the note below.

Note: this module is MIT, but it loads `bytereport_ffi`, whose license is the Between Bytes Software Non-Commercial License. Its terms apply to that library.
