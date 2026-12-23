//go:build linux || darwin

package ffi

import (
	"fmt"

	"github.com/ebitengine/purego"
)

// openLibrary loads the shared library by its absolute path, without cgo.
func openLibrary(path string) (uintptr, error) {
	handle, err := purego.Dlopen(path, purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		return 0, fmt.Errorf("load native library %s: %w", path, err)
	}
	return handle, nil
}
