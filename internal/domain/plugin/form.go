package plugin

import "encoding/json"

// FormDefinition is the inline form definition carried by plugin.json.
//
// Schema/UISchema store the raw JSON bytes as json.RawMessage instead of map[string]any.
// Reason: Go's encoding/json sorts map keys alphabetically when serializing, which would make the
// form field order received by the frontend differ from the order defined in plugin.json. Passing the raw
// bytes through with RawMessage lets the frontend's JSON.parse preserve the insertion order of object keys, so RJSF renders fields in definition order.
type FormDefinition struct {
	Schema   json.RawMessage
	UISchema json.RawMessage
}
