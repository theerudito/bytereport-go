package bytereport

// odd/tasks/signature-licence-api.md S18: ExportToExcel signs the stored signature components
// with OOXML package signatures (one _xmlsignatures/sigN.xml per printed listed component).
//
// The helpers below exist only to generate throwaway test certificates in memory (S7), with the
// standard library alone: a self-signed RSA certificate packed as a minimal PKCS#12 (an
// unencrypted key bag and a certificate bag, protected by an RFC 7292 HMAC-SHA256 MAC so the
// password is still checked). They are not a general PKCS#12 encoder.

import (
	"archive/zip"
	"bytes"
	"crypto/hmac"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"math/big"
	"testing"
	"time"
	"unicode/utf16"
)

const excelSignatureTemplate = `<Report version="1.0.3"><Page size="A4" orientation="Portrait" name="Page 1"/><Bands>
  <Band kind="Title Band" x="1" y="1" w="18" h="4"><Component kind="Digital Signature" name="Signature 1" signer_name="Signer" x="1" y="1" w="5.5" h="1.8"/></Band>
</Bands></Report>`

const throwawayPassword = "s3cret-Test!"

func TestExportToExcelSignsTheStoredSignatureComponents(t *testing.T) {
	report := loadedReport(t, excelSignatureTemplate)
	defer report.Close()

	unsigned, err := report.ExportToExcel()
	if err != nil {
		t.Fatalf("unsigned export: %v", err)
	}
	if names := zipNames(t, unsigned); hasPrefix(names, "_xmlsignatures/") {
		t.Fatalf("a workbook without signatures carries a signature: %v", names)
	}

	certificate := throwawayPKCS12(t, "Alice Client", throwawayPassword)
	err = report.SetSignatureComponentFromByte([]SignatureComponent{{
		ComponentName: "Signature 1",
		Certificate:   certificate,
		Password:      throwawayPassword,
	}})
	if err != nil {
		t.Fatalf("SetSignatureComponentFromByte: %v", err)
	}
	signed, err := report.ExportToExcel()
	if err != nil {
		t.Fatalf("signed export: %v", err)
	}
	names := zipNames(t, signed)
	if !names["_xmlsignatures/sig1.xml"] {
		t.Fatalf("missing _xmlsignatures/sig1.xml in %v", names)
	}
	if names["_xmlsignatures/sig2.xml"] {
		t.Fatalf("one component must give one signature: %v", names)
	}
}

func zipNames(t *testing.T, workbook []byte) map[string]bool {
	t.Helper()
	archive, err := zip.NewReader(bytes.NewReader(workbook), int64(len(workbook)))
	if err != nil {
		t.Fatalf("the workbook is not a zip: %v", err)
	}
	names := make(map[string]bool, len(archive.File))
	for _, file := range archive.File {
		names[file.Name] = true
	}
	return names
}

func hasPrefix(names map[string]bool, prefix string) bool {
	for name := range names {
		if len(name) >= len(prefix) && name[:len(prefix)] == prefix {
			return true
		}
	}
	return false
}

// throwawayPKCS12 returns a PKCS#12 for a new self-signed RSA certificate valid from
// 2020-01-01 to 2045-01-01.
func throwawayPKCS12(t *testing.T, commonName, password string) []byte {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(17),
		Subject:      pkix.Name{CommonName: commonName, Organization: []string{"ByteReport Tests"}},
		NotBefore:    time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC),
		NotAfter:     time.Date(2045, 1, 1, 0, 0, 0, 0, time.UTC),
	}
	certificate, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatalf("create certificate: %v", err)
	}
	privateKey, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatalf("marshal key: %v", err)
	}

	keyBag := derSequence(oid(t, 1, 2, 840, 113549, 1, 12, 10, 1, 1), derExplicit0(privateKey))
	certBag := derSequence(
		oid(t, 1, 2, 840, 113549, 1, 12, 10, 1, 3),
		derExplicit0(derSequence(oid(t, 1, 2, 840, 113549, 1, 9, 22, 1), derExplicit0(derTLV(0x04, certificate)))),
	)
	dataOID := oid(t, 1, 2, 840, 113549, 1, 7, 1)
	safeContents := derSequence(keyBag, certBag)
	authenticatedSafe := derSequence(derSequence(dataOID, derExplicit0(derTLV(0x04, safeContents))))

	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		t.Fatalf("salt: %v", err)
	}
	const iterations = 2048
	mac := hmac.New(sha256.New, pkcs12MacKey(password, salt, iterations))
	mac.Write(authenticatedSafe)
	iterationsDER, err := asn1.Marshal(iterations)
	if err != nil {
		t.Fatalf("iterations: %v", err)
	}
	macData := derSequence(
		derSequence(derSequence(oid(t, 2, 16, 840, 1, 101, 3, 4, 2, 1), []byte{0x05, 0x00}), derTLV(0x04, mac.Sum(nil))),
		derTLV(0x04, salt),
		iterationsDER,
	)
	return derSequence(
		[]byte{0x02, 0x01, 0x03},
		derSequence(dataOID, derExplicit0(derTLV(0x04, authenticatedSafe))),
		macData,
	)
}

// pkcs12MacKey derives the 32-byte MAC key with the RFC 7292 appendix B.2 KDF (ID 3, SHA-256).
func pkcs12MacKey(password string, salt []byte, iterations int) []byte {
	const u, v = 32, 64
	// BMPString of the password with a terminating NUL.
	var bmp []byte
	for _, unit := range utf16.Encode([]rune(password)) {
		bmp = append(bmp, byte(unit>>8), byte(unit))
	}
	bmp = append(bmp, 0, 0)
	fill := func(source []byte) []byte {
		if len(source) == 0 {
			return nil
		}
		out := make([]byte, v*((len(source)+v-1)/v))
		for i := range out {
			out[i] = source[i%len(source)]
		}
		return out
	}
	diversifier := bytes.Repeat([]byte{3}, v)
	input := append(fill(salt), fill(bmp)...)
	digest := sha256.New()
	digest.Write(diversifier)
	digest.Write(input)
	a := digest.Sum(nil)
	for i := 1; i < iterations; i++ {
		next := sha256.Sum256(a)
		a = next[:]
	}
	// One block is enough: n == u.
	return a[:u]
}

func oid(t *testing.T, components ...int) []byte {
	t.Helper()
	encoded, err := asn1.Marshal(asn1.ObjectIdentifier(components))
	if err != nil {
		t.Fatalf("oid: %v", err)
	}
	return encoded
}

func derSequence(parts ...[]byte) []byte {
	return derTLV(0x30, bytes.Join(parts, nil))
}

func derExplicit0(content []byte) []byte {
	return derTLV(0xa0, content)
}

func derTLV(tag byte, content []byte) []byte {
	length := len(content)
	var header []byte
	switch {
	case length < 0x80:
		header = []byte{tag, byte(length)}
	case length < 0x100:
		header = []byte{tag, 0x81, byte(length)}
	case length < 0x10000:
		header = []byte{tag, 0x82, byte(length >> 8), byte(length)}
	default:
		header = []byte{tag, 0x83, byte(length >> 16), byte(length >> 8), byte(length)}
	}
	return append(header, content...)
}
