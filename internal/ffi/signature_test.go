//go:build windows || linux || darwin

package ffi

import (
	"bytes"
	"testing"
	"unsafe"
)

// odd/tasks/signature-licence-api.md S7: the password copies (and the certificate copies the
// binding allocates) are wiped once the native call returns; the caller's own slices are not.
func TestSignatureItemCopiesAreWiped(t *testing.T) {
	callerCertificate := []byte("caller p12 bytes")
	items := []SignatureItem{
		{Name: "Signature 1", Certificate: callerCertificate, Password: "s3cret"},
		{Name: "Signature 2", Certificate: []byte("base64 text copy"), Password: "other", OwnsCertificate: true},
	}
	natives, owned := nativeSignatureItems(items)
	defer owned.unpin()

	password := unsafe.Slice((*byte)(natives[0].password), natives[0].passwordLen)
	if string(password) != "s3cret" {
		t.Fatalf("native password = %q", password)
	}
	owned.wipe()

	for index, native := range natives {
		if got := unsafe.Slice((*byte)(native.password), native.passwordLen); !bytes.Equal(got, make([]byte, len(got))) {
			t.Fatalf("item %d password copy not wiped: %q", index, got)
		}
	}
	if !bytes.Equal(items[1].Certificate, make([]byte, len(items[1].Certificate))) {
		t.Fatalf("owned certificate copy not wiped: %q", items[1].Certificate)
	}
	if string(callerCertificate) != "caller p12 bytes" {
		t.Fatalf("the caller's certificate must stay untouched: %q", callerCertificate)
	}
	if items[0].Password != "s3cret" {
		t.Fatal("the caller's password string must stay untouched")
	}
}
