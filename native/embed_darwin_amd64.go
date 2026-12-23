//go:build darwin && amd64

package native

import _ "embed"

const fileName = "libbytereport_ffi.dylib"

//go:embed darwin_amd64/libbytereport_ffi.dylib
var library []byte
