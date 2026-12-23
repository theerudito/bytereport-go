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
go get github.com/theerudito/bytereport-go/pkg/bytereport@latest
```

The native library for each platform is embedded in the module with `go:embed`. Nothing
else is needed: no C compiler, no `PATH`, no environment variables. On first use, the
library is written to the user cache (`os.UserCacheDir()/bytereport-go/<hash>/`), checked
by its SHA-256, and loaded from there. Later runs reuse the same file.

To run the tests from a checkout:

```text
go test ./...
```

`scripts/build-native.sh` is only needed to rebuild the libraries from the engine source.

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
- `internal/ffi`: loads the native library with `purego`; no cgo.
- `native/`: the native library for each platform, embedded with `go:embed`.
- `examples/basic/`: `example.brp` and `countries.json` (the template reads `{@countries}`).
- `docs/architecture.md`: boundaries between the adapter and the engine.

Runnable examples are the `Example…` functions in `pkg/bytereport/example_test.go`.

## License

MIT License. See [LICENSE](LICENSE). The native library it loads (`bytereport-ffi`) is covered by its own license; see the note below.

Note: this module is MIT, but it loads `bytereport_ffi`, whose license is the Between Bytes Software Non-Commercial License. Its terms apply to that library.
