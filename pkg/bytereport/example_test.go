package bytereport_test

import (
	"bytes"
	"fmt"

	"github.com/theerudito/bytereport-go/pkg/bytereport"
)

// ExampleRender shows the smallest useful call: a report in, a PDF out.
//
// It has no output comment on purpose. Running it requires the native library
// built by scripts/build-native.sh, so it is compiled by `go test` but not
// executed. The behavior is covered by the tests in render_test.go.
func ExampleRender() {
	report := []byte(`<Report><Component kind="Text" text="Hello" x="1" y="1" w="5" h="0.5"/></Report>`)

	pdf, err := bytereport.Render(bytereport.Request{Report: report})
	if err != nil {
		fmt.Println("render failed:", err)
		return
	}
	if bytes.HasPrefix(pdf, []byte("%PDF-1.4")) {
		fmt.Println("PDF produced")
	}
}

// ExampleRender_withData renders a Data Band bound to a JSON array. Data and
// Variables are separate inputs, so a report can read both.
func ExampleRender_withData() {
	report := []byte(`<Report><Band kind="Data Band" bind="{items}" x="1" y="1" w="8" h="1">` +
		`<Component kind="Text" bind="{items.name}" x="1" y="1" w="5" h="0.5"/></Band></Report>`)

	pdf, err := bytereport.Render(bytereport.Request{
		Report:    report,
		Data:      []byte(`{"items":[{"name":"Alpha"},{"name":"Beta"}]}`),
		Variables: []byte(`{"company":"ByteReport"}`),
	})
	if err != nil {
		fmt.Println("render failed:", err)
		return
	}
	fmt.Println("bytes:", len(pdf) > 0)
}

// ExampleABIVersion reports the C ABI version the linked library implements.
func ExampleABIVersion() {
	fmt.Println(bytereport.ABIVersion() >= 1)
}
