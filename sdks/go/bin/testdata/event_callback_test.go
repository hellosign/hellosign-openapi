package callback_test

import (
	"encoding/json"
	"testing"

	sdk "github.com/hellosign/dropbox-sign-go"
)

// EventCallbackPayload is available only in a testing-spec build.
func TestEmptyCallbackPayload(t *testing.T) {
	if _, err := (sdk.EventCallbackPayload{}).MarshalJSON(); err == nil {
		t.Fatal("expected an error for an empty callback payload")
	}
}

func TestCallbackDiscriminator(t *testing.T) {
	var payload sdk.EventCallbackPayload
	data := []byte(`{"event":{"event_time":"1","event_type":"callback_test","event_hash":"synthetic"}}`)
	if err := json.Unmarshal(data, &payload); err != nil {
		t.Fatal(err)
	}
	if _, ok := payload.GetActualInstance().(*sdk.EventCallbackCallbackTest); !ok {
		t.Fatalf("selected %T", payload.GetActualInstance())
	}
	for _, invalid := range []string{
		`{"event":{"event_time":"1","event_type":"future","event_hash":"synthetic"}}`,
		`{"event":{"event_type":"callback_test"}}`,
	} {
		if json.Unmarshal([]byte(invalid), &payload) == nil {
			t.Errorf("accepted %s", invalid)
		}
	}
}
