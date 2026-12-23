// Package bytereport provides a Go API for rendering ByteReport reports.
//
// The package calls the GUI-independent Rust engine through bytereport_ffi and
// cgo. It does not launch the ByteReport designer or the bytereport-cli process.
package bytereport
