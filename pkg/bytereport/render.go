package bytereport

import "github.com/theerudito/bytereport-go/internal/ffi"

// Request contains the independent inputs to a render operation.
type Request struct {
	Report    []byte
	Data      []byte
	Variables []byte
}

// Render converts a ByteReport .brp report into PDF bytes.
//
// Data and Variables are optional and remain separate. Variables, when
// provided, must contain a JSON object.
func Render(request Request) ([]byte, error) {
	if len(request.Report) == 0 {
		return nil, &Error{Message: "report input is empty"}
	}

	pdf, message := ffi.Render(request.Report, request.Data, request.Variables)
	if message != "" {
		return nil, &Error{Message: message}
	}
	return pdf, nil
}
