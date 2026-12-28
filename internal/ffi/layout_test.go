//go:build windows || linux || darwin

package ffi

import "testing"

// odd/tasks/engine-layout-preview.md S3: bytereport_report_layout_json is an optional symbol; a
// library without it still loads and the layout call returns the rebuild error.
func TestLayoutJSONWithoutTheSymbolAsksForARebuild(t *testing.T) {
	report, message := NewReport()
	if message != "" {
		t.Fatal(message)
	}
	defer FreeReport(report)
	saved := symReportLayoutJSON
	if saved == 0 {
		t.Fatal("the embedded library must export bytereport_report_layout_json")
	}
	symReportLayoutJSON = 0
	defer func() { symReportLayoutJSON = saved }()

	data, message := ReportLayoutJSON(report)
	want := "native ByteReport library does not provide bytereport_report_layout_json; rebuild it with scripts/build-native.sh"
	if data != nil || message != want {
		t.Fatalf("ReportLayoutJSON = %q, %q; want nil, %q", data, message, want)
	}
	if data, message := ReportLayoutJSON(Report{}); data != nil || message != "report is not initialized" {
		t.Fatalf("zero report = %q, %q", data, message)
	}
}
