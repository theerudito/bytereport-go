package bytereport

import "testing"

func TestABIVersion(t *testing.T) {
	version := ABIVersion()
	if version != 6 {
		t.Fatalf("ABIVersion() = %d, want 6", version)
	}
}
