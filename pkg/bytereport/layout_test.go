package bytereport

import (
	"encoding/json"
	"reflect"
	"testing"
)

// odd/tasks/engine-layout-preview.md S3: Go exposes the engine page layout (the ffi JSON) as
// typed structs and as the raw JSON.
const layoutTemplate = `<Report version="1.0.2"><Bands>
<Band kind="Title Band" x="1" y="1" w="18" h="6">
<Component kind="Text" bind="{region}" x="1" y="1" w="6" h="0.6"/>
<Component kind="Horizontal Line" label="" border_color="[200,0,0]" border_width="1" border_style="Dash" x="28.346" y="85.039" w="85.039" h="2"/>
<Component kind="Image" label="iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII=" x="12" y="3" w="2" h="1"/>
</Band>
</Bands></Report>`

func layoutReport(t *testing.T) *ByteReport {
	t.Helper()
	report := loadedReport(t, layoutTemplate)
	t.Cleanup(report.Close)
	if err := report.SetVariable("region", "Norte"); err != nil {
		t.Fatal(err)
	}
	return report
}

func TestLayoutDecodesThePagesAndTheirDrawItems(t *testing.T) {
	report := layoutReport(t)

	layout, err := report.Layout()
	if err != nil {
		t.Fatalf("Layout: %v", err)
	}
	if layout.WidthPt <= 0 || layout.HeightPt <= layout.WidthPt {
		t.Fatalf("page size = %v x %v, want a portrait page", layout.WidthPt, layout.HeightPt)
	}
	if len(layout.Pages) != 1 || layout.Pages[0].Number != 1 || layout.Pages[0].Total != 1 {
		t.Fatalf("pages = %+v, want one page 1/1", layout.Pages)
	}
	items := layout.Pages[0].Items
	if len(items) == 0 || items[0].Op.Kind != LayoutKindFill || items[0].Op.Fill == nil {
		t.Fatalf("the first item must be the page background fill: %+v", items)
	}
	var text *LayoutText
	var stroke *LayoutStroke
	var image *LayoutImage
	for _, item := range items {
		switch item.Op.Kind {
		case LayoutKindText:
			if item.Op.Text.Text == "Norte" {
				text = item.Op.Text
			}
		case LayoutKindStroke:
			stroke = item.Op.Stroke
		case LayoutKindImage:
			image = item.Op.Image
		}
	}
	if text == nil || text.Face != "Helvetica" || text.Size <= 0 || text.Advance <= 0 || text.Alpha != 255 {
		t.Fatalf("text Norte = %+v", text)
	}
	// border_width 1 is one canvas pixel: 0.75 points in the layout.
	if stroke == nil || len(stroke.Dash) == 0 || stroke.Width != 0.75 || stroke.Color != [3]uint8{200, 0, 0} || len(stroke.Points) < 2 {
		t.Fatalf("dashed line = %+v", stroke)
	}
	if image == nil || image.Width != 1 || image.Height != 1 || len(image.RGBA) != 4 || image.Rect.Width <= 0 {
		t.Fatalf("image = %+v", image)
	}
}

func TestLayoutJSONIsTheShapeLayoutDecodes(t *testing.T) {
	report := layoutReport(t)

	raw, err := report.LayoutJSON()
	if err != nil {
		t.Fatalf("LayoutJSON: %v", err)
	}
	layout, err := report.Layout()
	if err != nil {
		t.Fatalf("Layout: %v", err)
	}
	encoded, err := json.Marshal(layout)
	if err != nil {
		t.Fatalf("marshal Layout: %v", err)
	}
	var want, got any
	if err := json.Unmarshal(raw, &want); err != nil {
		t.Fatalf("LayoutJSON is not JSON: %v", err)
	}
	if err := json.Unmarshal(encoded, &got); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(want, got) {
		t.Fatalf("Layout does not round-trip the native JSON:\nnative %s\ngo     %s", raw, encoded)
	}
}

func TestLayoutNeedsAnOpenLoadedReport(t *testing.T) {
	report := NewByteReport()
	_, err := report.Layout()
	expectError(t, err, "bytereport: report is not loaded")
	_, err = report.LayoutJSON()
	expectError(t, err, "bytereport: report is not loaded")
	report.Close()
	_, err = report.Layout()
	expectError(t, err, "bytereport: report is closed")
	_, err = report.LayoutJSON()
	expectError(t, err, "bytereport: report is closed")
}

func TestLayoutReportsAnInvalidOperationKind(t *testing.T) {
	var op LayoutOp
	err := json.Unmarshal([]byte(`{"kind":"curve"}`), &op)
	if err == nil || err.Error() != `bytereport: unknown layout op kind "curve"` {
		t.Fatalf("error = %v", err)
	}
}
