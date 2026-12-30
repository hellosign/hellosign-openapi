package dropboxsign

import (
	"encoding/json"
	"fmt"
)

// IntOrString preserves the wire distinction between a signer index and
// a string such as "0", "me_now" or "sender". The zero value is index 0.
type IntOrString struct {
	index int64
	text  *string
}

// SignerIndex selects a signer by numeric index.
func SignerIndex(index int64) IntOrString { return IntOrString{index: index} }

// SignerString preserves a quoted signer value.
func SignerString(value string) IntOrString { return IntOrString{text: &value} }

// Value returns the underlying int64 or string.
func (s IntOrString) Value() any {
	if s.text != nil {
		return *s.text
	}
	return s.index
}

func (s IntOrString) MarshalJSON() ([]byte, error) { return json.Marshal(s.Value()) }

func (s *IntOrString) UnmarshalJSON(data []byte) error {
	var text string
	if len(data) > 0 && data[0] == '"' {
		if err := json.Unmarshal(data, &text); err != nil {
			return err
		}
		*s = SignerString(text)
		return nil
	}
	var index *int64
	if err := json.Unmarshal(data, &index); err != nil || index == nil {
		return fmt.Errorf("expected an integer or string signer")
	}
	*s = SignerIndex(*index)
	return nil
}

// NullableIntOrString distinguishes an omitted signer from an explicit null.
type NullableIntOrString struct {
	value *IntOrString
	isSet bool
}

func (s NullableIntOrString) Get() *IntOrString       { return s.value }
func (s NullableIntOrString) IsSet() bool             { return s.isSet }
func (s *NullableIntOrString) Set(value *IntOrString) { s.value = value; s.isSet = true }
func (s *NullableIntOrString) Unset()                 { *s = NullableIntOrString{} }

func (s NullableIntOrString) MarshalJSON() ([]byte, error) { return json.Marshal(s.value) }

func (s *NullableIntOrString) UnmarshalJSON(data []byte) error {
	var value *IntOrString
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	s.Set(value)
	return nil
}
