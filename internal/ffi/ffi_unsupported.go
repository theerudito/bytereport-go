//go:build !cgo || (!windows && !linux && !darwin)

package ffi

func ABIVersion() uint32 {
	return 0
}

func Render(_, _, _ []byte) ([]byte, string) {
	return nil, "native ByteReport FFI is unavailable on this operating system"
}
