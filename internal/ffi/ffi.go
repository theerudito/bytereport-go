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

// ReportLayoutJSON returns the report's page layout as the native UTF-8 JSON (optional symbol).
func ReportLayoutJSON(report Report) ([]byte, string) {
	if report.handle == 0 {
		return nil, "report is not initialized"
	}
	if symReportLayoutJSON == 0 {
		return nil, unsupportedSymbol(nameLayoutJSON)
	}
	var output byteReportBuffer
	status := reportLayoutJSON(symReportLayoutJSON, report.handle, unsafe.Pointer(&output))
	return takeBuffer(status, &output, "layout failed")
}

// ReportSetSignatureComponentFromByte signs the named Digital Signature components with
// PKCS#12 certificate bytes.
func ReportSetSignatureComponentFromByte(report Report, items []SignatureItem) string {
	return setSignatureComponents(report, symReportSetSignatureFromByte, nameSetSignatureFromByte, items)
}

// ReportSetSignatureComponentFromString signs the named Digital Signature components with
// base64 certificate text (passed as its UTF-8 bytes).
func ReportSetSignatureComponentFromString(report Report, items []SignatureItem) string {
	return setSignatureComponents(report, symReportSetSignatureFromString, nameSetSignatureFromString, items)
}

// ReportSetLicence checks the product licence against the licence attribute of the template's <Key licence="..."/>.
func ReportSetLicence(report Report, licence string) string {
	return setLicence(report, symReportSetLicence, nameSetLicence, []byte(licence))
}

// ReportSetLicenceFromFile checks the product licence read from .licence file bytes.
func ReportSetLicenceFromFile(report Report, data []byte) string {
	return setLicence(report, symReportSetLicenceFromFile, nameSetLicenceFromFile, data)
}

func setLicence(report Report, symbol uintptr, name string, data []byte) string {
	if report.handle == 0 {
		return "report is not initialized"
	}
	if symbol == 0 {
		return unsupportedSymbol(name)
	}
	status := reportSetLicence(symbol, report.handle, bytesPtr(data), uintptr(len(data)))
	runtime.KeepAlive(data)
	return statusMessage(report, status, "licence could not be checked")
}

// setSignatureComponents builds the native array in Go memory. The array holds pointers to
// other Go memory, so everything the native side reads is pinned for the duration of the call.
func setSignatureComponents(report Report, symbol uintptr, name string, items []SignatureItem) string {
	if report.handle == 0 {
		return "report is not initialized"
	}
	if symbol == 0 {
		return unsupportedSymbol(name)
	}
	natives, owned := nativeSignatureItems(items)
	defer owned.unpin()
	// Runs before unpin: the credential copies are wiped once the native call has returned.
	defer owned.wipe()
	var array unsafe.Pointer
	if len(natives) > 0 {
		owned.pinner.Pin(&natives[0])
		array = unsafe.Pointer(&natives[0])
	}
	status := reportSetSignatureComponents(symbol, report.handle, array, uintptr(len(natives)))
	runtime.KeepAlive(natives)
	runtime.KeepAlive(items)
	return statusMessage(report, status, "signature components could not be set")
}

// callMemory is the Go memory a native call reads: pinned for the call, and the credential
// copies made for it (passwords, binding-owned certificates) to wipe after it returns.
type callMemory struct {
	pinner  runtime.Pinner
	secrets [][]byte
}

func (m *callMemory) wipe() {
	for _, secret := range m.secrets {
		clear(secret)
	}
}

func (m *callMemory) unpin() {
	m.pinner.Unpin()
}

// nativeSignatureItems builds the native items, pinning every byte slice they point to.
func nativeSignatureItems(items []SignatureItem) ([]byteReportSignatureComponent, *callMemory) {
	memory := &callMemory{}
	natives := make([]byteReportSignatureComponent, len(items))
	for index, item := range items {
		nameBytes := []byte(item.Name)
		passwordBytes := []byte(item.Password)
		memory.secrets = append(memory.secrets, passwordBytes)
		if item.OwnsCertificate {
			memory.secrets = append(memory.secrets, item.Certificate)
		}
		natives[index] = byteReportSignatureComponent{
			name:           pinnedBytes(&memory.pinner, nameBytes),
			nameLen:        uintptr(len(nameBytes)),
			certificate:    pinnedBytes(&memory.pinner, item.Certificate),
			certificateLen: uintptr(len(item.Certificate)),
			password:       pinnedBytes(&memory.pinner, passwordBytes),
			passwordLen:    uintptr(len(passwordBytes)),
		}
	}
	return natives, memory
}

// pinnedBytes pins a byte slice and returns its first byte, or nil for an empty slice.
func pinnedBytes(pinner *runtime.Pinner, input []byte) unsafe.Pointer {
	if len(input) == 0 {
		return nil
	}
	pinner.Pin(&input[0])
	return unsafe.Pointer(&input[0])
}

func unsupportedSymbol(name string) string {
	return "native ByteReport library does not provide " + name + "; rebuild it with scripts/build-native.sh"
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
