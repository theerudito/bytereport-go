package bytereport

import (
	"encoding/json"
	"os"
	"path/filepath"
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

// Report is a report instance. Create it with NewReport, load a template, set its variables and
// data sources, then export it. Release it with Close (a finalizer releases it too).
type Report struct {
	native  ffi.Report
	loaded  bool
	closed  bool
	initErr string
}

// NewReport creates an empty report instance. Load a template with LoadReport or LoadReportFile.
func NewReport() *Report {
	native, message := ffi.NewReport()
	report := &Report{native: native, initErr: message}
	runtime.SetFinalizer(report, (*Report).Close)
	return report
}

// LoadReport loads .brp bytes. A validation failure keeps the previous template.
func (r *Report) LoadReport(template []byte) error {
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
func (r *Report) LoadReportFile(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return &Error{Message: "cannot read report: " + err.Error()}
	}
	return r.LoadReport(data)
}

// Close releases the native report. Calling it more than once is safe.
func (r *Report) Close() {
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
func (r *Report) ClearData() error {
	if err := r.ready(); err != nil {
		return err
	}
	return check(ffi.ReportClearData(r.native))
}

// ClearVariables removes every variable. Data sources stay.
func (r *Report) ClearVariables() error {
	if err := r.ready(); err != nil {
		return err
	}
	return check(ffi.ReportClearVariables(r.native))
}

// SetVariable sets one variable. The value is encoded as JSON: a string, number, boolean, or nil.
func (r *Report) SetVariable(name string, value any) error {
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
func (r *Report) SetVariables(values map[string]any) error {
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
func (r *Report) SetDataSourceFromJSON(name string, data []byte) error {
	if err := r.ready(); err != nil {
		return err
	}
	return check(ffi.ReportSetDataSourceFromJSON(r.native, name, data))
}

// SetDataSourcesFromJSON sets several named data sources from memory. The whole batch is
// validated first; a repeated name is an error.
func (r *Report) SetDataSourcesFromJSON(sources ...Source) error {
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
func (r *Report) SetDataSourceFromFile(name, path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return &Error{Message: "cannot read data source: " + err.Error()}
	}
	return r.SetDataSourceFromJSON(name, data)
}

// SetDataSourcesFromFile reads several named JSON data sources from the Go host. Every file is
// read before any source changes.
func (r *Report) SetDataSourcesFromFile(sources ...FileSource) error {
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

// SetDataJSON sets the whole JSON document as the report's root data. Its keys are the bindings,
// for example {@detalles}.
func (r *Report) SetDataJSON(document []byte) error {
	if err := r.ready(); err != nil {
		return err
	}
	return check(ffi.ReportSetData(r.native, document))
}

// ExportToPDF renders the report and writes the PDF to a path on the Go host. An existing file is
// replaced only after the render succeeds.
func (r *Report) ExportToPDF(path string) error {
	if err := r.ready(); err != nil {
		return err
	}
	data, message := ffi.ReportPDF(r.native)
	if message != "" {
		return &Error{Message: message}
	}
	return writeExport(path, data)
}

// ExportToExcel renders the report and writes the .xlsx workbook to a path on the Go host.
func (r *Report) ExportToExcel(path string) error {
	if err := r.ready(); err != nil {
		return err
	}
	data, message := ffi.ReportExcel(r.native)
	if message != "" {
		return &Error{Message: message}
	}
	return writeExport(path, data)
}

func writeExport(path string, data []byte) error {
	file, err := os.CreateTemp(filepath.Dir(path), ".bytereport-*")
	if err != nil {
		return &Error{Message: "cannot write export: " + err.Error()}
	}
	defer os.Remove(file.Name())
	if _, err := file.Write(data); err != nil {
		file.Close()
		return &Error{Message: "cannot write export: " + err.Error()}
	}
	if err := file.Chmod(0o644); err != nil {
		file.Close()
		return &Error{Message: "cannot write export: " + err.Error()}
	}
	if err := file.Close(); err != nil {
		return &Error{Message: "cannot write export: " + err.Error()}
	}
	if err := os.Rename(file.Name(), path); err != nil {
		return &Error{Message: "cannot write export: " + err.Error()}
	}
	return nil
}

// open checks that the instance can be used for loading.
func (r *Report) open() error {
	if r == nil || r.closed {
		return &Error{Message: "report is closed"}
	}
	if r.initErr != "" {
		return &Error{Message: r.initErr}
	}
	return nil
}

// ready checks that a template is loaded.
func (r *Report) ready() error {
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
