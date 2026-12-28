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
// native/include/bytereport_ffi/bytereport_ffi.h (ABI version 5); handles are opaque addresses.
var (
	symAbiVersion               uintptr
	symReportNew                uintptr
	symReportLoadReport         uintptr
	symReportFree               uintptr
	symReportSetVariables       uintptr
	symReportClearVariables     uintptr
	symReportSetVariable        uintptr
	symReportSetDataSourceJSON  uintptr
	symReportSetDataSourcesJSON uintptr
	symReportClearData          uintptr
	symReportExportToPDF        uintptr
	symReportExportToExcel      uintptr
	symBufferFree               uintptr
	symLastErrorMessage         uintptr

	// Optional: older native libraries lack them, and the calls then return an error.
	symReportSetSignatureFromByte   uintptr
	symReportSetSignatureFromString uintptr
	symReportSetLicence             uintptr
	symReportSetLicenceFromFile     uintptr
	symReportLayoutJSON             uintptr
)

// Native names of the optional functions, also used in "not supported" errors.
const (
	nameSetSignatureFromByte   = "bytereport_report_set_signature_component_from_byte"
	nameSetSignatureFromString = "bytereport_report_set_signature_component_from_string"
	nameSetLicence             = "bytereport_report_set_licence"
	nameSetLicenceFromFile     = "bytereport_report_set_licence_from_file"
	nameLayoutJSON             = "bytereport_report_layout_json"
)

// byteReportSignatureComponent mirrors ByteReportSignatureComponent from bytereport_ffi.h.
type byteReportSignatureComponent struct {
	name           unsafe.Pointer
	nameLen        uintptr
	certificate    unsafe.Pointer
	certificateLen uintptr
	password       unsafe.Pointer
	passwordLen    uintptr
}

// bindSymbols resolves every function the adapter uses. A missing symbol means the library
// does not match this module, and is reported as an error instead of a crash.
func bindSymbols(lib uintptr) error {
	symbols := []struct {
		address *uintptr
		name    string
	}{
		{&symAbiVersion, "bytereport_abi_version"},
		{&symReportNew, "bytereport_report_new"},
		{&symReportLoadReport, "bytereport_report_load_report"},
		{&symReportFree, "bytereport_report_free"},
		{&symReportSetVariables, "bytereport_report_set_variables"},
		{&symReportClearVariables, "bytereport_report_clear_variables"},
		{&symReportSetVariable, "bytereport_report_set_variable"},
		{&symReportSetDataSourceJSON, "bytereport_report_set_data_source_from_json"},
		{&symReportSetDataSourcesJSON, "bytereport_report_set_data_sources_from_json"},
		{&symReportClearData, "bytereport_report_clear_data"},
		{&symReportExportToPDF, "bytereport_report_export_to_pdf"},
		{&symReportExportToExcel, "bytereport_report_export_to_excel"},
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
	bindOptionalSymbols(lib)
	return nil
}

// bindOptionalSymbols resolves functions that may be missing from an older build of the
// current ABI. Such a library still loads; only the calls that need them fail.
func bindOptionalSymbols(lib uintptr) {
	optional := []struct {
		address *uintptr
		name    string
	}{
		{&symReportSetSignatureFromByte, nameSetSignatureFromByte},
		{&symReportSetSignatureFromString, nameSetSignatureFromString},
		{&symReportSetLicence, nameSetLicence},
		{&symReportSetLicenceFromFile, nameSetLicenceFromFile},
		{&symReportLayoutJSON, nameLayoutJSON},
	}
	for _, symbol := range optional {
		if address, err := lookupSymbol(lib, symbol.name); err == nil {
			*symbol.address = address
		}
	}
}

// pointerFromAddr turns a native address into an unsafe.Pointer. The address always comes
// from the native library itself, never from Go memory.
func pointerFromAddr(address uintptr) unsafe.Pointer {
	return *(*unsafe.Pointer)(unsafe.Pointer(&address))
}

func abiVersion() uint32 {
	return uint32(callN(symAbiVersion))
}

func reportNew() uintptr {
	return callN(symReportNew)
}

func reportFree(report uintptr) {
	callN(symReportFree, report)
}

func reportLoadReport(report uintptr, template unsafe.Pointer, templateLen uintptr) int32 {
	return int32(callN(symReportLoadReport, report, uintptr(template), templateLen))
}

func reportSetVariables(report uintptr, json unsafe.Pointer, jsonLen uintptr) int32 {
	return int32(callN(symReportSetVariables, report, uintptr(json), jsonLen))
}

func reportClearVariables(report uintptr) int32 {
	return int32(callN(symReportClearVariables, report))
}

func reportSetVariable(report uintptr, name unsafe.Pointer, nameLen uintptr, json unsafe.Pointer, jsonLen uintptr) int32 {
	return int32(callN(symReportSetVariable, report, uintptr(name), nameLen, uintptr(json), jsonLen))
}

func reportSetDataSourceJSON(report uintptr, name unsafe.Pointer, nameLen uintptr, json unsafe.Pointer, jsonLen uintptr) int32 {
	return int32(callN(symReportSetDataSourceJSON, report, uintptr(name), nameLen, uintptr(json), jsonLen))
}

func reportSetDataSourcesJSON(report, count uintptr, names, nameLens, jsons, jsonLens unsafe.Pointer) int32 {
	return int32(callN(symReportSetDataSourcesJSON, report, count,
		uintptr(names), uintptr(nameLens), uintptr(jsons), uintptr(jsonLens)))
}

func reportClearData(report uintptr) int32 {
	return int32(callN(symReportClearData, report))
}

func reportExportToPDF(report uintptr, output unsafe.Pointer) int32 {
	return int32(callN(symReportExportToPDF, report, uintptr(output)))
}

func reportExportToExcel(report uintptr, output unsafe.Pointer) int32 {
	return int32(callN(symReportExportToExcel, report, uintptr(output)))
}

func reportLayoutJSON(symbol, report uintptr, output unsafe.Pointer) int32 {
	return int32(callN(symbol, report, uintptr(output)))
}

func reportSetSignatureComponents(symbol, report uintptr, items unsafe.Pointer, count uintptr) int32 {
	return int32(callN(symbol, report, uintptr(items), count))
}

func reportSetLicence(symbol, report uintptr, data unsafe.Pointer, dataLen uintptr) int32 {
	return int32(callN(symbol, report, uintptr(data), dataLen))
}

func bufferFree(output unsafe.Pointer) {
	callN(symBufferFree, uintptr(output))
}

// lastErrorMessage returns the native error text, or nil when there is none.
func lastErrorMessage() unsafe.Pointer {
	return pointerFromAddr(callN(symLastErrorMessage))
}
