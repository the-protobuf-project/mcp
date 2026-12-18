package main

// mapSchemaPath is the schema of a map field. It carries the recursion path
// into the map's value type, which can be a message that reaches back to an
// enclosing one.
func (a *api) mapSchemaPath(f *field, openAI bool, w *walk) map[string]any {
	keyConstraints := map[string]any{"type": "string"}
	switch f.MapKey {
	case "bool":
		keyConstraints["enum"] = []string{"true", "false"}
	case "uint32", "fixed32", "uint64", "fixed64":
		keyConstraints["pattern"] = `^(0|[1-9]\d*)$`
	case "int32", "sint32", "sfixed32", "int64", "sint64", "sfixed64":
		keyConstraints["pattern"] = `^-?(0|[1-9]\d*)$`
	}
	if openAI {
		return map[string]any{
			"type": "array", "description": "List of key-value pairs",
			"items": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"key":   map[string]any{"type": "string"},
					"value": map[string]any{"type": valueType(a.fieldSchemaPath(f.value(), openAI, w))},
				},
				"required": []string{"key", "value"}, "additionalProperties": false,
			},
		}
	}
	return map[string]any{
		"type": "object", "propertyNames": keyConstraints,
		"additionalProperties": a.fieldSchemaPath(f.value(), openAI, w),
	}
}

// messageFieldSchemaPath is the schema of a message-typed field, the
// well-known types included.
func (a *api) messageFieldSchemaPath(f *field, openAI bool, w *walk) map[string]any {
	switch f.TypeName {
	case "google.protobuf.Timestamp":
		return map[string]any{"type": []string{"string", "null"}, "format": "date-time"}
	case "google.protobuf.Duration":
		return map[string]any{"type": []string{"string", "null"}, "pattern": `^-?[0-9]+(\.[0-9]+)?s$`}
	case "google.protobuf.Struct":
		if openAI {
			return map[string]any{"type": "string", "description": "JSON-encoded object (google.protobuf.Struct)."}
		}
		return map[string]any{"type": "object", "additionalProperties": true}
	case "google.protobuf.Value":
		if openAI {
			return map[string]any{"type": "string", "description": "JSON-encoded value (google.protobuf.Value)."}
		}
		return map[string]any{"description": "Dynamic JSON value (google.protobuf.Value)."}
	case "google.protobuf.ListValue":
		if openAI {
			return map[string]any{"type": "string", "description": "JSON-encoded array (google.protobuf.ListValue)."}
		}
		return map[string]any{"type": "array", "description": "JSON array of values (google.protobuf.ListValue).", "items": map[string]any{}}
	case "google.protobuf.FieldMask":
		if openAI {
			return map[string]any{"type": []string{"string", "null"}}
		}
		return map[string]any{"type": "string"}
	case "google.protobuf.Any":
		s := map[string]any{
			"type":       "object",
			"properties": map[string]any{"@type": map[string]any{"type": "string"}, "value": map[string]any{}},
			"required":   []string{"@type"},
		}
		if !openAI {
			s["type"] = []string{"object", "null"}
		}
		return s
	case "google.protobuf.DoubleValue", "google.protobuf.FloatValue",
		"google.protobuf.Int32Value", "google.protobuf.UInt32Value":
		return map[string]any{"type": "number", "nullable": true}
	case "google.protobuf.Int64Value", "google.protobuf.UInt64Value":
		return map[string]any{"type": "string", "nullable": true}
	case "google.protobuf.StringValue":
		return map[string]any{"type": "string", "nullable": true}
	case "google.protobuf.BoolValue":
		return map[string]any{"type": "boolean", "nullable": true}
	case "google.protobuf.BytesValue":
		s := map[string]any{"type": "string", "nullable": true}
		if !openAI {
			s["format"] = "byte"
		}
		return s
	}
	m := a.message(f.TypeName)
	if m == nil {
		return map[string]any{"type": "object"}
	}
	if ref, ok := a.sharedRef(m, openAI, w); ok {
		return ref
	}
	return a.messageSchemaPath(m, openAI, "", w)
}

// valueType is the JSON type of a map value's schema for the key-value-pair
// form: a message written once under $defs is a $ref with no type of its
// own, and is an object.
func valueType(schema map[string]any) any {
	if t, ok := schema["type"]; ok {
		return t
	}
	return "object"
}
