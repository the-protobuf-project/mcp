package main

import (
	"fmt"
	"strings"

	"github.com/the-protobuf-project/kiln/abi/go/factsv1"
	"github.com/the-protobuf-project/kiln/abi/go/irv1"
	"github.com/the-protobuf-project/kiln/abi/go/plugin"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// api is kiln's graph of the request, indexed for the generators, with its
// facts. The graph has the standard editions features resolved: a field says
// whether it is required, packed or delimited, and an enum whether it is closed.
//
// Only the files to generate are decoded up front. A file that is only
// imported is decoded, graph or facts, the first time the generators follow
// a type into it (the schema of an imported message, an enum, a progress
// result), and then once: most of the request is dependencies that the
// output never reads.
type api struct {
	g *plugin.Gen
	// files holds the graph of each file decoded so far, nil for a file
	// kiln has no graph of.
	files map[string]*irv1.File
	// factsOf says whose facts are in facts.
	factsOf map[string]bool
	facts   map[factsv1.Name]*factsv1.Node
	// order are the files to generate, in the order of kiln's graph.
	order    []string
	generate map[string]bool
	// messages and enums are those of the decoded files, by full name.
	messages map[string]*message
	enums    map[string]*enum
	p        params
	// toolsOf caches the tools of each service, by its full name.
	toolsOf map[string][]*tool
	// err is the first file that did not decode while generating.
	err error
}

// message is a message of the graph and the file it is declared in.
type message struct {
	*irv1.Message
	file string
	// fields are the message's fields, in declaration order.
	fields []*field
}

// enum is an enum of the graph and the file it is declared in.
type enum struct {
	*irv1.Enum
	file string
}

// field is a field of a message. A map's value is a field too, with
// mapValue set: it has no name, options or comment of its own.
type field struct {
	*irv1.Field
	parent   *message
	mapValue bool
}

// newAPI decodes and indexes the graph of the files to generate.
func newAPI(g *plugin.Gen, p params) (*api, error) {
	a := &api{
		g: g, files: map[string]*irv1.File{}, factsOf: map[string]bool{},
		facts: map[factsv1.Name]*factsv1.Node{}, generate: map[string]bool{},
		messages: map[string]*message{}, enums: map[string]*enum{}, p: p,
		toolsOf: map[string][]*tool{},
	}
	for _, fd := range g.Generate {
		a.generate[fd.Path()] = true
	}
	c, err := g.Context()
	if err != nil {
		return nil, err
	}
	// The Context lists the files in the order of the graph.
	for _, cf := range c.GetFiles() {
		if path := cf.GetPath(); a.generate[path] {
			a.order = append(a.order, path)
		}
	}
	for _, fd := range g.Generate {
		f, err := g.IRFile(fd.Path())
		if err != nil {
			return nil, err
		}
		if f == nil {
			return nil, fmt.Errorf("kiln sent no graph of %s", fd.Path())
		}
		a.index(fd.Path(), f)
	}
	if len(a.order) != len(g.Generate) {
		return nil, fmt.Errorf("kiln's Context lists %d of the %d files to generate", len(a.order), len(g.Generate))
	}
	return a, nil
}

// index adds the graph f of the file at path.
func (a *api) index(path string, f *irv1.File) {
	a.files[path] = f
	if f == nil {
		return
	}
	a.addMessages(f.Name, f.Messages)
	for j := range f.Enums {
		a.enums[f.Enums[j].Name] = &enum{Enum: &f.Enums[j], file: f.Name}
	}
}

// fail keeps the first error of a lazy decode, which generate returns.
func (a *api) fail(err error) {
	if a.err == nil {
		a.err = err
	}
}

// file is the graph of the file at path, decoded the first time it is asked
// for, or nil when kiln has none.
func (a *api) file(path string) *irv1.File {
	if f, ok := a.files[path]; ok {
		return f
	}
	f, err := a.g.IRFile(path)
	if err != nil {
		a.fail(err)
		f = nil
	}
	a.index(path, f)
	return f
}

// declare decodes the file that declares the type full, if any.
func (a *api) declare(full string) {
	d, err := a.g.Files.FindDescriptorByName(protoreflect.FullName(full))
	if err != nil {
		return
	}
	a.file(d.ParentFile().Path())
}

// message is the message called full, or nil.
func (a *api) message(full string) *message {
	if m, ok := a.messages[full]; ok {
		return m
	}
	a.declare(full)
	return a.messages[full]
}

// enum is the enum called full, or nil.
func (a *api) enum(full string) *enum {
	if e, ok := a.enums[full]; ok {
		return e
	}
	a.declare(full)
	return a.enums[full]
}

func (a *api) addMessages(file string, ms []irv1.Message) {
	for i := range ms {
		m := &message{Message: &ms[i], file: file}
		for j := range m.Fields {
			m.fields = append(m.fields, &field{Field: &m.Fields[j], parent: m})
		}
		a.messages[m.Name] = m
		a.addMessages(file, m.Messages)
		for j := range m.Enums {
			a.enums[m.Enums[j].Name] = &enum{Enum: &m.Enums[j], file: file}
		}
	}
}

// comment is the comment of a node of file, cleaned. Only the files to
// generate give their comments: protoc sends no comments of the files that
// are only imported, so the output must not depend on them.
func (a *api) comment(file string, n irv1.Node) string {
	if !a.generate[file] {
		return ""
	}
	return cleanComment(n.Comment)
}

// fact decodes the fact key of a node into v, and reports whether the node
// has it.
func (a *api) fact(kind, name, file, key string, v any) bool {
	if !a.factsOf[file] {
		a.factsOf[file] = true
		d, err := a.g.FactsFile(file)
		if err != nil {
			a.fail(err)
			return false
		}
		for k, n := range d.Index() {
			a.facts[k] = n
		}
	}
	node := a.facts[factsv1.Name{Kind: kind, Name: name, File: file}]
	if node == nil {
		return false
	}
	f, ok := node.Facts[key]
	return ok && f.Decode(v) == nil
}

// option decodes the option called name (an extension's full name) of a
// node into m, and reports whether the node sets it.
func option(n irv1.Node, name string, m proto.Message) bool {
	found := false
	for _, o := range n.Options {
		if o.Name != name {
			continue
		}
		// Repeated occurrences of a message option merge, as protobuf does.
		if (proto.UnmarshalOptions{Merge: true}).Unmarshal(o.Value, m) == nil {
			found = true
		}
	}
	return found
}

// shortName is the last part of a full name.
func shortName(full string) string {
	return full[strings.LastIndex(full, ".")+1:]
}

// isList reports a repeated field that is not a map.
func (f *field) isList() bool { return !f.mapValue && f.Cardinality == "repeated" }

// isMap reports a map field.
func (f *field) isMap() bool { return !f.mapValue && f.Cardinality == "map" }

// value is the field of a map's values.
func (f *field) value() *field {
	v := *f.Field
	v.Options = nil
	v.Comment = ""
	return &field{Field: &v, parent: f.parent, mapValue: true}
}

// name is the field's name, as protoc writes it in the descriptor.
func (f *field) name() string { return shortName(f.Name) }

// realOneof is the name of the oneof the field is in, or "" when it is in
// none or in the synthetic one of a proto3 optional field.
func (f *field) realOneof() string {
	if f.mapValue || f.Oneof == "" {
		return ""
	}
	for _, o := range f.parent.Oneofs {
		if o.Name == f.Oneof && o.Synthetic {
			return ""
		}
	}
	return f.Oneof
}
