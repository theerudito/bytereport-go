//go:build !(windows || linux || darwin)

package ffi

// Report is an opaque native report handle. On unsupported systems it never holds a handle.
type Report struct{}

const unavailable = "native ByteReport FFI is unavailable on this operating system"

// ABIVersion returns 0 when the native library is unavailable.
func ABIVersion() uint32 { return 0 }

// Render reports that the native library is unavailable.
func Render(_, _, _ []byte) ([]byte, string) { return nil, unavailable }

// NewReport reports that the native library is unavailable.
func NewReport(_ []byte) (Report, string) { return Report{}, unavailable }

// FreeReport is a no-op without the native library.
func FreeReport(_ Report) {}

// ReportSetVariable reports that the native library is unavailable.
func ReportSetVariable(_ Report, _ string, _ []byte) string { return unavailable }

// ReportSetData reports that the native library is unavailable.
func ReportSetData(_ Report, _ []byte) string { return unavailable }

// ReportAddDataSource reports that the native library is unavailable.
func ReportAddDataSource(_ Report, _ string, _ []byte) string { return unavailable }

// ReportSetVariablesJSON reports that the native library is unavailable.
func ReportSetVariablesJSON(_ Report, _ []byte) string { return unavailable }

// ReportClearData reports that the native library is unavailable.
func ReportClearData(_ Report) string { return unavailable }

// ReportPDF reports that the native library is unavailable.
func ReportPDF(_ Report) ([]byte, string) { return nil, unavailable }

// ReportExcel reports that the native library is unavailable.
func ReportExcel(_ Report) ([]byte, string) { return nil, unavailable }

// ReportPreviewJSON reports that the native library is unavailable.
func ReportPreviewJSON(_ Report) ([]byte, string) { return nil, unavailable }

// ReportSignedPDF reports that the native library is unavailable.
func ReportSignedPDF(_ Report, _ []byte, _ string) ([]byte, string) { return nil, unavailable }
