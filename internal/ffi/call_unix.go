//go:build (linux || darwin) && cgo

package ffi

/*
#cgo linux LDFLAGS: -ldl
#include <dlfcn.h>
#include <stdint.h>
#include <stdlib.h>

typedef uintptr_t (*bytereport_fn)(uintptr_t, uintptr_t, uintptr_t, uintptr_t, uintptr_t, uintptr_t, uintptr_t);

static void *bytereport_open(const char *path) {
	return dlopen(path, RTLD_NOW | RTLD_GLOBAL);
}

static void *bytereport_sym(void *handle, const char *name) {
	return dlsym(handle, name);
}

static const char *bytereport_dlerror(void) {
	const char *message = dlerror();
	return message == NULL ? "unknown dynamic loader error" : message;
}

// Calls a native function with seven integer-class arguments. The ABI passes extra
// arguments harmlessly, so every ByteReport function (at most seven arguments) fits.
static uintptr_t bytereport_call(void *fn, uintptr_t a0, uintptr_t a1, uintptr_t a2,
	uintptr_t a3, uintptr_t a4, uintptr_t a5, uintptr_t a6) {
	return ((bytereport_fn)fn)(a0, a1, a2, a3, a4, a5, a6);
}
*/
import "C"

import (
	"errors"
	"fmt"
	"unsafe"
)

// openLibrary loads the shared library by its absolute path.
func openLibrary(path string) (uintptr, error) {
	cPath := C.CString(path)
	defer C.free(unsafe.Pointer(cPath))
	handle := C.bytereport_open(cPath)
	if handle == nil {
		return 0, fmt.Errorf("load native library %s: %s", path, C.GoString(C.bytereport_dlerror()))
	}
	return uintptr(handle), nil
}

// lookupSymbol returns the address of an exported function.
func lookupSymbol(lib uintptr, name string) (uintptr, error) {
	cName := C.CString(name)
	defer C.free(unsafe.Pointer(cName))
	address := C.bytereport_sym(pointerFromAddr(lib), cName)
	if address == nil {
		return 0, fmt.Errorf("symbol %s: %s", name, C.GoString(C.bytereport_dlerror()))
	}
	return uintptr(address), nil
}

// callN calls the native function at fn with up to seven integer-class arguments.
func callN(fn uintptr, args ...uintptr) uintptr {
	var a [7]uintptr
	copy(a[:], args)
	result := C.bytereport_call(pointerFromAddr(fn),
		C.uintptr_t(a[0]), C.uintptr_t(a[1]), C.uintptr_t(a[2]), C.uintptr_t(a[3]),
		C.uintptr_t(a[4]), C.uintptr_t(a[5]), C.uintptr_t(a[6]))
	return uintptr(result)
}

var errNoCgo = errors.New("the ByteReport native library needs cgo on this platform; build with CGO_ENABLED=1 and a C compiler")
