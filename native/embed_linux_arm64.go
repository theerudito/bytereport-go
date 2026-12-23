//go:build linux && arm64

package native

import _ "embed"

const fileName = "libbytereport_ffi.so"

//go:embed linux_arm64/libbytereport_ffi.so
var library []byte
