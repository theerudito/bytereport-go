// Package native embeds the ByteReport native library for each supported platform.
//
// Each platform file embeds exactly one library with go:embed, selected by build tags,
// so a build only contains the library for its own GOOS and GOARCH.
package native

// Library returns the file name the native library must be written under, and its bytes.
// Both are empty on platforms without an embedded library.
func Library() (name string, data []byte) {
	return fileName, library
}
