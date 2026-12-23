//go:build linux && amd64

package native

import _ "embed"

const fileName = "libbytereport_ffi.so"

//go:embed linux_amd64/libbytereport_ffi.so
var library []byte
