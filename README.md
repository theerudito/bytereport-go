# bytereport-go

A Go package for the ByteReport headless engine. It generates PDF and Excel files from `.brp`
templates, using the same engine as the CLI and the other frontends. The native library is
embedded in the module and loaded at run time, so no environment variables are needed. On Windows
no C compiler is needed; on Linux and macOS the library is opened with `dlopen` through cgo, so
build with `CGO_ENABLED=1` and a C compiler (without cgo every call returns an error saying so).

## API

The same functions exist in every ByteReport frontend. Go uses PascalCase:

| Function | Purpose |
| --- | --- |
| `NewByteReport()` | Creates an instance. Load a template before exporting. |
| `LoadReport(template []byte)` | Loads `.brp` bytes. A failed load keeps the previous template. |
| `LoadReportFile(path)` | Loads a `.brp` file from the Go host. |
| `Close()` | Releases the instance. Safe to call more than once. |
| `ClearData()` | Removes every named data source. |
| `ClearVariables()` | Removes every variable. |
| `SetVariable(name, value)` | Sets one variable (JSON value). |
| `SetVariables(map[string]any)` | Sets several variables from one map. |
| `SetDataSourceFromJSON(name, data)` | Sets one named source from JSON bytes in memory. |
| `SetDataSourcesFromJSON(sources ...Source)` | Sets several named sources from memory, in argument order. The whole batch is validated first. Sources keep the order they are added in (a name set again keeps its place): the first source added is the default, so an unqualified binding (`{@rows}`) reads a top-level key from the first source that holds it. |
| `SetDataSourceFromFile(name, path)` | Sets one named source from a JSON file. |
| `SetDataSourcesFromFile(sources ...FileSource)` | Sets several named sources from JSON files, in argument order. |
| `SetSignatureComponentFromByte(items []SignatureComponent)` | Signs named Digital Signature components with PKCS#12 bytes. |
| `SetSignatureComponentFromString(items []SignatureComponentBase64)` | The same, with base64 certificates. |
| `SetLicence(licence)` | Checks a licence against the template `<Key licence="..."/>`. |
| `SetLicenceFromFile(data []byte)` | The same, with the bytes of a `.licence` file. |
| `ExportToPDF()` | Returns the PDF as `[]byte` (signed when signature components are set). |
| `ExportToExcel()` | Returns the `.xlsx` workbook as `[]byte` (signed when signature components are set). |
| `Layout()` | Returns the page layout (`*Layout`): what `ExportToPDF` draws, page by page, for painting a preview. |
| `LayoutJSON()` | The same layout as the native JSON (`[]byte`). |
| `ABIVersion()` | Package function: returns the native ABI version (0 when the library cannot be loaded). |

`Source` is `{Name string; JSON []byte}`. `FileSource` is `{Name string; Path string}`. Go has no
alternating arguments, so several sources are passed as one value each.

The engine's `validate` (report diagnostics) and `set_progress` (export progress) are engine-only for now: this package does not expose them (exports still leave invalid bands and controls out).

## Example

