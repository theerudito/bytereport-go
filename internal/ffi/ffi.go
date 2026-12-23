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

func ABIVersion() uint32 {
	return uint32(C.bytereport_abi_version())
}

func Render(report, data, variables []byte) ([]byte, string) {
	cReport, reportLen := copyToC(report)
	defer freeC(cReport)
	cData, dataLen := copyToC(data)
	defer freeC(cData)
	cVariables, variablesLen := copyToC(variables)
	defer freeC(cVariables)

	var output C.ByteReportBuffer
	status := C.bytereport_render_headless(
		(*C.uint8_t)(cReport),
		reportLen,
		(*C.uint8_t)(cData),
		dataLen,
		(*C.uint8_t)(cVariables),
		variablesLen,
		&output,
	)
	if status != C.BYTEREPORT_OK {
		message := C.bytereport_last_error_message()
		if message == nil {
			return nil, "native rendering failed without an error message"
		}
		return nil, C.GoString(message)
	}
	defer C.bytereport_buffer_free(&output)

	native := unsafe.Slice((*byte)(unsafe.Pointer(output.data)), output.len)
	return append([]byte(nil), native...), ""
}

func copyToC(input []byte) (unsafe.Pointer, C.size_t) {
	if len(input) == 0 {
		return nil, 0
	}
	return C.CBytes(input), C.size_t(len(input))
}

func freeC(pointer unsafe.Pointer) {
	if pointer != nil {
		C.free(pointer)
	}
}
