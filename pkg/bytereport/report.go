package bytereport

import (
	"encoding/json"
	"os"
	"runtime"

	"github.com/theerudito/bytereport-go/internal/ffi"
)

// Source is one named JSON data source held in memory.
type Source struct {
	Name string
	JSON []byte
}

// FileSource is one named JSON data source read from a file on the Go host.
type FileSource struct {
	Name string
	Path string
}

// ByteReport is a report instance. Create it with NewByteReport, load a template, set its variables and
// data sources, then export it. Release it with Close (a finalizer releases it too).
type ByteReport struct {
	native  ffi.Report
	loaded  bool
	closed  bool
	initErr string
}

// NewByteReport creates an empty report instance. Load a template with LoadReport or LoadReportFile.
func NewByteReport() *ByteReport {
	native, message := ffi.NewReport()
	report := &ByteReport{native: native, initErr: message}
	runtime.SetFinalizer(report, (*ByteReport).Close)
	return report
}

// LoadReport loads .brp bytes. A validation failure keeps the previous template.
func (r *ByteReport) LoadReport(template []byte) error {
	if err := r.open(); err != nil {
		return err
	}
	if len(template) == 0 {
		return &Error{Message: "report input is empty"}
	}
	if message := ffi.ReportLoadReport(r.native, template); message != "" {
		return &Error{Message: message}
	}
	r.loaded = true
	return nil
}

// LoadReportFile reads a .brp file on the Go host and loads it.
func (r *ByteReport) LoadReportFile(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return &Error{Message: "cannot read report: " + err.Error()}
	}
	return r.LoadReport(data)
}

// Close releases the native report. Calling it more than once is safe.
func (r *ByteReport) Close() {
	if r == nil || r.closed {
		return
	}
	ffi.FreeReport(r.native)
	r.native = ffi.Report{}
	r.loaded = false
	r.closed = true
	runtime.SetFinalizer(r, nil)
}

// ClearData removes the root data and every named data source. Variables stay.
func (r *ByteReport) ClearData() error {
	if err := r.ready(); err != nil {
		return err
	}
	return check(ffi.ReportClearData(r.native))
}

// ClearVariables removes every variable. Data sources stay.
func (r *ByteReport) ClearVariables() error {
	if err := r.ready(); err != nil {
		return err
	}
	return check(ffi.ReportClearVariables(r.native))
}

// SetVariable sets one variable. The value is encoded as JSON: a string, number, boolean, or nil.
func (r *ByteReport) SetVariable(name string, value any) error {
	if err := r.ready(); err != nil {
		return err
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		return &Error{Message: "variable value is not JSON: " + err.Error()}
	}
	return check(ffi.ReportSetVariable(r.native, name, encoded))
}

// SetVariables sets several variables from one object, replacing matching names.
func (r *ByteReport) SetVariables(values map[string]any) error {
	if err := r.ready(); err != nil {
		return err
	}
	encoded, err := json.Marshal(values)
	if err != nil {
		return &Error{Message: "variables are not JSON: " + err.Error()}
	}
	return check(ffi.ReportSetVariables(r.native, encoded))
}

// SetDataSourceFromJSON validates and sets one named data source from JSON bytes in memory.
func (r *ByteReport) SetDataSourceFromJSON(name string, data []byte) error {
	if err := r.ready(); err != nil {
		return err
	}
	return check(ffi.ReportSetDataSourceFromJSON(r.native, name, data))
}

// SetDataSourcesFromJSON sets several named data sources from memory, in the order given: when
// several hold the same top-level key, an unqualified binding ({@rows}) reads it from the first
// one. The whole batch is validated first; a repeated name is an error.
func (r *ByteReport) SetDataSourcesFromJSON(sources ...Source) error {
	if err := r.ready(); err != nil {
		return err
	}
	names := make([]string, len(sources))
	documents := make([][]byte, len(sources))
	for index, source := range sources {
		names[index] = source.Name
		documents[index] = source.JSON
	}
	return check(ffi.ReportSetDataSourcesFromJSON(r.native, names, documents))
}

// SetDataSourceFromFile reads one named JSON data source from the Go host and sets it.
func (r *ByteReport) SetDataSourceFromFile(name, path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return &Error{Message: "cannot read data source: " + err.Error()}
	}
	return r.SetDataSourceFromJSON(name, data)
}

// SetDataSourcesFromFile reads several named JSON data sources from the Go host. Every file is
// read before any source changes.
func (r *ByteReport) SetDataSourcesFromFile(sources ...FileSource) error {
	batch := make([]Source, len(sources))
	for index, source := range sources {
		data, err := os.ReadFile(source.Path)
		if err != nil {
			return &Error{Message: "cannot read data source: " + err.Error()}
		}
		batch[index] = Source{Name: source.Name, JSON: data}
	}
	return r.SetDataSourcesFromJSON(batch...)
}

// ExportToPDF renders the report and returns the PDF bytes.
func (r *ByteReport) ExportToPDF() ([]byte, error) {
	if err := r.ready(); err != nil {
		return nil, err
	}
	data, message := ffi.ReportPDF(r.native)
	if message != "" {
		return nil, &Error{Message: message}
	}
	return data, nil
}

// ExportToExcel renders the report and returns the .xlsx workbook bytes.
func (r *ByteReport) ExportToExcel() ([]byte, error) {
	if err := r.ready(); err != nil {
		return nil, err
	}
	data, message := ffi.ReportExcel(r.native)
	if message != "" {
		return nil, &Error{Message: message}
	}
	return data, nil
}

// open checks that the instance can be used for loading.
func (r *ByteReport) open() error {
	if r == nil || r.closed {
		return &Error{Message: "report is closed"}
	}
	if r.initErr != "" {
		return &Error{Message: r.initErr}
	}
	return nil
}

// ready checks that a template is loaded.
func (r *ByteReport) ready() error {
	if err := r.open(); err != nil {
		return err
	}
	if !r.loaded {
		return &Error{Message: "report is not loaded"}
	}
	return nil
}

func check(message string) error {
	if message != "" {
		return &Error{Message: message}
	}
	return nil
}
