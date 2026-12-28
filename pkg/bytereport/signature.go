package bytereport

import "github.com/theerudito/bytereport-go/internal/ffi"

// SignatureComponent is one Digital Signature component to sign with a PKCS#12 (.p12)
// certificate given as bytes. ComponentName is the name of the component in the template.
type SignatureComponent struct {
	ComponentName string
	Certificate   []byte
	Password      string
}

// SignatureComponentBase64 is a SignatureComponent whose certificate is base64 text.
type SignatureComponentBase64 struct {
	ComponentName string
	Certificate   string
	Password      string
}

// SetSignatureComponentFromByte signs the named Digital Signature components with PKCS#12
// certificates. Every item is validated (PKCS#12, password, certificate, validity dates,
// component name) before any is stored; an empty slice clears the signatures (also before
// LoadReport, where it does nothing). A ComponentName that no component of the template has is
// skipped without error. ExportToPDF then signs every printed component (a component that is not
// printed is not signed) and fails if a certificate expired since this call. The binding's
// password copies are wiped after the call.
func (r *ByteReport) SetSignatureComponentFromByte(items []SignatureComponent) error {
	if err := r.readyForSignatures(len(items)); err != nil {
		return err
	}
	natives := make([]ffi.SignatureItem, len(items))
	for index, item := range items {
		natives[index] = ffi.SignatureItem{Name: item.ComponentName, Certificate: item.Certificate, Password: item.Password}
	}
	return check(ffi.ReportSetSignatureComponentFromByte(r.native, natives))
}

// SetSignatureComponentFromString is SetSignatureComponentFromByte with each certificate given
// as standard base64 text (padding required, line breaks allowed; URL-safe base64 is not
// accepted). Invalid base64 is rejected as not a PKCS#12 file.
func (r *ByteReport) SetSignatureComponentFromString(items []SignatureComponentBase64) error {
	if err := r.readyForSignatures(len(items)); err != nil {
		return err
	}
	natives := make([]ffi.SignatureItem, len(items))
	for index, item := range items {
		natives[index] = ffi.SignatureItem{Name: item.ComponentName, Certificate: []byte(item.Certificate), Password: item.Password, OwnsCertificate: true}
	}
	return check(ffi.ReportSetSignatureComponentFromString(r.native, natives))
}

// readyForSignatures is ready, except that an empty list needs no loaded template: as in the
// engine, it only clears the signatures.
func (r *ByteReport) readyForSignatures(count int) error {
	if count == 0 {
		return r.open()
	}
	return r.ready()
}

// SetLicence checks the product licence against the licence attribute of the template's
// <Key licence="..."/> (surrounding whitespace is ignored; the element text is not read). It only validates: a mismatch is an error, and exports are not blocked.
func (r *ByteReport) SetLicence(licence string) error {
	if err := r.ready(); err != nil {
		return err
	}
	return check(ffi.ReportSetLicence(r.native, licence))
}

// SetLicenceFromFile checks the product licence read from the bytes of a .licence file (UTF-8
// text, not blank). Read the file on the Go host and pass its bytes.
func (r *ByteReport) SetLicenceFromFile(data []byte) error {
	if err := r.ready(); err != nil {
		return err
	}
	return check(ffi.ReportSetLicenceFromFile(r.native, data))
}
