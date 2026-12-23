//go:build windows && amd64

package native

import _ "embed"

const fileName = "bytereport_ffi.dll"

//go:embed windows_amd64/bytereport_ffi.dll
var library []byte
