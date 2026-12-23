package bytereport

import (
	"bytes"
	"compress/zlib"
	"io"
	"regexp"
	"strconv"
)

var lengthPattern = regexp.MustCompile(`/Length (\d+)`)

// pdfText returns the PDF with every /FlateDecode stream inflated, so tests can search the
// drawing operators as text. Page content is compressed, as the designer writes its PDF.
func pdfText(pdf []byte) string {
	var out bytes.Buffer
	pos := 0
	for {
		rel := bytes.Index(pdf[pos:], []byte("stream\n"))
		if rel < 0 {
			break
		}
		start := pos + rel
		if start >= 3 && string(pdf[start-3:start]) == "end" {
			out.Write(pdf[pos : start+7])
			pos = start + 7
			continue
		}
		objectStart := bytes.LastIndex(pdf[:start], []byte("obj"))
		if objectStart < 0 {
			objectStart = 0
		}
		dictionary := pdf[objectStart:start]
		body := start + 7
		match := lengthPattern.FindSubmatch(dictionary)
		if bytes.Contains(dictionary, []byte("/FlateDecode")) && match != nil {
			length, _ := strconv.Atoi(string(match[1]))
			reader, err := zlib.NewReader(bytes.NewReader(pdf[body : body+length]))
			if err == nil {
				inflated, _ := io.ReadAll(reader)
				out.Write(pdf[pos:body])
				out.Write(inflated)
				pos = body + length
				continue
			}
		}
		out.Write(pdf[pos:body])
		pos = body
	}
	out.Write(pdf[pos:])
	return out.String()
}
