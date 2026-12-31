package dropboxsign

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
)

// prepareMultipart retains the model's presence rules and wire names. Files
// are read by prepareRequest from their current offsets and remain caller-owned.
func prepareMultipart(model MappedNullable, field string, array bool, files ...*os.File) (url.Values, []formFile, error) {
	values, err := model.ToMap()
	if err != nil {
		return nil, nil, err
	}
	delete(values, field)

	alternative := map[string]string{"files": "file_urls", "file": "file_url", "signer_file": "signer_list"}[field]
	params := url.Values{}
	for name, value := range values {
		// Marshal first so pointers, named strings and custom JSON codecs use
		// the same representation as a JSON request. Only strings lose quotes.
		data, err := json.Marshal(value)
		if err != nil {
			return nil, nil, fmt.Errorf("%s: %w", name, err)
		}
		text := string(data)
		// Multipart has no null scalar. Optional nulls (e.g. expires_at)
		// are omitted rather than transmitting the literal string "null".
		if text == "null" {
			continue
		}
		if alternative != "" && name == alternative {
			if text == "[]" || text == `""` {
				continue
			}
			return nil, nil, fmt.Errorf("%s and %s are mutually exclusive", field, name)
		}
		if data[0] == '"' {
			if err := json.Unmarshal(data, &text); err != nil {
				return nil, nil, fmt.Errorf("%s: %w", name, err)
			}
		}
		params.Set(name, text)
	}
	parts := make([]formFile, len(files))
	for i, file := range files {
		name := field
		if array {
			name = fmt.Sprintf("%s[%d]", field, i)
		}
		if file == nil {
			return nil, nil, fmt.Errorf("%s: nil upload", name)
		}
		parts[i] = formFile{field: name, file: file}
	}
	return params, parts, nil
}
