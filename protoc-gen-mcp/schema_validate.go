package main

import (
	"math"

	"buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go/buf/validate"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// fieldRules returns the buf.validate rules declared on f, or nil when there
// are none or they are switched off with IGNORE_ALWAYS.
func (a *api) fieldRules(f *field) *validate.FieldRules {
	if f.mapValue {
		return nil
	}
	rules := &validate.FieldRules{}
	if !option(f.Node, "buf.validate.field", rules) || rules.GetIgnore() == validate.Ignore_IGNORE_ALWAYS {
		return nil
	}
	return rules
}

// openAIUnsupportedKeywords are validation keywords OpenAI strict Structured
// Outputs rejects.
var openAIUnsupportedKeywords = []string{"minLength", "maxLength", "uniqueItems", "minProperties", "maxProperties"}

// applyRules adds the JSON Schema keywords of rules to schema, the schema of
// one value of f. Only rules JSON Schema can state exactly are mapped; CEL,
// predefined rules and exclusive-outside ranges are left to the server.
func (a *api) applyRules(f *field, rules *validate.FieldRules, schema map[string]any, openAI bool) {
	if rules == nil {
		return
	}
	constraints := a.scalarConstraints(f, rules)
	if openAI {
		restrictToOpenAI(constraints)
	}
	if len(constraints) == 0 {
		return
	}
	// IGNORE_IF_ZERO_VALUE accepts the zero value unconditionally.
	if rules.GetIgnore() == validate.Ignore_IGNORE_IF_ZERO_VALUE {
		zero, ok := a.zeroValue(f)
		if ok && !openAI {
			schema["anyOf"] = []map[string]any{{"const": zero}, constraints}
		}
		return
	}
	for k, v := range constraints {
		schema[k] = v
	}
}

// restrictToOpenAI rewrites constraints to the OpenAI strict subset.
func restrictToOpenAI(constraints map[string]any) {
	if v, ok := constraints["const"]; ok {
		delete(constraints, "const")
		constraints["enum"] = []any{v}
	}
	for _, k := range openAIUnsupportedKeywords {
		delete(constraints, k)
	}
	if format, ok := constraints["format"].(string); ok && !openAIFormats[format] {
		delete(constraints, "format")
	}
}

// openAIFormats are the string formats OpenAI strict Structured Outputs accepts.
var openAIFormats = map[string]bool{
	"date-time": true, "time": true, "date": true, "duration": true,
	"email": true, "hostname": true, "ipv4": true, "ipv6": true, "uuid": true,
}

// applyContainerRules adds the item or pair counts of f's repeated or map
// rules to schema, the schema of the whole list or map.
func (a *api) applyContainerRules(f *field, schema map[string]any, openAI bool) {
	rules := a.fieldRules(f)
	if r := rules.GetRepeated(); r != nil {
		if r.HasMinItems() {
			schema["minItems"] = r.GetMinItems()
		}
		if r.HasMaxItems() {
			schema["maxItems"] = r.GetMaxItems()
		}
		if r.GetUnique() {
			schema["uniqueItems"] = true
		}
	}
	if r := rules.GetMap(); r != nil {
		if r.HasMinPairs() {
			schema["minProperties"] = r.GetMinPairs()
		}
		if r.HasMaxPairs() {
			schema["maxProperties"] = r.GetMaxPairs()
		}
	}
	if openAI {
		restrictToOpenAI(schema)
	}
}

// itemRules returns the rules of each element of a repeated field, or nil
// when they are switched off with IGNORE_ALWAYS.
func (a *api) itemRules(f *field) *validate.FieldRules {
	items := a.fieldRules(f).GetRepeated().GetItems()
	if items.GetIgnore() == validate.Ignore_IGNORE_ALWAYS {
		return nil
	}
	return items
}

func (a *api) scalarConstraints(f *field, rules *validate.FieldRules) map[string]any {
	switch {
	case rules.GetString() != nil:
		return stringConstraints(rules.GetString())
	case rules.GetEnum() != nil && f.Type == "enum":
		if e := a.enum(f.TypeName); e != nil {
			return enumConstraints(e, rules.GetEnum())
		}
		return nil
	case rules.GetBool() != nil && rules.GetBool().HasConst():
		return map[string]any{"const": rules.GetBool().GetConst()}
	}
	switch kindToType(f.Type) {
	case "integer":
		return numberConstraints(numericRules(rules), true)
	case "number":
		return numberConstraints(numericRules(rules), false)
	}
	return nil
}

func stringConstraints(r *validate.StringRules) map[string]any {
	c := map[string]any{}
	if r.HasConst() {
		c["const"] = r.GetConst()
	}
	if len(r.GetIn()) > 0 {
		c["enum"] = r.GetIn()
	}
	if r.HasLen() {
		c["minLength"] = r.GetLen()
		c["maxLength"] = r.GetLen()
	}
	if r.HasMinLen() {
		c["minLength"] = r.GetMinLen()
	}
	if r.HasMaxLen() {
		c["maxLength"] = r.GetMaxLen()
	}
	if r.HasPattern() {
		c["pattern"] = r.GetPattern()
	}
	if format := stringFormat(r); format != "" {
		c["format"] = format
	}
	return c
}

func stringFormat(r *validate.StringRules) string {
	switch {
	case r.GetEmail():
		return "email"
	case r.GetHostname():
		return "hostname"
	case r.GetIpv4():
		return "ipv4"
	case r.GetIpv6():
		return "ipv6"
	case r.GetUri():
		return "uri"
	case r.GetUriRef():
		return "uri-reference"
	case r.GetUuid():
		return "uuid"
	}
	return ""
}

// valueByNumber is the first value of e with number n.
func valueByNumber(e *enum, n int32) (string, bool) {
	for _, v := range e.Values {
		if v.Number == n {
			return shortName(v.Name), true
		}
	}
	return "", false
}

// enumConstraints narrows the enum's value names to those the rules allow.
// defined_only needs no keyword: the schema already lists only defined values.
func enumConstraints(e *enum, r *validate.EnumRules) map[string]any {
	if r.HasConst() {
		if n, ok := valueByNumber(e, r.GetConst()); ok {
			return map[string]any{"const": n}
		}
		return nil
	}
	if len(r.GetIn()) == 0 && len(r.GetNotIn()) == 0 {
		return nil
	}
	allowed := map[int32]bool{}
	if len(r.GetIn()) > 0 {
		for _, n := range r.GetIn() {
			allowed[n] = true
		}
	} else {
		for _, v := range e.Values {
			allowed[v.Number] = true
		}
	}
	for _, n := range r.GetNotIn() {
		delete(allowed, n)
	}
	var names []string
	for _, v := range e.Values {
		if allowed[v.Number] {
			names = append(names, shortName(v.Name))
		}
	}
	return map[string]any{"enum": names}
}

// numericRules returns the populated numeric rule message (Int32Rules,
// DoubleRules, ...). They share one shape, so one reflective reader covers
// every kind.
func numericRules(rules *validate.FieldRules) protoreflect.Message {
	m := rules.ProtoReflect()
	fd := m.WhichOneof(m.Descriptor().Oneofs().ByName("type"))
	if fd == nil || fd.Kind() != protoreflect.MessageKind {
		return nil
	}
	return m.Get(fd).Message()
}

func numberConstraints(r protoreflect.Message, integer bool) map[string]any {
	if r == nil {
		return nil
	}
	fields := r.Descriptor().Fields()
	if fd := fields.ByName("const"); fd != nil && r.Has(fd) {
		return map[string]any{"const": r.Get(fd).Interface()}
	}
	c := map[string]any{}
	if fd := fields.ByName("in"); fd != nil && r.Has(fd) {
		list := r.Get(fd).List()
		values := make([]any, list.Len())
		for i := range values {
			values[i] = list.Get(i).Interface()
		}
		c["enum"] = values
	}
	lowerField, lower, hasLower := bound(r, "greater_than")
	upperField, upper, hasUpper := bound(r, "less_than")
	// gt > lt means "outside the range"; leave it to the server.
	if hasLower && hasUpper && lower > upper {
		return c
	}
	if hasLower {
		setBound(c, lowerField == "gt", lower, integer, "minimum", "exclusiveMinimum", 1)
	}
	if hasUpper {
		setBound(c, upperField == "lt", upper, integer, "maximum", "exclusiveMaximum", -1)
	}
	return c
}

// bound reads the populated member of the named oneof (gt/gte or lt/lte).
func bound(r protoreflect.Message, oneof string) (protoreflect.Name, float64, bool) {
	od := r.Descriptor().Oneofs().ByName(protoreflect.Name(oneof))
	if od == nil {
		return "", 0, false
	}
	fd := r.WhichOneof(od)
	if fd == nil {
		return "", 0, false
	}
	switch v := r.Get(fd).Interface().(type) {
	case int32:
		return fd.Name(), float64(v), true
	case uint32:
		return fd.Name(), float64(v), true
	case float32:
		return fd.Name(), float64(v), true
	case float64:
		return fd.Name(), v, true
	}
	return "", 0, false
}

// setBound writes an inclusive or exclusive bound. Integer exclusive bounds
// become inclusive by stepping one towards the range.
func setBound(c map[string]any, exclusive bool, v float64, integer bool, inclusiveKey, exclusiveKey string, step float64) {
	switch {
	case !exclusive && integer:
		c[inclusiveKey] = int64(v)
	case !exclusive:
		c[inclusiveKey] = v
	case integer && !math.IsInf(v+step, 0):
		c[inclusiveKey] = int64(v + step)
	default:
		c[exclusiveKey] = v
	}
}

// zeroValue returns the JSON value protojson reads as f's zero value.
func (a *api) zeroValue(f *field) (any, bool) {
	switch kindToType(f.Type) {
	case "string":
		if f.Type == "enum" {
			e := a.enum(f.TypeName)
			if e == nil {
				return nil, false
			}
			return valueByNumber(e, 0)
		}
		return "", true
	case "integer", "number":
		return 0, true
	case "boolean":
		return false, true
	}
	return nil, false
}
