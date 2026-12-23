//go:build windows || linux || darwin

package ffi

import (
	"fmt"
	"unsafe"

	"github.com/ebitengine/purego"
)

// byteReportBuffer mirrors ByteReportBuffer from bytereport_ffi.h.
type byteReportBuffer struct {
	data     unsafe.Pointer
	length   uintptr
	capacity uintptr
}

// Function pointers bound to the native library by bindSymbols. Signatures follow
// native/include/bytereport_ffi/bytereport_ffi.h; handles are opaque pointers.
var (
	abiVersion              func() uint32
	renderHeadless          func(report unsafe.Pointer, reportLen uintptr, data unsafe.Pointer, dataLen uintptr, variables unsafe.Pointer, variablesLen uintptr, output unsafe.Pointer) int32
	reportNew               func(template unsafe.Pointer, templateLen uintptr) uintptr
	reportFree              func(report uintptr)
	reportSetVariablesJSON  func(report uintptr, json unsafe.Pointer, jsonLen uintptr) int32
	reportSetVariable       func(report uintptr, name unsafe.Pointer, nameLen uintptr, json unsafe.Pointer, jsonLen uintptr) int32
	reportSetDataJSON       func(report uintptr, data unsafe.Pointer, dataLen uintptr) int32
	reportAddDataSourceJSON func(report uintptr, name unsafe.Pointer, nameLen uintptr, data unsafe.Pointer, dataLen uintptr) int32
	reportClearData         func(report uintptr) int32
	reportExportPDF         func(report uintptr, output unsafe.Pointer) int32
	reportExportExcel       func(report uintptr, output unsafe.Pointer) int32
	reportPreviewJSON       func(report uintptr, output unsafe.Pointer) int32
	reportExportPDFSigned   func(report uintptr, pkcs12 unsafe.Pointer, pkcs12Len uintptr, password unsafe.Pointer, passwordLen uintptr, output unsafe.Pointer) int32
	bufferFree              func(output unsafe.Pointer)
	lastErrorMessage        func() unsafe.Pointer
)

// bindSymbols resolves every function the adapter uses. A missing symbol means the library
// does not match this module, and is reported as an error instead of a crash.
func bindSymbols(handle uintptr) (err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("native ByteReport library does not match this module: %v", recovered)
		}
	}()
	purego.RegisterLibFunc(&abiVersion, handle, "bytereport_abi_version")
	purego.RegisterLibFunc(&renderHeadless, handle, "bytereport_render_headless")
	purego.RegisterLibFunc(&reportNew, handle, "bytereport_report_new")
	purego.RegisterLibFunc(&reportFree, handle, "bytereport_report_free")
	purego.RegisterLibFunc(&reportSetVariablesJSON, handle, "bytereport_report_set_variables_json")
	purego.RegisterLibFunc(&reportSetVariable, handle, "bytereport_report_set_variable")
	purego.RegisterLibFunc(&reportSetDataJSON, handle, "bytereport_report_set_data_json")
	purego.RegisterLibFunc(&reportAddDataSourceJSON, handle, "bytereport_report_add_data_source_json")
	purego.RegisterLibFunc(&reportClearData, handle, "bytereport_report_clear_data")
	purego.RegisterLibFunc(&reportExportPDF, handle, "bytereport_report_export_pdf")
	purego.RegisterLibFunc(&reportExportExcel, handle, "bytereport_report_export_excel")
	purego.RegisterLibFunc(&reportPreviewJSON, handle, "bytereport_report_preview_json")
	purego.RegisterLibFunc(&reportExportPDFSigned, handle, "bytereport_report_export_pdf_signed")
	purego.RegisterLibFunc(&bufferFree, handle, "bytereport_buffer_free")
	purego.RegisterLibFunc(&lastErrorMessage, handle, "bytereport_last_error_message")
	return nil
}