```go
report := bytereport.NewByteReport()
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
pdf, err := report.ExportToPDF()
if err != nil {
    panic(err)
}
if err := os.WriteFile("report.pdf", pdf, 0o644); err != nil {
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

Every platform library under `native/` implements ABI v5. The Linux amd64 library is built from
this tree and has the signature component, licence and layout functions; the darwin, windows and
linux arm64 libraries were built before those functions were added, so on those platforms the
signature, licence and layout methods return an error asking to rebuild with `bash scripts/build-native.sh` on that
platform (the rest of the API works). The script builds for the host only, with `signing`, and
copies the FFI header.

## Signature components and licence

Sign named Digital Signature components of the template. `ComponentName` is the
component's `name`; the certificate is the PKCS#12 file bytes, or base64 text with the
`FromString` form, as standard base64 (RFC 4648 `+`/`/` alphabet, `=` padding required, line
breaks allowed; URL-safe base64 is not accepted). Every item is validated (PKCS#12, password,
certificate, validity dates, component name) before any is stored; an empty slice clears them
(before `LoadReport` it is accepted and does nothing, as in the engine). An empty or blank
`ComponentName` fails with `Signature component name must not be empty.` A `ComponentName`
that no component of the template has is skipped without error (its certificate is not
read). A successful call replaces the previous set; a slice whose names are all unknown
clears it. The binding wipes its own copies of the passwords (and of the base64 text) once the
native call returns.

There is no separate signed export: `ExportToPDF` signs every listed component that is printed
(one signature each); a listed component that is not printed (disabled, in a band that is not
printed) gets no signature and no error. The validity dates are checked again at export, so a
certificate that expired since it was set fails the export with `bytereport: signature
certificate: <component>: The certificate has expired on YYYY-MM-DD.` A component printed
several times signs only its first stamp: place Digital Signature components outside a Data Band.

`ExportToExcel` signs the same components with the same rules: one OOXML package signature per
printed listed component (`_xmlsignatures/sig1.xml`, `sig2.xml`, ...; XML-DSig RSA-SHA256 with
XAdES-BES, no timestamp authority), and each signed component's stamp is one picture (QR, signer
CN and signing date) drawn with a font embedded in the native library (about 410 KB).

```go
err := report.SetSignatureComponentFromByte([]bytereport.SignatureComponent{
	{ComponentName: "Signature 1", Certificate: certBytes, Password: password},
})
err = report.SetSignatureComponentFromString([]bytereport.SignatureComponentBase64{
	{ComponentName: "Signature 2", Certificate: certBase64, Password: password},
})
```

Check the product licence against the `licence` attribute of the template's
`<Key licence="..."/>` (the element text is not read). `SetLicenceFromFile` takes the bytes of a
`.licence` file: UTF-8 text, not blank, with no control characters other than line breaks and
tabs. A mismatch is an error such as
`bytereport: licence: The licence does not match the report key.`; exports are not blocked.

```go
err := report.SetLicence("ABC-123")
licenceBytes, _ := os.ReadFile("product.licence") // the host reads the file
err = report.SetLicenceFromFile(licenceBytes)
```

## Page layout

`Layout()` lays the report out exactly as `ExportToPDF` does and returns it as Go values, so a host
can paint a preview without reading the PDF; `LayoutJSON()` returns the native JSON it is decoded
from (`json.Marshal` of a `Layout` gives the same shape). Errors are the export's errors; signature
stamps show as signed now, but nothing is signed.

- `Layout{WidthPt, HeightPt, Pages}`; each `LayoutPage{Number, Total, Items}` holds the draw items
  in painting order: the page background fill first, the page border (if any) last.
- `LayoutItem{Clip *LayoutRect, Op LayoutOp}`; `Op.Kind` is `LayoutKindText`, `LayoutKindFill`,
  `LayoutKindStroke` or `LayoutKindImage`, and the matching `Op.Text`, `Op.Fill`, `Op.Stroke` or
  `Op.Image` is set.
- Coordinates are PDF points from the page's top-left corner, `y` down; a text `Y` is its
  baseline. `Face` is one of the 12 standard PDF fonts (`Helvetica`, `Times-Bold`, ...); colours
  are 0-255 RGB with a 0-255 `Alpha`.
- `LayoutImage.RGBA` is the decoded pixels (4 bytes each, row-major). In the JSON it is base64, so
  a `w x h` picture costs about `w * h * 5.3` bytes of JSON (a 1000 x 1000 picture is about 5.3 MB).

```go
layout, err := report.Layout()
if err != nil {
	panic(err)
}
for _, page := range layout.Pages {
	for _, item := range page.Items {
		if item.Op.Kind == bytereport.LayoutKindText {
			fmt.Println(page.Number, item.Op.Text.Text, item.Op.Text.X, item.Op.Text.Y)
		}
	}
}
```

`bytereport_report_layout_json` is an optional symbol of ABI v5: only the Linux amd64 library
has it today; on the other platforms both methods return the rebuild error.

## Errors

Every method that can fail returns an `error` (`*bytereport.Error`) with the engine's message.
A failed load or batch leaves the previous state unchanged.

## Layout

- `pkg/bytereport`: public API (`ByteReport`, `Source`, `FileSource`, `SignatureComponent`,
  `SignatureComponentBase64`, `Layout` and its item types, `Error`, `ABIVersion`).
- `internal/ffi`: loads the native library and calls its functions. The only package that
  knows the C ABI.
- `native/`: the native library for each platform, embedded with `go:embed`.
- `examples/basic/`: `example.brp` and `countries.json` (the template reads `{@countries}`).
- `docs/architecture.md`: boundaries between the adapter and the engine.

## License

MIT License. See [LICENSE](LICENSE). The native library it loads (`bytereport-ffi`) is covered by
its own license; see `native/LICENSE-ENGINE.txt`.

Third-party notice: the native library embeds the Liberation Sans font (SIL Open Font License 1.1, `bytereport_engine/src/export/fonts/OFL.txt`).
