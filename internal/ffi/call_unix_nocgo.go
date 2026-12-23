//go:build (linux || darwin) && !cgo

package ffi

import "errors"

var errNoCgo = errors.New("the ByteReport native library needs cgo on this platform; build with CGO_ENABLED=1 and a C compiler")

// openLibrary cannot load a shared library without cgo, so it reports why.
func openLibrary(_ string) (uintptr, error) {
	return 0, errNoCgo
}

func lookupSymbol(_ uintptr, _ string) (uintptr, error) {
	return 0, errNoCgo
}

// callN is never reached: without cgo the library never loads.
func callN(_ uintptr, _ ...uintptr) uintptr {
	return 0
}
