package bytereport_test

import (
	"fmt"

	"github.com/theerudito/bytereport-go/pkg/bytereport"
)

// ExampleByteReport_ExportToPDF shows the basic flow: create, load a template, set data, export.
//
// It has no output comment on purpose: running it needs the native library. The behavior is
// covered by the tests in report_test.go.
func ExampleByteReport_ExportToPDF() {
	report := bytereport.NewByteReport()
	defer report.Close()

	template := []byte(`<Report><Component kind="Text" text="Hello" x="1" y="1" w="5" h="0.5"/></Report>`)
	if err := report.LoadReport(template); err != nil {
		fmt.Println("load failed:", err)
		return
	}
	pdf, err := report.ExportToPDF()
	if err != nil {
		fmt.Println("export failed:", err)
		return
	}
	fmt.Println("pdf bytes:", len(pdf) > 0)
}

// ExampleABIVersion reports the C ABI version the linked library implements.
func ExampleABIVersion() {
	fmt.Println(bytereport.ABIVersion() > 0)
	// Output:
	// true
}
