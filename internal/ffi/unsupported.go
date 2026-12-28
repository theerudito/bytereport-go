//go:build !(windows || linux || darwin)

package ffi

// Report is an opaque native report handle. On unsupported systems it never holds a handle.
type Report struct{}

const unavailable = "native ByteReport FFI is unavailable on this operating system"

// ABIVersion returns 0 when the native library is unavailable.
func ABIVersion() uint32 { return 0 }

// NewReport reports that the native library is unavailable.
func NewReport() (Report, string) { return Report{}, unavailable }

// FreeReport is a no-op without the native library.
func FreeReport(_ Report) {}

// ReportLoadReport reports that the native library is unavailable.
func ReportLoadReport(_ Report, _ []byte) string { return unavailable }

// ReportSetVariables reports that the native library is unavailable.
func ReportSetVariables(_ Report, _ []byte) string { return unavailable }

// ReportClearVariables reports that the native library is unavailable.
func ReportClearVariables(_ Report) string { return unavailable }

// ReportSetVariable reports that the native library is unavailable.
func ReportSetVariable(_ Report, _ string, _ []byte) string { return unavailable }

// ReportSetDataSourceFromJSON reports that the native library is unavailable.
func ReportSetDataSourceFromJSON(_ Report, _ string, _ []byte) string { return unavailable }

// ReportSetDataSourcesFromJSON reports that the native library is unavailable.
func ReportSetDataSourcesFromJSON(_ Report, _ []string, _ [][]byte) string { return unavailable }

// ReportClearData reports that the native library is unavailable.
func ReportClearData(_ Report) string { return unavailable }

// ReportPDF reports that the native library is unavailable.
func ReportPDF(_ Report) ([]byte, string) { return nil, unavailable }

// ReportExcel reports that the native library is unavailable.
func ReportExcel(_ Report) ([]byte, string) { return nil, unavailable }

// ReportSetSignatureComponentFromByte reports that the native library is unavailable.
func ReportSetSignatureComponentFromByte(_ Report, _ []SignatureItem) string { return unavailable }

// ReportSetSignatureComponentFromString reports that the native library is unavailable.
func ReportSetSignatureComponentFromString(_ Report, _ []SignatureItem) string { return unavailable }

// ReportSetLicence reports that the native library is unavailable.
func ReportSetLicence(_ Report, _ string) string { return unavailable }

// ReportSetLicenceFromFile reports that the native library is unavailable.
func ReportSetLicenceFromFile(_ Report, _ []byte) string { return unavailable }

// ReportLayoutJSON reports that the native library is unavailable.
func ReportLayoutJSON(_ Report) ([]byte, string) { return nil, unavailable }
