package dropboxsign

import (
	"encoding/json"
	"testing"
)

func mixedFormFields() []SubFormFieldsPerDocumentBase {
	validation := "email_address"
	return []SubFormFieldsPerDocumentBase{
		SubFormFieldsPerDocumentText{Signer: SignerIndex(0), ValidationType: &validation}.AsBase(),
		SubFormFieldsPerDocumentDropdown{Signer: SignerIndex(1), Options: []string{"a", "b"}}.AsBase(),
		SubFormFieldsPerDocumentCheckbox{Signer: SignerString("0")}.AsBase(),
		SubFormFieldsPerDocumentSignature{Signer: SignerString("me_now")}.AsBase(),
		SubFormFieldsPerDocumentTextMerge{Signer: SignerString("sender")}.AsBase(),
	}
}

func checkMixedFormFields(t *testing.T, data []byte) {
	t.Helper()
	var fields []map[string]any
	if err := json.Unmarshal(data, &fields); err != nil || len(fields) != 5 {
		t.Fatalf("unexpected fields %s: %v", data, err)
	}
	signers := []any{float64(0), float64(1), "0", "me_now", "sender"}
	for i, kind := range []string{"text", "dropdown", "checkbox", "signature", "text-merge"} {
		if fields[i]["type"] != kind || fields[i]["signer"] != signers[i] {
			t.Errorf("unexpected field %d: %#v", i, fields[i])
		}
	}
	options, _ := fields[1]["options"].([]any)
	if fields[0]["validation_type"] != "email_address" || len(options) != 2 || options[0] != "a" || options[1] != "b" {
		t.Errorf("lost subtype information: %s", data)
	}
}

func TestMixedRequest(t *testing.T) {
	data, err := json.Marshal(SignatureRequestSendRequest{FormFieldsPerDocument: mixedFormFields()})
	if err != nil {
		t.Fatal(err)
	}
	var result map[string]json.RawMessage
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatal(err)
	}
	checkMixedFormFields(t, result["form_fields_per_document"])
}
