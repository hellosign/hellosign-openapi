package dropboxsign

import (
	"encoding/json"
	"reflect"
	"testing"
)

func checkModelRoundTrip(t *testing.T, wire string, model any) {
	t.Helper()
	if err := json.Unmarshal([]byte(wire), model); err != nil {
		t.Fatalf("%T: %v", model, err)
	}
	encoded, err := json.Marshal(model)
	if err != nil {
		t.Fatal(err)
	}
	var before, after any
	if err := decodeModelJSON([]byte(wire), &before); err != nil {
		t.Fatal(err)
	}
	if err := decodeModelJSON(encoded, &after); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(before, after) {
		t.Fatalf("%T changed %s to %s", model, wire, encoded)
	}
}

func TestResponseDiscriminators(t *testing.T) {
	var signature SignatureRequestResponse
	checkModelRoundTrip(t, `{"response_data":[{"type":"executiondate","value":"2026-02-01"},{"type":"future","extra":9007199254740993}]}`, &signature)
	if _, ok := signature.ResponseData[0].GetActualInstance().(*SignatureRequestResponseDataValueDateSigned); !ok {
		t.Error("sender date lost its concrete response type")
	}
	if _, ok := signature.ResponseData[1].GetActualInstance().(json.RawMessage); !ok {
		t.Error("expected raw future variant")
	}
	var document TemplateResponseDocument
	checkModelRoundTrip(t, `{"static_fields":[{"type":"executiondate"},{"type":"future","text":"new field"}]}`, &document)
	if _, ok := document.StaticFields[0].GetActualInstance().(*TemplateResponseDocumentStaticFieldDateSigned); !ok {
		t.Error("sender date lost its concrete static field type")
	}
	var request SubFormFieldsPerDocumentBase
	if json.Unmarshal([]byte(`{"type":"future"}`), &request) == nil {
		t.Fatal("unknown request field accepted")
	}
}

func TestResponseNullContainers(t *testing.T) {
	checkModelRoundTrip(t, `{"metadata":null}`, &BulkSendJobGetResponseSignatureRequests{})

	var response SignatureRequestResponse
	checkModelRoundTrip(t, `{"metadata":null,"response_data":null}`, &response)
	if _, ok := response.GetResponseDataOk(); !ok {
		t.Error("lost explicit null response_data")
	}
	if !response.HasMetadata() {
		t.Error("lost explicit null metadata")
	}
	checkModelRoundTrip(t, `{}`, &response)
	if response.HasResponseData() || response.HasMetadata() {
		t.Error("omitted containers became present")
	}
	checkModelRoundTrip(t, `{"metadata":{},"response_data":[]}`, &response)
}

func TestRequiredNullSetting(t *testing.T) {
	var setting SettingResponse
	checkModelRoundTrip(t, `{"value":null,"is_inherited":false,"source":"team","type":"text","writable":true,"lock":{"mode":"members","source":"team"}}`, &setting)
	if value, present := setting.GetValueOk(); !present || value != nil {
		t.Fatalf("value=%v present=%v", value, present)
	}
}

func TestSettingsAcceptNewKeys(t *testing.T) {
	for _, model := range []any{&AccountSettingsResponseSettings{}, &TeamSettingsResponseSettings{}} {
		if json.Unmarshal([]byte(`{}`), model) == nil {
			t.Fatalf("%T lost required keys", model)
		}
		data, err := json.Marshal(model)
		if err != nil {
			t.Fatal(err)
		}
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(data, &fields); err != nil {
			t.Fatal(err)
		}
		for key := range fields {
			fields[key] = json.RawMessage(`{"value":true,"is_inherited":false,"source":"team","type":"text","writable":true,"lock":{"mode":"members","source":"team"}}`)
		}
		fields["future_setting"] = json.RawMessage(`{"value":9007199254740993}`)
		wire, err := json.Marshal(fields)
		if err != nil {
			t.Fatal(err)
		}
		checkModelRoundTrip(t, string(wire), model)
	}
}

func TestUntypedJSONNumbers(t *testing.T) {
	checkModelRoundTrip(t, `{"metadata":{"nested":[9007199254740993]},"extra":9007199254740995}`, &SignatureRequestSendRequest{})
	checkModelRoundTrip(t, `{"signature_request":{"metadata":{"id":9007199254740993}}}`, &SignatureRequestGetResponse{})
}

func TestExtensionsCannotOverrideDeclaredProperties(t *testing.T) {
	field := SignatureRequestResponseDataValueText{AdditionalProperties: map[string]any{
		"type": "radio", "value": "injected", "future": true,
	}}
	wire, err := json.Marshal(field.AsBase())
	if err != nil {
		t.Fatal(err)
	}
	if string(wire) != `{"future":true,"type":"text"}` {
		t.Fatalf("unexpected extensions: %s", wire)
	}
}

func TestSignatureRequestEditRoundTrips(t *testing.T) {
	checkModelRoundTrip(t, `{"message":"Updated","test_mode":false}`, &SignatureRequestEditRequest{})
	checkModelRoundTrip(t, `{"client_id":"app","metadata":{"id":9007199254740993}}`, &SignatureRequestEditEmbeddedRequest{})
	const template = `"template_ids":["template"],"signers":[{"role":"Reviewer","name":"Pat","email_address":"pat@example.com"}]`
	checkModelRoundTrip(t, "{"+template+"}", &SignatureRequestEditWithTemplateRequest{})
	checkModelRoundTrip(t, `{"client_id":"app",`+template+"}", &SignatureRequestEditEmbeddedWithTemplateRequest{})
}
