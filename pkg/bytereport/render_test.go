package bytereport

import (
	"bytes"
	"strings"
	"testing"
)

func TestRenderRejectsEmptyReport(t *testing.T) {
	_, err := Render(Request{})
	if err == nil || err.Error() != "bytereport: report input is empty" {
		t.Fatalf("expected empty report error, got %v", err)
	}
}

func TestRenderProducesPDF(t *testing.T) {
	report := []byte(`<Report><Component kind="Text" text="Go" x="1" y="1" w="5" h="0.5"/></Report>`)
	pdf, err := Render(Request{Report: report, Data: []byte(`{}`)})
	if err != nil {
		if strings.Contains(err.Error(), "native ByteReport FFI is unavailable") {
			t.Skip("native FFI is unavailable")
		}
		t.Fatalf("render failed: %v", err)
	}
	if !bytes.HasPrefix(pdf, []byte("%PDF-1.4")) {
		t.Fatalf("unexpected PDF header: %q", pdf[:min(len(pdf), 8)])
	}
}

func TestRenderProducesNativeChart(t *testing.T) {
	report := []byte(`<Report><Component kind="Chart" chartType="Column" values="[1,3,2]" label="Sales" x="1" y="1" w="6" h="4"/></Report>`)
	pdf, err := Render(Request{Report: report})
	if err != nil {
		if strings.Contains(err.Error(), "native ByteReport FFI is unavailable") {
			t.Skip("native FFI is unavailable")
		}
		t.Fatalf("chart render failed: %v", err)
	}
	if !bytes.HasPrefix(pdf, []byte("%PDF-1.4")) {
		t.Fatalf("unexpected PDF header: %q", pdf[:min(len(pdf), 8)])
	}
	if !strings.Contains(pdfText(pdf), " re f") {
		t.Fatal("expected chart bar paths in PDF")
	}
}

func TestRenderRejectsNonObjectVariables(t *testing.T) {
	report := []byte(`<Report><Bands/></Report>`)
	pdf, err := Render(Request{
		Report:    report,
		Variables: []byte(`["invalid"]`),
	})
	if err == nil {
		t.Fatal("expected non-object variables to fail")
	}
	if strings.Contains(err.Error(), "native ByteReport FFI is unavailable") {
		t.Skip("native FFI is unavailable")
	}
	if err.Error() != "bytereport: invalid JSON data: variables must be a JSON object" {
		t.Fatalf("unexpected variables error: %v", err)
	}
	if pdf != nil {
		t.Fatalf("expected no PDF on validation failure, got %d bytes", len(pdf))
	}
}

func TestRenderKeepsDataAndVariablesSeparate(t *testing.T) {
	report := []byte(`<Report><Band kind="Data Band" bind="{items}" x="1" y="1" w="8" h="1"><Component kind="Text" bind="{items.name}" x="1" y="1" w="5" h="0.5"/><Component kind="Text" bind="{company}" x="1" y="2" w="5" h="0.5"/></Band></Report>`)
	pdf, err := Render(Request{
		Report:    report,
		Data:      []byte(`{"items":[{"name":"Go data"}]}`),
		Variables: []byte(`{"company":"Go variable"}`),
	})
	if err != nil {
		if strings.Contains(err.Error(), "native ByteReport FFI is unavailable") {
			t.Skip("native FFI is unavailable")
		}
		t.Fatalf("render failed: %v", err)
	}
	if !bytes.HasPrefix(pdf, []byte("%PDF-1.4")) {
		t.Fatalf("unexpected PDF header: %q", pdf[:min(len(pdf), 8)])
	}
	text := pdfText(pdf)
	if !strings.Contains(text, "Go data") || !strings.Contains(text, "Go variable") {
		t.Fatalf("expected separate data and variable values in PDF")
	}
}

// An unsupported QR paints its error in place instead of failing the export (S10).
func TestRenderPaintsAnUnsupportedQRInPlace(t *testing.T) {
	report := []byte(`<Report><Component kind="Bar Code" bar_code_type="QR" title="123" x="1" y="1" w="1" h="1"/></Report>`)
	pdf, err := Render(Request{Report: report})
	skipWithoutNative(t, err)
	if err != nil {
		t.Fatalf("render failed: %v", err)
	}
	if !strings.HasPrefix(string(pdf), "%PDF-1.4") {
		t.Fatal("expected a PDF")
	}
}

func min(left, right int) int {
	if left < right {
		return left
	}
	return right
}
