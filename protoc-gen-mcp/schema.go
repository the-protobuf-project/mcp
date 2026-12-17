package main

import (
	"encoding/json"
	"fmt"
	"strings"

	"buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go/buf/validate"

	"github.com/the-protobuf-project/mcp/v2/protoc-gen-mcp/internal/mcpv1"
)

// kindToType maps a protobuf scalar type, as the graph names it, to a JSON
// Schema type. 64-bit integers are strings in proto JSON.
func kindToType(kind string) string {
	switch kind {
	case "bool":
		return "boolean"
	case "int32", "sint32", "sfixed32", "uint32", "fixed32":
		return "integer"
	case "float", "double":
		return "number"
	default: // string, bytes, enum, 64-bit integers
		return "string"
	}
}

// isRequired reports whether a caller must set f: kiln's fact aip.required
// (google.api.field_behavior REQUIRED), (buf.validate.field).required, or
// a field whose resolved field_presence is LEGACY_REQUIRED, which the
// protobuf runtimes refuse to parse without.
func (a *api) isRequired(f *field) bool {
	if f.mapValue {
		return false
	}
	if a.fieldRules(f).GetRequired() || f.Required {
		return true
	}
	var required bool
	if a.fact("field", f.Name, f.parent.file, "aip.required", &required) {
		return required
	}
	return hasBehavior(f, "required")
}

// isOutputOnly reports a field only the service sets: kiln's fact
// aip.output_only.
func (a *api) isOutputOnly(f *field) bool {
	if f.mapValue {
		return false
	}
	var out bool
	if a.fact("field", f.Name, f.parent.file, "aip.output_only", &out) {
		return out
	}
	return hasBehavior(f, "output_only")
}

// hasBehavior reports a google.api.field_behavior value of f, for a field
// kiln has no facts of.
func hasBehavior(f *field, b string) bool {
	for _, x := range f.Behavior {
		if x == b {
			return true
		}
	}
	return false
}

// walk is one schema walk's state: the message types open on the current
// branch (see messageSchemaPath), whether the schema describes a tool's
// input -- what a caller sends, which leaves out the fields a server sets --
// whether the walk is beneath an input field whose rules are switched off
// with IGNORE_ALWAYS (see unruledInput), and the messages written once under
// the root's $defs (see schema_defs.go): which ones, and those written so far.
type walk struct {
	open    map[string]bool
	input   bool
	unruled bool
	shared  map[defKey]bool
	defs    map[string]any
	// depth is how many messages deep the walk is (the request is 0), and
	// inDef whether it is writing a $defs entry: with first-sentence
	// descriptions, what is past shortDepth or shared keeps a description's
	// first sentence.
	depth int
	inDef bool
}

// short reports whether f's description keeps only its first sentence here.
func (a *api) short(f *field, w *walk) bool {
	return (w.inDef || w.depth >= shortDepth) && a.firstSentenceOnly(f.Name)
}

// messageSchema is the JSON Schema of a message, with schemaDesc as the
// root description when it is not empty (the MCP inputSchema convention).
func (a *api) messageSchema(m *message, openAI bool, schemaDesc string) map[string]any {
	return a.rootSchema(m, openAI, schemaDesc, false)
}

// inputSchema is messageSchema for a tool's input: OUTPUT_ONLY fields -- a
// name, an etag, a state, the timestamps a server sets -- are left out at any
// depth, since a caller sending them is ignored or refused.
func (a *api) inputSchema(m *message, openAI bool, schemaDesc string) map[string]any {
	return a.rootSchema(m, openAI, schemaDesc, true)
}

// rootSchema is m's schema, inline at the root, with the messages it shares
// among its fields under $defs.
func (a *api) rootSchema(m *message, openAI bool, schemaDesc string, input bool) map[string]any {
	w := &walk{open: map[string]bool{}, input: input, shared: a.sharedDefs(m, input), defs: map[string]any{}, depth: -1}
	schema := a.messageSchemaPath(m, openAI, schemaDesc, w)
	if len(w.defs) > 0 {
		schema["$defs"] = w.defs
	}
	return schema
}

