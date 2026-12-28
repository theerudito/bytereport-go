package bytereport

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const itemsTemplate = `<Report><Bands>
  <Band kind="Data Band" bind="{@detalles}" x="1" y="1" w="10" h="1">
    <Component kind="Text" bind="{@detalles.razonsocial}" x="1" y="1" w="300" h="0.2"/>
  </Band>
  <Band kind="Title Band" x="1" y="1" w="10" h="1">
    <Component kind="Text" bind="{region}" x="1" y="1" w="300" h="0.2"/>
  </Band>
</Bands></Report>`

const namedSourcesTemplate = `<Report version="1.0.2"><Bands>
<Band kind="Data Band" bind="{orders}" x="1" y="1" w="10" h="1"><Component kind="Text" bind="{orders.name}" x="1" y="1" w="5" h="0.2"/></Band>
<Band kind="Data Band" bind="{customers}" x="1" y="3" w="10" h="1"><Component kind="Text" bind="{customers.name}" x="1" y="3" w="5" h="0.2"/></Band>
</Bands></Report>`

// loadedReport returns a report with template loaded, or fails the test.
func loadedReport(t *testing.T, template string) *ByteReport {
	t.Helper()
	report := NewByteReport()
	if err := report.LoadReport([]byte(template)); err != nil {
		t.Fatal(err)
	}
	return report
}

