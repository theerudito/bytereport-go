# bytereport-go

A Go package for the ByteReport headless engine. It generates PDF and Excel files from `.brp`
templates, using the same engine as the CLI and the other frontends. The native library is
embedded in the module and loaded at run time, so no C compiler and no environment variables are
needed.

## API

The same functions exist in every ByteReport frontend. Go uses PascalCase:

| Function | Purpose |
| --- | --- |
| `NewReport()` | Creates an instance. Load a template before exporting. |
| `LoadReport(template []byte)` | Loads `.brp` bytes. A failed load keeps the previous template. |
| `LoadReportFile(path)` | Loads a `.brp` file from the Go host. |
| `Close()` | Releases the instance. Safe to call more than once. |
| `ClearData()` | Removes every data source (root and named). |
| `ClearVariables()` | Removes every variable. |
| `SetVariable(name, value)` | Sets one variable (JSON value). |
| `SetVariables(map[string]any)` | Sets several variables from one map. |
| `SetDataJSON(document)` | Sets the root data: its keys are the bindings (`{@countries}`). |
| `SetDataSourceFromJSON(name, data)` | Sets one named source from JSON bytes in memory. |
| `SetDataSourcesFromJSON(sources ...Source)` | Sets several named sources from memory. The whole batch is validated first. |
| `SetDataSourceFromFile(name, path)` | Sets one named source from a JSON file. |
| `SetDataSourcesFromFile(sources ...FileSource)` | Sets several named sources from JSON files. |
| `ExportToPDF(path)` | Writes the PDF to a path. |
| `ExportToExcel(path)` | Writes the `.xlsx` workbook to a path. |
| `ABIVersion()` | Returns the native ABI version. |

`Source` is `{Name string; JSON []byte}`. `FileSource` is `{Name string; Path string}`. Go has no
alternating arguments, so several sources are passed as one value each.

## Example

```go
report := bytereport.NewReport()
defer report.Close()

if err := report.LoadReportFile("Informe.brp"); err != nil {
    panic(err)
}
if err := report.SetDataSourceFromFile("clientes", "clientes.json"); err != nil {
    panic(err)
}
if err := report.SetVariables(map[string]any{"region": "Norte", "year": 2026}); err != nil {
    panic(err)
}
if err := report.ExportToPDF("report.pdf"); err != nil {
    panic(err)
}
```

## Install and test

```text
go get github.com/theerudito/bytereport-go/pkg/bytereport@latest
go test ./...
```

The native library for each platform is embedded with `go:embed`. On first use it is written to the
user cache (`os.UserCacheDir()/bytereport-go/<hash>/`), checked by its SHA-256, and loaded from
there.

## Errors

Every method that can fail returns an `error` (`*bytereport.Error`) with the engine's message.
A failed load or batch leaves the previous state unchanged.

## Layout

- `pkg/bytereport`: public API.
- `internal/ffi`: loads the native library and calls its functions. The only package that
  knows the C ABI.
- `native/`: the native library for each platform, embedded with `go:embed`.
- `examples/basic/`: `example.brp` and `countries.json` (the template reads `{@countries}`).
- `docs/architecture.md`: boundaries between the adapter and the engine.

## License

MIT License. See [LICENSE](LICENSE). The native library it loads (`bytereport-ffi`) is covered by
its own license; see `native/LICENSE-ENGINE.txt`.
