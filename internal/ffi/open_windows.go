//go:build windows

package ffi

import (
	"fmt"
	"syscall"
)

// openLibrary loads the DLL by its absolute path. purego has no Dlopen on Windows, so the
// standard LoadLibrary is used; purego then binds the symbols through the same handle.
func openLibrary(path string) (uintptr, error) {
	handle, err := syscall.LoadLibrary(path)
	if err != nil {
		return 0, fmt.Errorf("load native library %s: %w", path, err)
	}
	return uintptr(handle), nil
}
