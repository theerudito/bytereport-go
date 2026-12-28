package bytereport

import "testing"

// odd/tasks/signature-licence-api.md S12: Go exposes the engine's licence and signature
// component functions.
const keyedTemplate = `<Report version="1.0.3"><Page size="A4" orientation="Portrait" name="Page 1"><Key licence="ABC-123"/></Page><Bands>
  <Band kind="Title Band" x="1" y="1" w="10" h="1"><Component kind="Text" label="Hello" x="1" y="1" w="5" h="0.5"/><Component kind="Digital Signature" name="Signature 1" signer_name="Signer" x="1" y="3" w="5.5" h="1.8"/></Band>
</Bands></Report>`

func keyedReport(t *testing.T) *ByteReport {
	t.Helper()
	report := loadedReport(t, keyedTemplate)
	t.Cleanup(report.Close)
	return report
}

func expectError(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil || err.Error() != want {
		t.Fatalf("error = %v, want %q", err, want)
	}
}

func TestSetLicenceMatchesTheKeyAndReportsAMismatch(t *testing.T) {
	report := keyedReport(t)
	if err := report.SetLicence(" ABC-123\n"); err != nil {
		t.Fatalf("matching licence refused: %v", err)
	}
	expectError(t, report.SetLicence("ABC-124"), "bytereport: licence: The licence does not match the report key.")
	if _, err := report.ExportToPDF(); err != nil {
		t.Fatalf("the licence must not block the export: %v", err)
	}
}

// S8 (L5): only the licence attribute of <Key licence="..."/> is the key; the element text is not read.
func TestSetLicenceIgnoresTheKeyText(t *testing.T) {
	report := loadedReport(t, `<Report version="1.0.3"><Page size="A4" name="Page 1"><Key>ABC-123</Key></Page><Bands/></Report>`)
	defer report.Close()
	expectError(t, report.SetLicence("ABC-123"), "bytereport: licence: The report has no licence key.")
}

func TestSetLicenceFromFileValidatesTheBytes(t *testing.T) {
	report := keyedReport(t)
	if err := report.SetLicenceFromFile([]byte("ABC-123\r\n")); err != nil {
		t.Fatalf("matching licence file refused: %v", err)
	}
	expectError(t, report.SetLicenceFromFile([]byte("OTHER")), "bytereport: licence: The licence does not match the report key.")
	expectError(t, report.SetLicenceFromFile([]byte{0xff, 0xfe, 0x41}), "bytereport: licence: The file is not a valid .licence file.")
	expectError(t, report.SetLicenceFromFile(nil), "bytereport: licence: The file is not a valid .licence file.")
}

func TestLicenceAndSignaturesNeedAnOpenLoadedReport(t *testing.T) {
	report := NewByteReport()
	expectError(t, report.SetLicence("ABC-123"), "bytereport: report is not loaded")
	expectError(t, report.SetLicenceFromFile([]byte("ABC-123")), "bytereport: report is not loaded")
	one := []SignatureComponent{{ComponentName: "Signature 1", Certificate: []byte{1}, Password: "x"}}
	expectError(t, report.SetSignatureComponentFromByte(one), "bytereport: report is not loaded")
	expectError(t, report.SetSignatureComponentFromString([]SignatureComponentBase64{{ComponentName: "Signature 1", Certificate: "AQ==", Password: "x"}}), "bytereport: report is not loaded")
	report.Close()
	expectError(t, report.SetLicence("ABC-123"), "bytereport: report is closed")
	expectError(t, report.SetSignatureComponentFromByte(nil), "bytereport: report is closed")
}

// As the engine and the cli: an empty slice with no template loaded clears nothing and succeeds.
func TestEmptySignatureSliceBeforeLoadSucceeds(t *testing.T) {
	report := NewByteReport()
	defer report.Close()
	if err := report.SetSignatureComponentFromByte(nil); err != nil {
		t.Fatalf("empty slice before load: %v", err)
	}
	if err := report.SetSignatureComponentFromString([]SignatureComponentBase64{}); err != nil {
		t.Fatalf("empty slice before load: %v", err)
	}
	if _, err := report.ExportToPDF(); err == nil || err.Error() != "bytereport: report is not loaded" {
		t.Fatalf("export before load = %v", err)
	}
}

func TestInvalidCertificatesAreReturnedAsErrors(t *testing.T) {
	report := keyedReport(t)
	err := report.SetSignatureComponentFromByte([]SignatureComponent{
		{ComponentName: "Signature 1", Certificate: []byte("not a certificate"), Password: "secret"},
		{ComponentName: "Signature 2", Certificate: []byte("also not"), Password: ""},
	})
	if err == nil {
		t.Fatal("an invalid PKCS#12 certificate was accepted")
	}
	err = report.SetSignatureComponentFromString([]SignatureComponentBase64{
		{ComponentName: "Signature 1", Certificate: "%%% not base64 %%%", Password: "secret"},
	})
	if err == nil {
		t.Fatal("an invalid base64 certificate was accepted")
	}
}