// exportPDF exports to a temporary file and returns its bytes.
func exportPDF(t *testing.T, report *ByteReport) []byte {
	t.Helper()
	data, err := report.ExportToPDF()
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestEmptyReportRejectsEmptyTemplate(t *testing.T) {
	report := NewByteReport()
	defer report.Close()
	if err := report.LoadReport(nil); err == nil || err.Error() != "bytereport: report input is empty" {
		t.Fatalf("expected empty template error, got %v", err)
	}
}

func TestLifecycleAndReloadKeepsStateOnFailure(t *testing.T) {
	report := loadedReport(t, itemsTemplate)
	defer report.Close()
	if err := report.SetVariable("region", "Previous"); err != nil {
		t.Fatal(err)
	}
	if err := report.LoadReport([]byte("not xml")); err == nil {
		t.Fatal("invalid load succeeded")
	}
	if !strings.Contains(pdfText(exportPDF(t, report)), "(Previous) Tj") {
		t.Fatal("failed load discarded the previous variable")
	}

	if err := report.ClearVariables(); err != nil {
		t.Fatal(err)
	}
	if err := report.SetVariables(map[string]any{"region": "North"}); err != nil {
		t.Fatal(err)
	}
	if err := report.LoadReport([]byte(itemsTemplate)); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(pdfText(exportPDF(t, report)), "(North) Tj") {
		t.Fatal("successful reload retained variables")
	}
}

func TestLoadReportFileKeepsStateOnFailure(t *testing.T) {
	report := NewByteReport()
	defer report.Close()
	templatePath := filepath.Join(t.TempDir(), "report.brp")
	if err := os.WriteFile(templatePath, []byte(itemsTemplate), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := report.LoadReportFile(templatePath); err != nil {
		t.Fatal(err)
	}
	if err := report.SetVariable("region", "Kept"); err != nil {
		t.Fatal(err)
	}
	if err := report.LoadReportFile(templatePath + ".missing"); err == nil {
		t.Fatal("missing template file was accepted")
	}
	if !strings.Contains(pdfText(exportPDF(t, report)), "(Kept) Tj") {
		t.Fatal("failed file load discarded state")
	}
}

func TestNamedSourcesBatchIsAtomicAndSupportsMemoryAndFile(t *testing.T) {
	report := loadedReport(t, namedSourcesTemplate)
	defer report.Close()

	if err := report.SetDataSourcesFromJSON(
		Source{Name: "orders", JSON: []byte(`[{"name":"SQL row"}]`)},
		Source{Name: "customers", JSON: []byte(`[{"name":"Initial customer"}]`)},
	); err != nil {
		t.Fatal(err)
	}
	if err := report.SetDataSourcesFromJSON(
		Source{Name: "orders", JSON: []byte(`[{"name":"Lost"}]`)},
		Source{Name: "customers", JSON: []byte(`{`)},
	); err == nil {
		t.Fatal("invalid batch was accepted")
	}
	printed := pdfText(exportPDF(t, report))
	if !strings.Contains(printed, "(SQL row) Tj") || !strings.Contains(printed, "(Initial customer) Tj") {
		t.Fatal("invalid batch mutated sources")
	}

	filePath := filepath.Join(t.TempDir(), "customers.json")
	if err := os.WriteFile(filePath, []byte(`[{"name":"File customer"}]`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := report.SetDataSourceFromFile("customers", filePath); err != nil {
		t.Fatal(err)
	}
	if err := report.SetDataSourceFromJSON("orders", []byte(`[{"name":"Replacement row"}]`)); err != nil {
		t.Fatal(err)
	}
	printed = pdfText(exportPDF(t, report))
	if !strings.Contains(printed, "(Replacement row) Tj") || !strings.Contains(printed, "(File customer) Tj") ||
		strings.Contains(printed, "(SQL row) Tj") {
		t.Fatalf("named sources did not render as expected")
	}

	xlsx, err := report.ExportToExcel()
	if err != nil || !bytes.HasPrefix(xlsx, []byte("PK")) {
		t.Fatalf("Excel export is not a zip workbook: %v", err)
	}
}

// odd/tasks/single-brain.md T2c: the batch keeps the argument order, so an unqualified binding
// reads the first source given, not the alphabetically first one.
func TestSourcesBatchKeepsTheArgumentOrder(t *testing.T) {
	sales := Source{Name: "Sales", JSON: []byte(`{"detalles":[{"razonsocial":"Sale 1"}]}`)}
	invoices := Source{Name: "Invoices", JSON: []byte(`{"detalles":[{"razonsocial":"Invoice 1"}]}`)}
	for _, tc := range []struct {
		sources         []Source
		printed, absent string
	}{
		{[]Source{sales, invoices}, "(Sale 1) Tj", "Invoice 1"},
		{[]Source{invoices, sales}, "(Invoice 1) Tj", "Sale 1"},
	} {
		report := loadedReport(t, itemsTemplate)
		if err := report.SetDataSourcesFromJSON(tc.sources...); err != nil {
			t.Fatal(err)
		}
		printed := pdfText(exportPDF(t, report))
		report.Close()
		if !strings.Contains(printed, tc.printed) || strings.Contains(printed, tc.absent) {
			t.Fatalf("want %q without %q, got %s", tc.printed, tc.absent, printed)
		}
	}
}

func TestVariableIsPrintedInThePDF(t *testing.T) {
	report := loadedReport(t, itemsTemplate)
	defer report.Close()
	if err := report.SetVariable("region", "Norte"); err != nil {
		t.Fatal(err)
	}
	pdf := exportPDF(t, report)
	if !bytes.HasPrefix(pdf, []byte("%PDF-1.4")) || !strings.Contains(pdfText(pdf), "(Norte) Tj") {
		t.Fatal("expected the variable in the PDF")
	}
}

func TestSetVariablesTakesOneMap(t *testing.T) {
	report := loadedReport(t, itemsTemplate)
	defer report.Close()
	if err := report.SetVariables(map[string]any{"region": "Mapa"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(pdfText(exportPDF(t, report)), "(Mapa) Tj") {
		t.Fatal("map variables were not printed")
	}
}

func TestClearDataThenNewDataPrintsOnlyTheNewRows(t *testing.T) {
	report := loadedReport(t, namedSourcesTemplate)
	defer report.Close()
	if err := report.SetDataSourceFromJSON("orders", []byte(`[{"name":"Old"}]`)); err != nil {
		t.Fatal(err)
	}
	if err := report.ClearData(); err != nil {
		t.Fatal(err)
	}
	if err := report.SetDataSourceFromJSON("orders", []byte(`[{"name":"New"}]`)); err != nil {
		t.Fatal(err)
	}
	printed := pdfText(exportPDF(t, report))
	if strings.Contains(printed, "(Old) Tj") || !strings.Contains(printed, "(New) Tj") {
		t.Fatal("ClearData did not remove the previous rows")
	}
}

func TestCloseIsSafeToRepeat(t *testing.T) {
	report := loadedReport(t, itemsTemplate)
	report.Close()
	report.Close()
	if err := report.ClearData(); err == nil {
		t.Fatal("closed report accepted data")
	}
}
