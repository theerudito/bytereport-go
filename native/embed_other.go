//go:build !((windows && amd64) || (linux && (amd64 || arm64)) || (darwin && (amd64 || arm64)))

package native

// No native library is embedded for this platform.
const fileName = ""

var library []byte