// schemaJSON is a schema as JSON. encoding/json writes map keys sorted, so
// the bytes are the same on every run.
func schemaJSON(s map[string]any) string {
	b, err := json.Marshal(s)
	if err != nil {
		panic(fmt.Sprintf("marshal schema: %v", err))
	}
	return string(b)
}

// outputSchemaFor is m's schema as the outputSchema of the tool of method,
// as JSON; empty when the tool declares none (feature output_schema, else
// the parameter).
func (a *api) outputSchemaFor(method string, m *message) string {
	if !a.declaresOutputSchema(method) {
		return ""
	}
	return schemaJSON(a.messageSchema(m, false, ""))
}

// sharedRef is the $ref to m as the walk renders it here, writing its
// definition first if this is its first use; ok is false for a message
// rendered inline.
func (a *api) sharedRef(m *message, openAI bool, w *walk) (map[string]any, bool) {
	k := defKey{name: m.Name, unruled: w.unruled}
	if !w.shared[k] {
		return nil, false
	}
	if _, done := w.defs[k.ref()]; !done {
		w.defs[k.ref()] = nil // claimed: a cycle back to m refers rather than recurses
		open, inDef := w.open, w.inDef
		w.open, w.inDef = map[string]bool{}, true
		w.defs[k.ref()] = a.messageSchemaPath(m, openAI, "", w)
		w.open, w.inDef = open, inDef
	}
	return map[string]any{"$ref": "#/$defs/" + k.ref()}, true
}

// messageSchemaPath is messageSchema carrying the set of message types
// already open on the current branch. At the point a cycle closes, the walk
// stops and emits a permissive object.
func (a *api) messageSchemaPath(m *message, openAI bool, schemaDesc string, w *walk) map[string]any {
	if w.open[m.Name] {
		return map[string]any{
			"type":                 "object",
			"additionalProperties": true,
			"description":          fmt.Sprintf("Recursive reference to %s; nested occurrences are not expanded.", m.Name),
		}
	}
	w.open[m.Name] = true
	defer delete(w.open, m.Name)
	defer func(depth int) { w.depth = depth }(w.depth)
	w.depth++

	required, props := []string{}, map[string]any{}
	oneOfGroups := map[string][]map[string]any{}
	for _, f := range m.fields {
		if w.input && a.isOutputOnly(f) {
			continue
		}
		name := f.name()
		if oo := f.realOneof(); oo != "" {
			if !openAI {
				oneOfGroups[oo] = append(oneOfGroups[oo], map[string]any{
					"properties": map[string]any{name: a.fieldSchemaPath(f, openAI, w)}, "required": []string{name},
				})
			} else {
				s := a.fieldSchemaPath(f, openAI, w)
				if t, ok := s["type"].(string); ok {
					s["type"] = []string{t, "null"}
				}
				s["description"] = fmt.Sprintf("Note: Part of the '%s' oneof group. Only one field in this group can be set. Setting multiple fields WILL result in an error.", oo)
				props[name] = s
				required = append(required, name)
			}
		} else {
			props[name] = a.fieldSchemaPath(f, openAI, w)
			if (a.isRequired(f) && !w.unruled) || openAI {
				required = append(required, name)
			}
		}
	}
	result := map[string]any{"type": "object", "properties": props, "required": required}
	if schemaDesc != "" {
		result["description"] = schemaDesc
	}
	if len(oneOfGroups) > 0 {
		var anyOf []map[string]any
		for _, oo := range m.Oneofs {
			if oo.Synthetic {
				continue
			}
			entries, ok := oneOfGroups[oo.Name]
			if !ok {
				continue
			}
			anyOf = append(anyOf, map[string]any{"oneOf": entries, "$comment": "Protobuf oneOf group."})
		}
		result["anyOf"] = anyOf
	}
	if openAI {
		result["additionalProperties"] = false
		if t, ok := result["type"].(string); ok {
			result["type"] = []string{t, "null"}
		}
	}
	return result
}

