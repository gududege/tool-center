package plugin

import "encoding/json"

// FormDefinition is the form definition
//
// Schema/UISchema store the raw JSON bytes as json.RawMessage instead of map[string]any.
// Reason: Go's encoding/json sorts map keys alphabetically when serializing, which makes the
// form field order received by the frontend differ from the order defined in schema.json. Passing the raw
// bytes through with RawMessage lets the frontend's JSON.parse preserve the insertion order of object keys, so RJSF renders fields in file definition order.
type FormDefinition struct {
	SchemaPath   string
	UISchemaPath string
	Schema       json.RawMessage
	UISchema     json.RawMessage
}
