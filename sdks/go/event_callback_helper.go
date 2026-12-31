package dropboxsign

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
)

const (
	AccountCallback = "account_callback"
	AppCallback     = "app_callback"
)

// EventCallbackHelper verifies and classifies Dropbox Sign webhook events.
// Its zero value is ready to use.
type EventCallbackHelper struct{}

// IsValid checks the event hash over the timestamp followed by the event type.
// The hash does not authenticate the other fields or prevent replay.
func (EventCallbackHelper) IsValid(apiKey string, callback *EventCallbackRequest) bool {
	if apiKey == "" || callback == nil {
		return false
	}
	event := callback.Event
	if event.EventTime == "" || event.EventType == "" || len(event.EventHash) != 2*sha256.Size {
		return false
	}
	hash, err := hex.DecodeString(event.EventHash)
	if err != nil {
		return false
	}
	mac := hmac.New(sha256.New, []byte(apiKey))
	mac.Write([]byte(event.EventTime + event.EventType))
	return hmac.Equal(hash, mac.Sum(nil))
}

// GetCallbackType identifies app callbacks by their reported_for_app_id.
// Call IsValid before processing the callback.
func (EventCallbackHelper) GetCallbackType(callback *EventCallbackRequest) string {
	if callback != nil && callback.Event.EventMetadata.GetReportedForAppId() != "" {
		return AppCallback
	}
	return AccountCallback
}
