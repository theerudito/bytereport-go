package bytereport

import (
	"bytes"
	"strings"
	"testing"
)

// skipWithoutNative skips a test only when the native library is not available.
func skipWithoutNative(t *testing.T, err error) {
	t.Helper()
	if err != nil && strings.Contains(err.Error(), "native ByteReport FFI is unavailable") {
		t.Skip("native FFI is unavailable")
	}
}

const itemsTemplate = `<Report><Bands>
  <Band kind="Data Band" bind="{@detalles}" x="1" y="1" w="10" h="1">
    <Component kind="Text" bind="{@detalles.razonsocial}" x="1" y="1" w="5" h="0.2"/>
  </Band>
  <Band kind="Title Band" x="1" y="1" w="10" h="1">
    <Component kind="Text" bind="{region}" x="1" y="1" w="5" h="0.2"/>
  </Band>
</Bands></Report>`

func TestNewReportRejectsEmptyTemplate(t *testing.T) {
	_, err := NewReport(nil)
	if err == nil || err.Error() != "bytereport: report input is empty" {
		t.Fatalf("expected empty template error, got %v", err)
	}
}

func TestVariableIsPrintedInThePDF(t *testing.T) {
	report, err := NewReport([]byte(itemsTemplate))
	skipWithoutNative(t, err)
	if err != nil {
		t.Fatalf("NewReport failed: %v", err)
	}
	defer report.Close()

	if err := report.SetVariable("region", "Norte"); err != nil {
		t.Fatalf("SetVariable failed: %v", err)
	}
	pdf, err := report.ExportPDF()
	if err != nil {
		t.Fatalf("PDF failed: %v", err)
	}
	if !bytes.HasPrefix(pdf, []byte("%PDF-1.4")) || !strings.Contains(pdfText(pdf), "(Norte) Tj") {
		t.Fatal("expected the variable in the PDF")
	}
}

func TestRootDataFeedsTheBindings(t *testing.T) {
	report, err := NewReport([]byte(itemsTemplate))
	skipWithoutNative(t, err)
	if err != nil {
		t.Fatalf("NewReport failed: %v", err)
	}
	defer report.Close()

	if err := report.SetDataJSON([]byte(`{"detalles":[{"razonsocial":"Uno"}]}`)); err != nil {
		t.Fatalf("SetDataJSON failed: %v", err)
	}
	pdf, err := report.ExportPDF()
	if err != nil {
		t.Fatalf("PDF failed: %v", err)
	}
	if !strings.Contains(pdfText(pdf), "(Uno) Tj") {
		t.Fatal("expected the row value in the PDF")
	}
}

func TestExcelIsAZipWorkbook(t *testing.T) {
	report, err := NewReport([]byte(itemsTemplate))
	skipWithoutNative(t, err)
	if err != nil {
		t.Fatalf("NewReport failed: %v", err)
	}
	defer report.Close()
	if err := report.SetDataJSON([]byte(`{"detalles":[{"razonsocial":"Uno"}]}`)); err != nil {
		t.Fatalf("SetDataJSON failed: %v", err)
	}

	workbook, err := report.ExportExcel()
	if err != nil {
		t.Fatalf("Excel failed: %v", err)
	}
	if !bytes.HasPrefix(workbook, []byte("PK")) {
		t.Fatalf("expected a zip workbook, got %q", workbook[:min(len(workbook), 4)])
	}
}

func TestPreviewDecodesTheRenderedItems(t *testing.T) {
	report, err := NewReport([]byte(itemsTemplate))
	skipWithoutNative(t, err)
	if err != nil {
		t.Fatalf("NewReport failed: %v", err)
	}
	defer report.Close()
	if err := report.SetDataJSON([]byte(`{"detalles":[{"razonsocial":"Uno"}]}`)); err != nil {
		t.Fatalf("SetDataJSON failed: %v", err)
	}

	preview, err := report.Preview()
	if err != nil {
		t.Fatalf("Preview failed: %v", err)
	}
	if len(preview.Pages) != 1 || preview.Pages[0].Width < 500 {
		t.Fatalf("expected one A4 page, got %+v", preview.Pages)
	}
	found := false
	for _, item := range preview.Pages[0].Items {
		if item.Type == "text" && item.Text == "Uno" {
			found = true
		}
	}
	if !found {
		t.Fatal("expected the row text as a text item")
	}
}

func TestCloseIsSafeToRepeat(t *testing.T) {
	report, err := NewReport([]byte(itemsTemplate))
	skipWithoutNative(t, err)
	if err != nil {
		t.Fatalf("NewReport failed: %v", err)
	}
	report.Close()
	report.Close()

	if _, err := report.ExportPDF(); err == nil {
		t.Fatal("a closed report must not export")
	}
}

func TestSetVariablesTakesOneMap(t *testing.T) {
	report, err := NewReport([]byte(itemsTemplate))
	skipWithoutNative(t, err)
	if err != nil {
		t.Fatalf("NewReport failed: %v", err)
	}
	defer report.Close()

	if err := report.SetVariables(map[string]any{"region": "Norte"}); err != nil {
		t.Fatalf("SetVariables failed: %v", err)
	}
	pdf, err := report.ExportPDF()
	if err != nil {
		t.Fatalf("ExportPDF failed: %v", err)
	}
	if !strings.Contains(pdfText(pdf), "(Norte) Tj") {
		t.Fatal("expected the variable from the map in the PDF")
	}
}

func TestSetVariablesJSONRefusesAnythingButAnObject(t *testing.T) {
	report, err := NewReport([]byte(itemsTemplate))
	skipWithoutNative(t, err)
	if err != nil {
		t.Fatalf("NewReport failed: %v", err)
	}
	defer report.Close()

	if err := report.SetVariablesJSON([]byte(`["Norte"]`)); err == nil {
		t.Fatal("an array must be refused")
	}
}

func TestClearDataThenNewDataPrintsOnlyTheNewRows(t *testing.T) {
	report, err := NewReport([]byte(documentTemplate))
	skipWithoutNative(t, err)
	if err != nil {
		t.Fatalf("NewReport failed: %v", err)
	}
	defer report.Close()

	if err := report.SetDataJSON([]byte(`{"detalles":[{"razonsocial":"Viejo"}]}`)); err != nil {
		t.Fatalf("SetDataJSON failed: %v", err)
	}
	if err := report.ClearData(); err != nil {
		t.Fatalf("ClearData failed: %v", err)
	}
	if err := report.SetDataJSON([]byte(`{"detalles":[{"razonsocial":"Nuevo"}]}`)); err != nil {
		t.Fatalf("SetDataJSON failed: %v", err)
	}
	pdf, err := report.ExportPDF()
	if err != nil {
		t.Fatalf("ExportPDF failed: %v", err)
	}
	if !strings.Contains(pdfText(pdf), "(Nuevo) Tj") || strings.Contains(pdfText(pdf), "(Viejo) Tj") {
		t.Fatal("expected only the new rows after ClearData")
	}
}

const documentTemplate = `<Report><Bands>
  <Band kind="Data Band" bind="{@detalles}" x="1" y="1" w="8" h="1"><Component kind="Text" bind="{@detalles.razonsocial}" x="1" y="1" w="5" h="0.2"/></Band>
</Bands></Report>`