// mcpField is (mcp.v1.field) of f, or nil.
func mcpField(f *field) *mcpv1.McpFieldOptions {
	if f.mapValue {
		return nil
	}
	opts := &mcpv1.McpFieldOptions{}
	if !option(f.Node, "mcp.v1.field", opts) {
		return nil
	}
	return opts
}

// fieldDescription is the description of (mcp.v1.field) if set, otherwise
// the fallback (the leading comment).
func fieldDescription(f *field, fallback string) string {
	if opts := mcpField(f); opts.GetDescription() != "" {
		return opts.GetDescription()
	}
	return fallback
}

// applyMCPFieldOptions applies (mcp.v1.field) to the schema. Its format
// overrides one from buf.validate. For an enum field, the enum's own
// descriptions win over the field's.
func applyMCPFieldOptions(f *field, schema map[string]any, descFallback string) {
	opts := mcpField(f)
	if opts == nil {
		if descFallback != "" {
			schema["description"] = descFallback
		}
		return
	}
	if f.Type == "enum" && schema["description"] != nil && schema["description"] != "" {
		// The enum's descriptions, set by enumSchema, stay.
	} else if opts.GetDescription() != "" {
		schema["description"] = opts.GetDescription()
	} else if descFallback != "" {
		schema["description"] = descFallback
	}
	if len(opts.GetExamples()) > 0 {
		examples := make([]any, len(opts.GetExamples()))
		for i, e := range opts.GetExamples() {
			examples[i] = e
		}
		schema["examples"] = examples
	}
	if opts.GetDeprecated() {
		schema["deprecated"] = true
	}
	format := fieldFormatKeyword(opts.GetFormat())
	if format == "" {
		format = legacyFieldFormat(opts)
	}
	if format != "" {
		schema["format"] = format
	}
	// An explicit type overrides the inferred one. Numeric bounds survive a
	// numeric-to-numeric override and are dropped otherwise.
	if typ := fieldTypeKeyword(opts.GetType()); typ != "" && schema["type"] != typ {
		schema["type"] = typ
		if typ != "integer" && typ != "number" {
			delete(schema, "minimum")
			delete(schema, "maximum")
		}
	}
}

// fieldSchemaPath is the JSON Schema of a field, carrying the set of
// message types already open on this branch so a recursive field can be cut
// rather than followed.
func (a *api) fieldSchemaPath(f *field, openAI bool, w *walk) map[string]any {
	if !w.unruled && a.unruledInput(f, w) {
		w.unruled = true
		defer func() { w.unruled = false }()
	}
	if f.isMap() {
		schema := a.mapSchemaPath(f, openAI, w)
		if !openAI && !w.unruled {
			a.applyContainerRules(f, schema, false)
		}
		return schema
	}
	var schema map[string]any
	switch f.Type {
	case "message":
		schema = a.messageFieldSchemaPath(f, openAI, w)
	case "enum":
		if ref, ok := a.sharedEnum(f, w); ok {
			schema = ref
		} else {
			schema = a.enumSchema(f)
		}
	default:
		schema = scalarSchema(f, openAI)
	}
	desc := ""
	if !f.mapValue {
		desc = a.comment(f.parent.file, f.Node)
		if a.short(f, w) {
			desc = firstSentence(desc)
		}
	}
	if !f.isList() {
		if !w.unruled {
			a.applyRules(f, a.fieldRules(f), schema, openAI)
		}
		applyMCPFieldOptions(f, schema, desc)
		return schema
	}
	if !w.unruled {
		a.applyRules(f, a.itemRules(f), schema, openAI)
	}
	applyMCPFieldOptions(f, schema, desc)
	array := map[string]any{"type": "array", "items": schema}
	if !w.unruled {
		a.applyContainerRules(f, array, openAI)
	}
	return array
}

