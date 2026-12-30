package dropboxsign

import (
	"encoding/json"
	"os"
	"testing"
)

func TestCallbackHash(t *testing.T) {
	helper := EventCallbackHelper{}
	callback := &EventCallbackRequest{Event: EventCallbackRequestEvent{
		EventTime: "1700000000", EventType: "callback_test",
		EventHash: "defbdb629542698f13dc54950d57d1f530895ce91ddaeaa5e01541fe213c631d",
	}}
	if !helper.IsValid("synthetic", callback) || helper.IsValid("wrong", callback) ||
		helper.IsValid("", callback) || helper.IsValid("synthetic", nil) {
		t.Fatal("unexpected callback verification")
	}
	callback.Event.EventTime = "1700000001"
	if helper.IsValid("synthetic", callback) {
		t.Fatal("accepted altered timestamp")
	}
	for _, hash := range []string{"", "xyz", "00"} {
		callback.Event.EventHash = hash
		if helper.IsValid("synthetic", callback) {
			t.Fatal("accepted malformed hash")
		}
	}
}

func TestCallbackTypes(t *testing.T) {
	helper := EventCallbackHelper{}
	for kind, expected := range map[string]string{"Account": AccountCallback, "App": AppCallback} {
		data, err := os.ReadFile("test_fixtures/EventCallbackHelper_" + kind + "Callbacks.json")
		if err != nil {
			t.Fatal(err)
		}
		var cases map[string]json.RawMessage
		if err := json.Unmarshal(data, &cases); err != nil || len(cases) == 0 {
			t.Fatalf("invalid %s fixtures: %v", kind, err)
		}
		for name, raw := range cases {
			t.Run(kind+"/"+name, func(t *testing.T) {
				var callback EventCallbackRequest
				if err := json.Unmarshal(raw, &callback); err != nil {
					t.Fatal(err)
				}
				if got := helper.GetCallbackType(&callback); got != expected {
					t.Fatalf("got %s, want %s", got, expected)
				}
			})
		}
	}
}
