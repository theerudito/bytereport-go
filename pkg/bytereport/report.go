package bytereport

import (
	"encoding/json"
	"runtime"

	"github.com/theerudito/bytereport-go/internal/ffi"
)

// Report is a report instance. Create it from a .brp template, set its variables and data
// sources, then export it to PDF or Excel, sign it, or read its preview. Release it with Close
// (a finalizer releases it too, as a safety net).
type Report struct {
	native ffi.Report
}

// NewReport creates a report instance from .brp bytes.
func NewReport(template []byte) (*Report, error) {
	if len(template) == 0 {
		return nil, &Error{Message: "report input is empty"}
	}
	native, message := ffi.NewReport(template)
	if message != "" {
		return nil, &Error{Message: message}
	}
	report := &Report{native: native}
	runtime.SetFinalizer(report, (*Report).Close)
	return report, nil
}

// Close releases the native report. Calling it more than once is safe.
func (r *Report) Close() {
	ffi.FreeReport(r.native)
	r.native = ffi.Report{}
	runtime.SetFinalizer(r, nil)
}

// SetVariables sets many variables from a map. Optional: a report needs none of them.
func (r *Report) SetVariables(values map[string]any) error {
	encoded, err := json.Marshal(values)
	if err != nil {
		return &Error{Message: "variables are not JSON: " + err.Error()}
	}
	return r.check(ffi.ReportSetVariablesJSON(r.native, encoded))
}

// SetVariablesJSON sets many variables from one JSON object. Any other JSON value is an error.
func (r *Report) SetVariablesJSON(object []byte) error {
	return r.check(ffi.ReportSetVariablesJSON(r.native, object))
}

// SetVariable sets the variable name to value. The value is encoded as JSON: a string, a
// number, a boolean, or nil.
func (r *Report) SetVariable(name string, value any) error {
	encoded, err := json.Marshal(value)
	if err != nil {
		return &Error{Message: "variable value is not JSON: " + err.Error()}
	}
	return r.check(ffi.ReportSetVariable(r.native, name, encoded))
}

// SetDataJSON sets the whole JSON document as the report's root data. Its keys are the bindings,
// for example {@detalles}.
func (r *Report) SetDataJSON(document []byte) error {
	return r.check(ffi.ReportSetData(r.native, document))
}

// AddDataSource adds or replaces the named JSON data source name, for bindings such as {name}.
func (r *Report) AddDataSource(name string, data []byte) error {
	return r.check(ffi.ReportAddDataSource(r.native, name, data))
}

// AddDataSourceValue adds or replaces the named data source with a value encoded as JSON.
func (r *Report) AddDataSourceValue(name string, value any) error {
	encoded, err := json.Marshal(value)
	if err != nil {
		return &Error{Message: "data source value is not JSON: " + err.Error()}
	}
	return r.AddDataSource(name, encoded)
}

// ClearData removes the root data and every named data source. Load new data after it.
func (r *Report) ClearData() error {
	return r.check(ffi.ReportClearData(r.native))
}

// ExportPDF renders the report to PDF bytes.
func (r *Report) ExportPDF() ([]byte, error) {
	pdf, message := ffi.ReportPDF(r.native)
	return r.result(pdf, message)
}

// ExportExcel renders the report to an .xlsx workbook.
func (r *Report) ExportExcel() ([]byte, error) {
	workbook, message := ffi.ReportExcel(r.native)
	return r.result(workbook, message)
}

// ExportPDFSigned renders the report and signs it with a PKCS#12 certificate. The native library must
// be built with the signing feature.
func (r *Report) ExportPDFSigned(pkcs12 []byte, password string) ([]byte, error) {
	signed, message := ffi.ReportSignedPDF(r.native, pkcs12, password)
	return r.result(signed, message)
}

// Preview returns the rendered pages as drawable items. Points are from each page's top-left
// corner; the host draws the text with its own fonts.
func (r *Report) Preview() (*Preview, error) {
	raw, message := ffi.ReportPreviewJSON(r.native)
	if _, err := r.result(raw, message); err != nil {
		return nil, err
	}
	var preview Preview
	if err := json.Unmarshal(raw, &preview); err != nil {
		return nil, &Error{Message: "preview is not valid JSON: " + err.Error()}
	}
	return &preview, nil
}

// Preview is the rendered report: one entry per page.
type Preview struct {
	Pages []PreviewPage `json:"pages"`
}

// PreviewPage is one rendered page, in points.
type PreviewPage struct {
	Width  float64       `json:"width"`
	Height float64       `json:"height"`
	Items  []PreviewItem `json:"items"`
}

// PreviewItem is one drawn item. Type is "text", "path", or "image". Text uses X, Y (the baseline
// point), Size, Bold, Italic, Color, Alpha, and Text. A path uses Points, Closed, Filled, and
// Width (its stroke width). An image uses X, Y, Width, Height, and PNG (decoded from base64).
// Clip is the area the item is painted inside, or nil for the whole page.
type PreviewItem struct {
	Type   string       `json:"type"`
	X      float64      `json:"x"`
	Y      float64      `json:"y"`
	Size   float64      `json:"size"`
	Bold   bool         `json:"bold"`
	Italic bool         `json:"italic"`
	Color  [3]uint8     `json:"color"`
	Alpha  uint8        `json:"alpha"`
	Text   string       `json:"text"`
	Points [][2]float64 `json:"points"`
	Closed bool         `json:"closed"`
	Filled bool         `json:"filled"`
	Width  float64      `json:"width"`
	Height float64      `json:"height"`
	PNG    []byte       `json:"png_base64"`
	Clip   *[4]float64  `json:"clip"`
}

func (r *Report) check(message string) error {
	if message != "" {
		return &Error{Message: message}
	}
	return nil
}

func (r *Report) result(bytes []byte, message string) ([]byte, error) {
	if message != "" {
		return nil, &Error{Message: message}
	}
	return bytes, nil
}
