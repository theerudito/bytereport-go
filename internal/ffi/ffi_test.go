//go:build windows || linux || darwin

package ffi

import "testing"

// The embedded library must match the ABI version this module was written against.
func TestEmbeddedLibraryMatchesABIVersion(t *testing.T) {
	if err := load(); err != nil {
		t.Fatalf("embedded native library did not load: %v", err)
	}
	if got := ABIVersion(); got != 5 {
		t.Fatalf("ABIVersion() = %d, want 5", got)
	}
}
