package bytereport

import "github.com/theerudito/bytereport-go/internal/ffi"

// ABIVersion returns the native ByteReport ABI version.
func ABIVersion() uint32 {
	return ffi.ABIVersion()
}
