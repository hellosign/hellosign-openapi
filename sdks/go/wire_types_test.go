package dropboxsign

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestDiscriminatorMappings(t *testing.T) {
	type union interface{ GetActualInstance() any }
	for _, field := range []union{
		SignatureRequestResponseCustomFieldText{}.AsBase(),
		SignatureRequestResponseCustomFieldCheckbox{}.AsBase(),
		SignatureRequestResponseDataValueText{}.AsBase(),
		SignatureRequestResponseDataValueCheckbox{}.AsBase(),
		SignatureRequestResponseDataValueDropdown{}.AsBase(),
		SignatureRequestResponseDataValueRadio{}.AsBase(),
		SignatureRequestResponseDataValueSignature{}.AsBase(),
		SignatureRequestResponseDataValueDateSigned{}.AsBase(),
		SignatureRequestResponseDataValueInitials{}.AsBase(),
		SignatureRequestResponseDataValueTextMerge{}.AsBase(),
		SignatureRequestResponseDataValueCheckboxMerge{}.AsBase(),
		SubFormFieldsPerDocumentText{}.AsBase(),
		SubFormFieldsPerDocumentDropdown{}.AsBase(),
		SubFormFieldsPerDocumentHyperlink{}.AsBase(),
		SubFormFieldsPerDocumentCheckbox{}.AsBase(),
		SubFormFieldsPerDocumentRadio{}.AsBase(),
		SubFormFieldsPerDocumentSignature{}.AsBase(),
		SubFormFieldsPerDocumentDateSigned{}.AsBase(),
		SubFormFieldsPerDocumentInitials{}.AsBase(),
		SubFormFieldsPerDocumentTextMerge{}.AsBase(),
		SubFormFieldsPerDocumentCheckboxMerge{}.AsBase(),
		TemplateResponseDocumentCustomFieldText{}.AsBase(),
		TemplateResponseDocumentCustomFieldCheckbox{}.AsBase(),
		TemplateResponseDocumentFormFieldText{}.AsBase(),
		TemplateResponseDocumentFormFieldDropdown{}.AsBase(),
		TemplateResponseDocumentFormFieldHyperlink{}.AsBase(),
		TemplateResponseDocumentFormFieldCheckbox{}.AsBase(),
		TemplateResponseDocumentFormFieldRadio{}.AsBase(),
		TemplateResponseDocumentFormFieldSignature{}.AsBase(),
		TemplateResponseDocumentFormFieldDateSigned{}.AsBase(),
		TemplateResponseDocumentFormFieldInitials{}.AsBase(),
		TemplateResponseDocumentStaticFieldText{}.AsBase(),
		TemplateResponseDocumentStaticFieldDropdown{}.AsBase(),
		TemplateResponseDocumentStaticFieldHyperlink{}.AsBase(),
		TemplateResponseDocumentStaticFieldCheckbox{}.AsBase(),
		TemplateResponseDocumentStaticFieldRadio{}.AsBase(),
		TemplateResponseDocumentStaticFieldSignature{}.AsBase(),
		TemplateResponseDocumentStaticFieldDateSigned{}.AsBase(),
		TemplateResponseDocumentStaticFieldInitials{}.AsBase(),
	} {
		data, err := json.Marshal(field)
		if err != nil {
			t.Fatal(err)
		}
		decoded := reflect.New(reflect.TypeOf(field)).Interface()
		if err := json.Unmarshal(data, decoded); err != nil {
			t.Fatalf("%s: %v", data, err)
		}
		roundTrip, err := json.Marshal(decoded)
		if err != nil || string(data) != string(roundTrip) {
			t.Errorf("%s became %s: %v", data, roundTrip, err)
		}
		if reflect.TypeOf(field.GetActualInstance()) != reflect.TypeOf(decoded.(union).GetActualInstance()) {
			t.Errorf("%s changed variant: %#v => %#v", data, field, decoded)
		}
	}
}

func TestSignerWireTypes(t *testing.T) {
	for _, src := range []string{"0", "1", `"0"`, `"1"`, `"me_now"`, `"sender"`} {
		var signer IntOrString
		if err := json.Unmarshal([]byte(src), &signer); err != nil {
			t.Fatal(err)
		}
		got, err := json.Marshal(signer)
		if err != nil || string(got) != src {
			t.Fatalf("%s became %s: %v", src, got, err)
		}
	}
	for _, src := range []string{"null", "true", "1.5", "[]", "{}"} {
		var signer IntOrString
		if json.Unmarshal([]byte(src), &signer) == nil {
			t.Errorf("accepted %s", src)
		}
	}
	for _, src := range []string{`{"type":"text"}`, `{"type":"text","signer":null}`} {
		var field TemplateResponseDocumentCustomFieldBase
		if err := json.Unmarshal([]byte(src), &field); err != nil {
			t.Fatal(err)
		}
		got, err := json.Marshal(field)
		if err != nil {
			t.Fatal(err)
		}
		var before, after map[string]any
		json.Unmarshal([]byte(src), &before)
		json.Unmarshal(got, &after)
		if !reflect.DeepEqual(before, after) {
			t.Errorf("%s became %s", src, got)
		}
	}
}
