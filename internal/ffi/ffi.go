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

// NewReport creates an unloaded native report.
func NewReport() (Report, string) {
	if err := load(); err != nil {
		return Report{}, err.Error()
	}
	handle := reportNew()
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

// ReportLoadReport loads .brp bytes into the handle, replacing the previous template on success.
func ReportLoadReport(report Report, template []byte) string {
	status := reportLoadReport(report.handle, bytesPtr(template), uintptr(len(template)))
	runtime.KeepAlive(template)
	return statusMessage(report, status, "report could not be loaded")
}

// ReportSetVariables sets many variables from one JSON object.
func ReportSetVariables(report Report, object []byte) string {
	status := reportSetVariables(report.handle, bytesPtr(object), uintptr(len(object)))
	runtime.KeepAlive(object)
	return statusMessage(report, status, "variables could not be set")
}

// ReportClearVariables removes every variable and keeps the data sources.
func ReportClearVariables(report Report) string {
	return statusMessage(report, reportClearVariables(report.handle), "variables could not be cleared")
}

// ReportSetVariable sets one variable to a JSON value.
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

// ReportSetDataSourceFromJSON validates and adds or replaces one named JSON source.
func ReportSetDataSourceFromJSON(report Report, name string, data []byte) string {
	nameBytes := []byte(name)
	status := reportSetDataSourceJSON(
		report.handle,
		bytesPtr(nameBytes), uintptr(len(nameBytes)),
		bytesPtr(data), uintptr(len(data)),
	)
	runtime.KeepAlive(nameBytes)
	runtime.KeepAlive(data)
	return statusMessage(report, status, "data source could not be added")
}

// ReportSetDataSourcesFromJSON sets several named JSON sources from parallel name and document
// slices. The native side validates the whole batch before it changes the report.
func ReportSetDataSourcesFromJSON(report Report, names []string, jsons [][]byte) string {
	if len(names) != len(jsons) {
		return "data source names and documents differ in count"
	}
	count := len(names)
	nameBytes := make([][]byte, count)
	namePtrs := make([]uintptr, count)
	nameLens := make([]uintptr, count)
	jsonPtrs := make([]uintptr, count)
	jsonLens := make([]uintptr, count)
	for index := range names {
		nameBytes[index] = []byte(names[index])
		namePtrs[index] = uintptr(bytesPtr(nameBytes[index]))
		nameLens[index] = uintptr(len(nameBytes[index]))
		jsonPtrs[index] = uintptr(bytesPtr(jsons[index]))
		jsonLens[index] = uintptr(len(jsons[index]))
	}
	status := reportSetDataSourcesJSON(
		report.handle, uintptr(count),
		addrOf(namePtrs), addrOf(nameLens), addrOf(jsonPtrs), addrOf(jsonLens),
	)
	runtime.KeepAlive(nameBytes)
	runtime.KeepAlive(jsons)
	runtime.KeepAlive(names)
	return statusMessage(report, status, "data sources could not be set")
}

// ReportClearData removes the root data and every named source.
func ReportClearData(report Report) string {
	return statusMessage(report, reportClearData(report.handle), "data sources could not be cleared")
}

// ReportPDF renders the report to PDF bytes.
func ReportPDF(report Report) ([]byte, string) {
	var output byteReportBuffer
	status := reportExportToPDF(report.handle, unsafe.Pointer(&output))
	return takeBuffer(status, &output, "PDF export failed")
}

// ReportExcel renders the report to an .xlsx workbook.
func ReportExcel(report Report) ([]byte, string) {
	var output byteReportBuffer
	status := reportExportToExcel(report.handle, unsafe.Pointer(&output))
	return takeBuffer(status, &output, "Excel export failed")
}

// bytesPtr returns the address of the first byte, or nil for an empty slice. The native side
// copies what it reads during the call, so the Go memory only has to stay alive until it returns.
func bytesPtr(input []byte) unsafe.Pointer {
	if len(input) == 0 {
		return nil
	}
	return unsafe.Pointer(&input[0])
}

// addrOf returns the address of the first element of a slice of native addresses, or nil.
func addrOf(addresses []uintptr) unsafe.Pointer {
	if len(addresses) == 0 {
		return nil
	}
	return unsafe.Pointer(&addresses[0])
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
