//go:build windows || linux || darwin

package ffi

import (
	"runtime"
	"unsafe"
)

const okStatus = 0

// Report is an opaque native report handle. The zero value holds no handle.
type Report struct {
	handle uintptr
}

// ABIVersion returns the native ABI version, or 0 when the library cannot be loaded.
func ABIVersion() uint32 {
	if load() != nil {
		return 0
	}
	return abiVersion()
}

// Render renders a template with JSON data and variables to PDF bytes.
func Render(report, data, variables []byte) ([]byte, string) {
	if err := load(); err != nil {
		return nil, err.Error()
	}
	var output byteReportBuffer
	status := renderHeadless(
		bytesPtr(report), uintptr(len(report)),
		bytesPtr(data), uintptr(len(data)),
		bytesPtr(variables), uintptr(len(variables)),
		unsafe.Pointer(&output),
	)
	runtime.KeepAlive(report)
	runtime.KeepAlive(data)
	runtime.KeepAlive(variables)
	return takeBuffer(status, &output, "native rendering failed without an error message")
}

// NewReport creates a native report from .brp bytes.
func NewReport(template []byte) (Report, string) {
	if err := load(); err != nil {
		return Report{}, err.Error()
	}
	handle := reportNew(bytesPtr(template), uintptr(len(template)))
	runtime.KeepAlive(template)
	if handle == 0 {
		return Report{}, lastError("native report could not be created")
	}
	return Report{handle: handle}, ""
}

// FreeReport releases a native report handle. The zero value is a no-op.
func FreeReport(report Report) {
	if report.handle != 0 {
		reportFree(report.handle)
	}
}

// ReportSetVariable sets a variable to a JSON value.
func ReportSetVariable(report Report, name string, jsonValue []byte) string {
	nameBytes := []byte(name)
	status := reportSetVariable(
		report.handle,
		bytesPtr(nameBytes), uintptr(len(nameBytes)),
		bytesPtr(jsonValue), uintptr(len(jsonValue)),
	)
	runtime.KeepAlive(nameBytes)
	runtime.KeepAlive(jsonValue)
	return statusMessage(report, status, "variable could not be set")
}

// ReportSetData sets the whole JSON document as the report's root data.
func ReportSetData(report Report, document []byte) string {
	status := reportSetDataJSON(report.handle, bytesPtr(document), uintptr(len(document)))
	runtime.KeepAlive(document)
	return statusMessage(report, status, "root data could not be set")
}

// ReportAddDataSource adds or replaces a named JSON data source.
func ReportAddDataSource(report Report, name string, data []byte) string {
	nameBytes := []byte(name)
	status := reportAddDataSourceJSON(
		report.handle,
		bytesPtr(nameBytes), uintptr(len(nameBytes)),
		bytesPtr(data), uintptr(len(data)),
	)
	runtime.KeepAlive(nameBytes)
	runtime.KeepAlive(data)
	return statusMessage(report, status, "data source could not be added")
}

// ReportSetVariablesJSON sets the variables from one JSON object.
func ReportSetVariablesJSON(report Report, jsonObject []byte) string {
	status := reportSetVariablesJSON(report.handle, bytesPtr(jsonObject), uintptr(len(jsonObject)))
	runtime.KeepAlive(jsonObject)
	return statusMessage(report, status, "variables could not be set")
}

// ReportClearData removes every data source and the root data.
func ReportClearData(report Report) string {
	return statusMessage(report, reportClearData(report.handle), "data sources could not be cleared")
}

// ReportPDF renders the report to PDF bytes.
func ReportPDF(report Report) ([]byte, string) {
	var output byteReportBuffer
	status := reportExportPDF(report.handle, unsafe.Pointer(&output))
	return takeBuffer(status, &output, "PDF export failed")
}

// ReportExcel renders the report to an .xlsx workbook.
func ReportExcel(report Report) ([]byte, string) {
	var output byteReportBuffer
	status := reportExportExcel(report.handle, unsafe.Pointer(&output))
	return takeBuffer(status, &output, "Excel export failed")
}

// ReportPreviewJSON writes the report's preview as UTF-8 JSON.
func ReportPreviewJSON(report Report) ([]byte, string) {
	var output byteReportBuffer
	status := reportPreviewJSON(report.handle, unsafe.Pointer(&output))
	return takeBuffer(status, &output, "preview failed")
}

// ReportSignedPDF renders the report and signs it with a PKCS#12 certificate.
func ReportSignedPDF(report Report, pkcs12 []byte, password string) ([]byte, string) {
	passwordBytes := []byte(password)
	var output byteReportBuffer
	status := reportExportPDFSigned(
		report.handle,
		bytesPtr(pkcs12), uintptr(len(pkcs12)),
		bytesPtr(passwordBytes), uintptr(len(passwordBytes)),
		unsafe.Pointer(&output),
	)
	runtime.KeepAlive(pkcs12)
	runtime.KeepAlive(passwordBytes)
	return takeBuffer(status, &output, "signed PDF export failed")
}

// bytesPtr returns the address of the first byte, or nil for an empty slice. The native side
// copies what it reads during the call, so the Go memory only has to stay alive until it returns.
func bytesPtr(input []byte) unsafe.Pointer {
	if len(input) == 0 {
		return nil
	}
	return unsafe.Pointer(&input[0])
}

// takeBuffer copies a native buffer into Go memory and frees the native one.
func takeBuffer(status int32, output *byteReportBuffer, fallback string) ([]byte, string) {
	if status != okStatus {
		return nil, lastError(fallback)
	}
	defer bufferFree(unsafe.Pointer(output))
	native := unsafe.Slice((*byte)(output.data), output.length)
	return append([]byte(nil), native...), ""
}

func statusMessage(report Report, status int32, fallback string) string {
	if report.handle == 0 {
		return "report is not initialized"
	}
	if status != okStatus {
		return lastError(fallback)
	}
	return ""
}

// lastError reads the native last-error message, or returns fallback when there is none.
func lastError(fallback string) string {
	message := lastErrorMessage()
	if message == nil {
		return fallback
	}
	length := 0
	for *(*byte)(unsafe.Add(message, length)) != 0 {
		length++
	}
	return string(unsafe.Slice((*byte)(message), length))
}
