//go:build darwin && arm64

package native

import _ "embed"

const fileName = "libbytereport_ffi.dylib"

//go:embed darwin_arm64/libbytereport_ffi.dylib
var library []byte
