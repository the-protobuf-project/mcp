package main

// schema_defs.go keeps a tool's schema the size of its type graph rather
// than of every path through it. A message used from more than one field of
// the graph -- or on a cycle, which inlining could only cut -- is written
// once, under the root's $defs, and each field that holds it is a $ref
// there. A message held by a single field stays inline.
//
// The same message renders two ways inside an input: normally, and beneath
// an IGNORE_ALWAYS field (see unruledInput) with no rules and no required
// fields. Each way is its own definition.
//
// Enums are shared the same way, unless the list is shorter than the $ref
// that would replace it.

// wellKnown are the message types written as a JSON value of their own,
// never as an object of their fields.
var wellKnown = map[string]bool{
	"google.protobuf.Timestamp": true, "google.protobuf.Duration": true,
	"google.protobuf.Struct": true, "google.protobuf.Value": true, "google.protobuf.ListValue": true,
	"google.protobuf.FieldMask": true, "google.protobuf.Any": true,
	"google.protobuf.DoubleValue": true, "google.protobuf.FloatValue": true,
	"google.protobuf.Int32Value": true, "google.protobuf.UInt32Value": true,
	"google.protobuf.Int64Value": true, "google.protobuf.UInt64Value": true,
	"google.protobuf.StringValue": true, "google.protobuf.BoolValue": true, "google.protobuf.BytesValue": true,
}

// defKey is a message as it renders in one context.
type defKey struct {
	name    string
	unruled bool
}

// ref is the $defs entry's name: the full name, marked when it is the
// rule-free rendering.
func (k defKey) ref() string {
	if k.unruled {
		return k.name + "@partial"
	}
	return k.name
}

// sharedDefs walks root's type graph -- each message once per context -- and
// returns the messages to write under $defs: those held by two or more
// fields of the graph, and those on a cycle.
func (a *api) sharedDefs(root *message, input bool) map[defKey]bool {
	an := &analysis{api: a, input: input, sites: map[defKey]int{}, seen: map[defKey]bool{}, stack: map[defKey]bool{}, shared: map[defKey]bool{}}
	an.visit(defKey{name: root.Name}, root)
	for k, n := range an.sites {
		if n > 1 {
			an.shared[k] = true
		}
	}
	return an.shared
}

// analysis is one sharedDefs walk.
type analysis struct {
	*api
	input  bool
	sites  map[defKey]int
	seen   map[defKey]bool
	stack  map[defKey]bool
	shared map[defKey]bool
}

// visit walks m's fields, counting each message-typed one as a site of the
// message it holds, as fieldSchemaPath would render it.
func (an *analysis) visit(k defKey, m *message) {
	if an.stack[k] {
		an.shared[k] = true
		return
	}
	if an.seen[k] {
		return
	}
	an.seen[k], an.stack[k] = true, true
	defer delete(an.stack, k)
	w := &walk{input: an.input}
	for _, f := range m.fields {
		if an.input && an.isOutputOnly(f) {
			continue
		}
		if f.Type == "enum" {
			if e := an.enum(f.TypeName); e != nil && enumWorthSharing(e) {
				an.sites[defKey{name: e.Name}]++
			}
			continue
		}
		if f.Type != "message" || wellKnown[f.TypeName] {
			continue
		}
		held := an.message(f.TypeName)
		if held == nil {
			continue
		}
		c := defKey{name: held.Name, unruled: k.unruled || an.unruledInput(f, w)}
		an.sites[c]++
		an.visit(c, held)
	}
}

// enumWorthSharing reports whether the list of e is longer than a $ref to
// it: a small enum is cheaper inline wherever it is used.
func enumWorthSharing(e *enum) bool {
	size := 0
	for _, v := range e.Values {
		size += len(shortName(v.Name)) + 3 // quotes and comma
	}
	return size > len(`{"$ref":"#/$defs/"}`)+len(e.Name)
}

// sharedEnum is the $ref to the enum f holds, writing its definition first
// if this is its first use; ok is false for an enum written inline.
func (a *api) sharedEnum(f *field, w *walk) (map[string]any, bool) {
	k := defKey{name: f.TypeName}
	if !w.shared[k] {
		return nil, false
	}
	if _, done := w.defs[k.ref()]; !done {
		w.defs[k.ref()] = a.enumSchema(f)
	}
	return map[string]any{"$ref": "#/$defs/" + k.ref()}, true
}