// unruledInput reports an input field of message type -- singular, repeated
// or a map of messages -- carrying (buf.validate.field).ignore =
// IGNORE_ALWAYS. protovalidate then checks nothing on it or inside the
// message it holds, so beneath it the schema states no rule and no required
// field (the canonical case is an AIP-134 Update's partial resource).
func (a *api) unruledInput(f *field, w *walk) bool {
	if !w.input || f.mapValue || f.Type != "message" {
		return false
	}
	rules := &validate.FieldRules{}
	if !option(f.Node, "buf.validate.field", rules) {
		return false
	}
	return rules.GetIgnore() == validate.Ignore_IGNORE_ALWAYS
}

// enumDescriptions holds the descriptions of an enum and of its values.
type enumDescriptions struct {
	enumDesc string
	values   map[string]string // value name -> description
}

func enumDescriptionsOf(e *enum) enumDescriptions {
	out := enumDescriptions{values: map[string]string{}}
	opts := &mcpv1.McpEnumOptions{}
	if option(e.Node, "mcp.v1.enum", opts) && opts.GetDescription() != "" {
		out.enumDesc = opts.GetDescription()
	}
	for _, v := range e.Values {
		vo := &mcpv1.McpEnumValueOptions{}
		if option(v.Node, "mcp.v1.enum_value", vo) && vo.GetDescription() != "" {
			out.values[shortName(v.Name)] = vo.GetDescription()
		}
	}
	return out
}

// valueNames are the names of an enum's values, in declaration order.
func valueNames(e *enum) []string {
	vals := make([]string, len(e.Values))
	for i, v := range e.Values {
		vals[i] = shortName(v.Name)
	}
	return vals
}

// enumSchema is the JSON Schema of the enum f holds. Feature enum_listing
// of the enum, else max_enum_values, says whether it is a list or a pattern.
func (a *api) enumSchema(f *field) map[string]any {
	e := a.enum(f.TypeName)
	if e == nil {
		return map[string]any{"type": "string"}
	}
	vals := valueNames(e)
	if a.enumAsPattern(e.Name, len(vals)) {
		return largeEnumSchema(e.Name, vals)
	}
	schema := map[string]any{"type": "string", "enum": vals}
	descs := enumDescriptionsOf(e)
	if descs.enumDesc != "" || len(descs.values) > 0 {
		var parts []string
		if descs.enumDesc != "" {
			parts = append(parts, strings.TrimSuffix(descs.enumDesc, "."))
		}
		for _, v := range vals {
			if d, ok := descs.values[v]; ok {
				parts = append(parts, fmt.Sprintf("%s: %s", v, d))
			}
		}
		schema["description"] = strings.Join(parts, ". ")
		if len(descs.values) > 0 {
			schema["enumDescriptions"] = descs.values
		}
	}
	return schema
}

// scalarSchema is the JSON Schema of a scalar field.
func scalarSchema(f *field, openAI bool) map[string]any {
	s := map[string]any{"type": kindToType(f.Type)}
	if f.Type == "bytes" {
		s["contentEncoding"] = "base64"
		if !openAI {
			s["format"] = "byte"
		}
	}
	return s
}

var strippedCommentPrefixes = []string{"buf:lint:", "@ignore-comment"}

// cleanComment drops the lines of lint directives and joins the rest into
// one line, for MCP descriptions.
func cleanComment(comment string) string {
	var out []string
outer:
	for _, line := range strings.Split(comment, "\n") {
		trimmed := strings.TrimSpace(line)
		for _, prefix := range strippedCommentPrefixes {
			if strings.HasPrefix(trimmed, prefix) {
				continue outer
			}
		}
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return strings.TrimSpace(strings.Join(out, " "))
}
