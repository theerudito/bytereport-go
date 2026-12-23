//go:build cgo && (windows || linux || darwin)

package ffi

/*
#cgo CFLAGS: -I${SRCDIR}/../../native/include
#cgo windows,amd64 LDFLAGS: -L${SRCDIR}/../../native/windows_amd64 -l:bytereport_ffi.dll.lib
#cgo linux,amd64 LDFLAGS: -L${SRCDIR}/../../native/linux_amd64 -Wl,-rpath,${SRCDIR}/../../native/linux_amd64 -lbytereport_ffi
#cgo linux,arm64 LDFLAGS: -L${SRCDIR}/../../native/linux_arm64 -Wl,-rpath,${SRCDIR}/../../native/linux_arm64 -lbytereport_ffi
#cgo darwin,amd64 LDFLAGS: -L${SRCDIR}/../../native/darwin_amd64 -Wl,-rpath,${SRCDIR}/../../native/darwin_amd64 -lbytereport_ffi
#cgo darwin,arm64 LDFLAGS: -L${SRCDIR}/../../native/darwin_arm64 -Wl,-rpath,${SRCDIR}/../../native/darwin_arm64 -lbytereport_ffi
#include <stdlib.h>
#include "bytereport_ffi/bytereport_ffi.h"
*/
import "C"

import "unsafe"

// Report is an opaque native report handle. The zero value holds no handle.
type Report struct {
	handle *C.ByteReportReport
}

// NewReport creates a native report from .brp bytes.
func NewReport(template []byte) (Report, string) {
	cTemplate, length := copyToC(template)
	defer freeC(cTemplate)
	handle := C.bytereport_report_new((*C.uint8_t)(cTemplate), length)
	if handle == nil {
		return Report{}, lastError("native report could not be created")
	}
	return Report{handle: handle}, ""
}

// FreeReport releases a native report handle. The zero value is a no-op.
func FreeReport(report Report) {
	if report.handle != nil {
		C.bytereport_report_free(report.handle)
	}
}

// ReportSetVariable sets a variable to a JSON value.
func ReportSetVariable(report Report, name string, jsonValue []byte) string {
	cName, nameLen := copyToC([]byte(name))
	defer freeC(cName)
	cValue, valueLen := copyToC(jsonValue)
	defer freeC(cValue)
	status := C.bytereport_report_set_variable(
		cReport(report),
		(*C.uint8_t)(cName), nameLen,
		(*C.uint8_t)(cValue), valueLen,
	)
	return statusMessage(status, "variable could not be set")
}

// ReportSetData sets the whole JSON document as the report's root data.
func ReportSetData(report Report, document []byte) string {
	cDocument, length := copyToC(document)
	defer freeC(cDocument)
	status := C.bytereport_report_set_data_json(cReport(report), (*C.uint8_t)(cDocument), length)
	return statusMessage(status, "root data could not be set")
}

// ReportAddDataSource adds or replaces a named JSON data source.
func ReportAddDataSource(report Report, name string, data []byte) string {
	cName, nameLen := copyToC([]byte(name))
	defer freeC(cName)
	cData, dataLen := copyToC(data)
	defer freeC(cData)
	status := C.bytereport_report_add_data_source_json(
		cReport(report),
		(*C.uint8_t)(cName), nameLen,
		(*C.uint8_t)(cData), dataLen,
	)
	return statusMessage(status, "data source could not be added")
}

// ReportSetVariablesJSON sets the variables from one JSON object.
func ReportSetVariablesJSON(report Report, jsonObject []byte) string {
	cJSON, length := copyToC(jsonObject)
	defer freeC(cJSON)
	status := C.bytereport_report_set_variables_json(cReport(report), (*C.uint8_t)(cJSON), length)
	return statusMessage(status, "variables could not be set")
}

// ReportClearData removes every data source and the root data.
func ReportClearData(report Report) string {
	return statusMessage(C.bytereport_report_clear_data(cReport(report)), "data sources could not be cleared")
}

// ReportPDF renders the report to PDF bytes.
func ReportPDF(report Report) ([]byte, string) {
	var output C.ByteReportBuffer
	status := C.bytereport_report_export_pdf(cReport(report), &output)
	return takeBuffer(status, &output, "PDF export failed")
}

// ReportExcel renders the report to an .xlsx workbook.
func ReportExcel(report Report) ([]byte, string) {
	var output C.ByteReportBuffer
	status := C.bytereport_report_export_excel(cReport(report), &output)
	return takeBuffer(status, &output, "Excel export failed")
}

// ReportPreviewJSON writes the report's preview as UTF-8 JSON.
func ReportPreviewJSON(report Report) ([]byte, string) {
	var output C.ByteReportBuffer
	status := C.bytereport_report_preview_json(cReport(report), &output)
	return takeBuffer(status, &output, "preview failed")
}

// ReportSignedPDF renders the report and signs it with a PKCS#12 certificate.
func ReportSignedPDF(report Report, pkcs12 []byte, password string) ([]byte, string) {
	cCertificate, certificateLen := copyToC(pkcs12)
	defer freeC(cCertificate)
	cPassword, passwordLen := copyToC([]byte(password))
	defer freeC(cPassword)
	var output C.ByteReportBuffer
	status := C.bytereport_report_export_pdf_signed(
		cReport(report),
		(*C.uint8_t)(cCertificate), certificateLen,
		(*C.uint8_t)(cPassword), passwordLen,
		&output,
	)
	return takeBuffer(status, &output, "signed PDF export failed")
}

func cReport(report Report) *C.ByteReportReport {
	return report.handle
}

func takeBuffer(status C.int32_t, output *C.ByteReportBuffer, fallback string) ([]byte, string) {
	if status != C.BYTEREPORT_OK {
		return nil, lastError(fallback)
	}
	defer C.bytereport_buffer_free(output)
	native := unsafe.Slice((*byte)(unsafe.Pointer(output.data)), output.len)
	return append([]byte(nil), native...), ""
}

func statusMessage(status C.int32_t, fallback string) string {
	if status != C.BYTEREPORT_OK {
		return lastError(fallback)
	}
	return ""
}

func lastError(fallback string) string {
	message := C.bytereport_last_error_message()
	if message == nil {
		return fallback
	}
	return C.GoString(message)
}
