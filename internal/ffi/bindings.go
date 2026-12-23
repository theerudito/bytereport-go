//go:build windows || linux || darwin

package ffi

import (
	"fmt"
	"unsafe"
)

// byteReportBuffer mirrors ByteReportBuffer from bytereport_ffi.h.
type byteReportBuffer struct {
	data     unsafe.Pointer
	length   uintptr
	capacity uintptr
}

// Addresses of the native functions, bound by bindSymbols. Signatures follow
// native/include/bytereport_ffi/bytereport_ffi.h; handles are opaque addresses.
var (
	symAbiVersion              uintptr
	symRenderHeadless          uintptr
	symReportNew               uintptr
	symReportFree              uintptr
	symReportSetVariablesJSON  uintptr
	symReportSetVariable       uintptr
	symReportSetDataJSON       uintptr
	symReportAddDataSourceJSON uintptr
	symReportClearData         uintptr
	symReportExportPDF         uintptr
	symReportExportExcel       uintptr
	symReportPreviewJSON       uintptr
	symReportExportPDFSigned   uintptr
	symBufferFree              uintptr
	symLastErrorMessage        uintptr
)

// bindSymbols resolves every function the adapter uses. A missing symbol means the library
// does not match this module, and is reported as an error instead of a crash.
func bindSymbols(lib uintptr) error {
	symbols := []struct {
		address *uintptr
		name    string
	}{
		{&symAbiVersion, "bytereport_abi_version"},
		{&symRenderHeadless, "bytereport_render_headless"},
		{&symReportNew, "bytereport_report_new"},
		{&symReportFree, "bytereport_report_free"},
		{&symReportSetVariablesJSON, "bytereport_report_set_variables_json"},
		{&symReportSetVariable, "bytereport_report_set_variable"},
		{&symReportSetDataJSON, "bytereport_report_set_data_json"},
		{&symReportAddDataSourceJSON, "bytereport_report_add_data_source_json"},
		{&symReportClearData, "bytereport_report_clear_data"},
		{&symReportExportPDF, "bytereport_report_export_pdf"},
		{&symReportExportExcel, "bytereport_report_export_excel"},
		{&symReportPreviewJSON, "bytereport_report_preview_json"},
		{&symReportExportPDFSigned, "bytereport_report_export_pdf_signed"},
		{&symBufferFree, "bytereport_buffer_free"},
		{&symLastErrorMessage, "bytereport_last_error_message"},
	}
	for _, symbol := range symbols {
		address, err := lookupSymbol(lib, symbol.name)
		if err != nil {
			return fmt.Errorf("native ByteReport library does not match this module: %w", err)
		}
		*symbol.address = address
	}
	return nil
}

// pointerFromAddr turns a native address into an unsafe.Pointer. The address always comes
// from the native library itself, never from Go memory.
func pointerFromAddr(address uintptr) unsafe.Pointer {
	return *(*unsafe.Pointer)(unsafe.Pointer(&address))
}

func abiVersion() uint32 {
	return uint32(callN(symAbiVersion))
}

func renderHeadless(report unsafe.Pointer, reportLen uintptr, data unsafe.Pointer, dataLen uintptr, variables unsafe.Pointer, variablesLen uintptr, output unsafe.Pointer) int32 {
	return int32(callN(symRenderHeadless,
		uintptr(report), reportLen, uintptr(data), dataLen, uintptr(variables), variablesLen, uintptr(output)))
}

func reportNew(template unsafe.Pointer, templateLen uintptr) uintptr {
	return callN(symReportNew, uintptr(template), templateLen)
}

func reportFree(report uintptr) {
	callN(symReportFree, report)
}

func reportSetVariablesJSON(report uintptr, json unsafe.Pointer, jsonLen uintptr) int32 {
	return int32(callN(symReportSetVariablesJSON, report, uintptr(json), jsonLen))
}

func reportSetVariable(report uintptr, name unsafe.Pointer, nameLen uintptr, json unsafe.Pointer, jsonLen uintptr) int32 {
	return int32(callN(symReportSetVariable, report, uintptr(name), nameLen, uintptr(json), jsonLen))
}

func reportSetDataJSON(report uintptr, data unsafe.Pointer, dataLen uintptr) int32 {
	return int32(callN(symReportSetDataJSON, report, uintptr(data), dataLen))
}

func reportAddDataSourceJSON(report uintptr, name unsafe.Pointer, nameLen uintptr, data unsafe.Pointer, dataLen uintptr) int32 {
	return int32(callN(symReportAddDataSourceJSON, report, uintptr(name), nameLen, uintptr(data), dataLen))
}

func reportClearData(report uintptr) int32 {
	return int32(callN(symReportClearData, report))
}

func reportExportPDF(report uintptr, output unsafe.Pointer) int32 {
	return int32(callN(symReportExportPDF, report, uintptr(output)))
}

func reportExportExcel(report uintptr, output unsafe.Pointer) int32 {
	return int32(callN(symReportExportExcel, report, uintptr(output)))
}

func reportPreviewJSON(report uintptr, output unsafe.Pointer) int32 {
	return int32(callN(symReportPreviewJSON, report, uintptr(output)))
}

func reportExportPDFSigned(report uintptr, pkcs12 unsafe.Pointer, pkcs12Len uintptr, password unsafe.Pointer, passwordLen uintptr, output unsafe.Pointer) int32 {
	return int32(callN(symReportExportPDFSigned,
		report, uintptr(pkcs12), pkcs12Len, uintptr(password), passwordLen, uintptr(output)))
}

func bufferFree(output unsafe.Pointer) {
	callN(symBufferFree, uintptr(output))
}

// lastErrorMessage returns the native error text, or nil when there is none.
func lastErrorMessage() unsafe.Pointer {
	return pointerFromAddr(callN(symLastErrorMessage))
}
