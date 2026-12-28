package ffi

// SignatureItem is one Digital Signature component to sign: the component name in the template,
// the certificate (PKCS#12 bytes, or the UTF-8 bytes of its base64 text) and the password.
type SignatureItem struct {
	Name        string
	Certificate []byte
	Password    string
	// OwnsCertificate marks Certificate as a copy made by the binding (for example the bytes of
	// base64 text): it is wiped after the native call. The caller's own bytes are never wiped.
	OwnsCertificate bool
}
