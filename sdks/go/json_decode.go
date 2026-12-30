package dropboxsign

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
)

// Decode numbers into json.Number wherever a model has an untyped value.
// A fresh decoder is needed at every nested UnmarshalJSON boundary.
func decodeModelJSON(data []byte, target any) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	if err := decoder.Decode(new(json.RawMessage)); err != io.EOF {
		return errors.New("unexpected content after JSON value")
	}
	return nil
}
