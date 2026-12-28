package bytereport

import (
	"encoding/json"

	"github.com/theerudito/bytereport-go/internal/ffi"
)

// Layout is the laid-out report: what ExportToPDF draws on every page, as a draw list a host can
// paint (a preview). Coordinates and lengths are PDF points (1/72 inch) from the page's top-left
// corner, y down; positions include the PDF writer's own adjustments. Its JSON form is the
// native one returned by LayoutJSON.
type Layout struct {
	// WidthPt and HeightPt are the page size in points (every page has the same size).
	WidthPt  float64      `json:"width_pt"`
	HeightPt float64      `json:"height_pt"`
	Pages    []LayoutPage `json:"pages"`
}

// LayoutPage is one printed page.
type LayoutPage struct {
	// Number is the page number, from 1; Total is the number of pages of the report.
	Number int `json:"number"`
	Total  int `json:"total"`
	// Items are in painting order (later items paint over earlier ones). The first item is the
	// page background fill; the page border, when the report has one, is the last strokes.
	Items []LayoutItem `json:"items"`
}

// LayoutItem is one draw operation and the clip box it is painted inside.
type LayoutItem struct {
	// Clip limits the operation to a box; nil for the whole page.
	Clip *LayoutRect `json:"clip"`
	Op   LayoutOp    `json:"op"`
}

// LayoutRect is an axis-aligned box: its top-left corner and its size, in points.
type LayoutRect struct {
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
}

// LayoutKind names the kind of a LayoutOp (its JSON "kind").
type LayoutKind string

// The four draw operation kinds.
const (
	LayoutKindText   LayoutKind = "text"
	LayoutKindFill   LayoutKind = "fill"
	LayoutKindStroke LayoutKind = "stroke"
	LayoutKindImage  LayoutKind = "image"
)

// LayoutOp is one draw operation: Kind says which of Text, Fill, Stroke or Image is set.
type LayoutOp struct {
	Kind   LayoutKind
	Text   *LayoutText
	Fill   *LayoutFill
	Stroke *LayoutStroke
	Image  *LayoutImage
}

// LayoutText is one run of text on one baseline. Colors are 0-255 RGB; Alpha is 0 (invisible) to
// 255 (opaque).
type LayoutText struct {
	// X is the glyph origin of the first character; Y is the baseline, from the page's top edge.
	X float64 `json:"x"`
	Y float64 `json:"y"`
	// Size is the font size (em) in points.
	Size float64 `json:"size"`
	// Face is one of the 12 standard PDF fonts, for example "Helvetica" or "Times-BoldItalic".
	Face  string   `json:"face"`
	Color [3]uint8 `json:"color"`
	Alpha uint8    `json:"alpha"`
	Text  string   `json:"text"`
	// Advance is the width of Text in points (standard advance widths, no kerning).
	Advance float64 `json:"advance"`
	// Skew is the synthetic italic shear: a glyph point h points above the baseline is drawn
	// Skew*h points to the right (0 for upright text, 0.25 for engine italic).
	Skew float64 `json:"skew"`
}

// LayoutFill is a filled polygon (non-zero winding), closed implicitly; curves are flattened.
type LayoutFill struct {
	Points [][2]float64 `json:"points"`
	Color  [3]uint8     `json:"color"`
	Alpha  uint8        `json:"alpha"`
}

// LayoutStroke is a stroked polyline; curves are flattened.
type LayoutStroke struct {
	Points [][2]float64 `json:"points"`
	// Closed joins the last point to the first one.
	Closed bool `json:"closed"`
	// Width is the line width in points.
	Width float64 `json:"width"`
	// Dash alternates dash and gap lengths in points; empty for a solid line.
	Dash      []float64 `json:"dash"`
	DashPhase float64   `json:"dash_phase"`
	Color     [3]uint8  `json:"color"`
	Alpha     uint8     `json:"alpha"`
}

// LayoutImage is a picture stretched over Rect.
type LayoutImage struct {
	Rect LayoutRect `json:"rect"`
	// Width and Height are the picture's pixel columns and rows.
	Width  int `json:"width"`
	Height int `json:"height"`
	// RGBA holds Width*Height pixels, row-major from the top-left pixel, 4 bytes each (red,
	// green, blue and the pixel's own alpha). In JSON it is standard base64.
	RGBA []byte `json:"rgba"`
	// Alpha is the opacity the whole picture is painted with, on top of each pixel's alpha.
	Alpha uint8 `json:"alpha"`
}

// UnmarshalJSON reads the native op object: {"kind": ..., fields of that kind}.
func (op *LayoutOp) UnmarshalJSON(data []byte) error {
	var head struct {
		Kind LayoutKind `json:"kind"`
	}
	if err := json.Unmarshal(data, &head); err != nil {
		return err
	}
	decoded := LayoutOp{Kind: head.Kind}
	var target any
	switch head.Kind {
	case LayoutKindText:
		decoded.Text = &LayoutText{}
		target = decoded.Text
	case LayoutKindFill:
		decoded.Fill = &LayoutFill{}
		target = decoded.Fill
	case LayoutKindStroke:
		decoded.Stroke = &LayoutStroke{}
		target = decoded.Stroke
	case LayoutKindImage:
		decoded.Image = &LayoutImage{}
		target = decoded.Image
	default:
		return &Error{Message: "unknown layout op kind " + quote(string(head.Kind))}
	}
	if err := json.Unmarshal(data, target); err != nil {
		return err
	}
	*op = decoded
	return nil
}

// MarshalJSON writes the native op object, so json.Marshal(layout) gives the LayoutJSON shape.
func (op LayoutOp) MarshalJSON() ([]byte, error) {
	var body any
	present := false
	switch op.Kind {
	case LayoutKindText:
		body, present = op.Text, op.Text != nil
	case LayoutKindFill:
		body, present = op.Fill, op.Fill != nil
	case LayoutKindStroke:
		body, present = op.Stroke, op.Stroke != nil
	case LayoutKindImage:
		body, present = op.Image, op.Image != nil
	default:
		return nil, &Error{Message: "unknown layout op kind " + quote(string(op.Kind))}
	}
	if !present {
		return nil, &Error{Message: "layout op " + quote(string(op.Kind)) + " has no value"}
	}
	fields, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	var object map[string]json.RawMessage
	if err := json.Unmarshal(fields, &object); err != nil {
		return nil, err
	}
	kind, _ := json.Marshal(op.Kind)
	object["kind"] = kind
	return json.Marshal(object)
}

func quote(text string) string {
	encoded, _ := json.Marshal(text)
	return string(encoded)
}

// LayoutJSON lays the report out as ExportToPDF does and returns the native layout JSON (UTF-8):
// {"width_pt", "height_pt", "pages": [{"number", "total", "items": [{"clip", "op"}]}]}. Errors are
// the export's errors. Signature stamps show as signed now, but nothing is signed.
func (r *ByteReport) LayoutJSON() ([]byte, error) {
	if err := r.ready(); err != nil {
		return nil, err
	}
	data, message := ffi.ReportLayoutJSON(r.native)
	if message != "" {
		return nil, &Error{Message: message}
	}
	return data, nil
}

// Layout is LayoutJSON decoded into Go values.
func (r *ByteReport) Layout() (*Layout, error) {
	data, err := r.LayoutJSON()
	if err != nil {
		return nil, err
	}
	var layout Layout
	if err := json.Unmarshal(data, &layout); err != nil {
		if typed, ok := err.(*Error); ok {
			return nil, typed
		}
		return nil, &Error{Message: "layout JSON is invalid: " + err.Error()}
	}
	return &layout, nil
}
