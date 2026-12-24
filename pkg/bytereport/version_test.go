package bytereport

import "testing"

func TestABIVersion(t *testing.T) {
	version := ABIVersion()
	if version != 5 {
		t.Fatalf("ABIVersion() = %d, want 5", version)
	}
}
