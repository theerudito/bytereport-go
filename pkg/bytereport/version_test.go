package bytereport

import (
	"strings"
	"testing"
)

func TestABIVersion(t *testing.T) {
	version := ABIVersion()
	if version == 0 {
		_, err := Render(Request{Report: []byte(`<Report/>`)})
		if err != nil && strings.Contains(err.Error(), "native ByteReport FFI is unavailable") {
			t.Skip("native FFI is unavailable")
		}
	}
	if version != 1 {
		t.Fatalf("ABIVersion() = %d, want 1", version)
	}
}
