package api

import (
	"encoding/json"
)

// UnmarshalJSON keeps an omitted body distinct from an explicit null.
// Both null and an empty string request a clear.
func (a *AnnotationUpdate) UnmarshalJSON(data []byte) error {
	type wireAnnotationUpdate AnnotationUpdate
	var wire struct {
		wireAnnotationUpdate
		Body json.RawMessage `json:"body"`
	}
	if err := json.Unmarshal(data, &wire); err != nil {
		return err
	}
	*a = AnnotationUpdate(wire.wireAnnotationUpdate)
	if wire.Body != nil {
		var body string
		if err := json.Unmarshal(wire.Body, &body); err != nil {
			return err
		}
		a.Body = &body
	}
	return nil
}
