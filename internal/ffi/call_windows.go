//go:build windows

package ffi

import (
	"fmt"
	"syscall"
)

// openLibrary loads the DLL by its absolute path with the standard LoadLibrary.
func openLibrary(path string) (uintptr, error) {
	handle, err := syscall.LoadLibrary(path)
	if err != nil {
		return 0, fmt.Errorf("load native library %s: %w", path, err)
	}
	return uintptr(handle), nil
}

// lookupSymbol returns the address of an exported function.
func lookupSymbol(lib uintptr, name string) (uintptr, error) {
	address, err := syscall.GetProcAddress(syscall.Handle(lib), name)
	if err != nil {
		return 0, fmt.Errorf("symbol %s: %w", name, err)
	}
	return address, nil
}

// callN calls the native function at fn with integer-class arguments.
func callN(fn uintptr, args ...uintptr) uintptr {
	result, _, _ := syscall.SyscallN(fn, args...)
	return result
}
