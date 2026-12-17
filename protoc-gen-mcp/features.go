package main

import (
	"fmt"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/pluginpb"

	"github.com/the-protobuf-project/mcp/v2/protoc-gen-mcp/internal/mcpv1"
)

// features holds the resolved google.protobuf.FeatureSet of every element
// of the request: the defaults of its file's edition, then what the file
// and each enclosing element set, then what the element sets. It holds the
// standard features and (mcp.v1.codegen).
//
// The features are read from the request's descriptors, from
// source_file_descriptors when the request has them, so features with
// source retention are there too. proto2 and proto3 files cannot set
// features; what their syntax means (required, groups, packed, proto3
// optional) is turned into the features it stands for, as protoc does.
type features struct {
	// byKey is keyed by kind and name: "file:a/b.proto", "message:a.B",
	// "field:a.B.c", "oneof:a.B.o", "enum:a.E", "value:a.E_X",
	// "service:a.S", "method:a.S.M".
	byKey map[string]*descriptorpb.FeatureSet
}

// defaults are the FeatureSetDefaults of the standard features and of
// (mcp.v1.codegen), computed by protoc from features.proto.
var defaults = func() *descriptorpb.FeatureSetDefaults {
	d := &descriptorpb.FeatureSetDefaults{}
	if err := proto.Unmarshal(mcpv1.Defaults, d); err != nil {
		panic(fmt.Sprintf("internal/mcpv1/defaults.binpb: %v", err))
	}
	return d
}()

// editionOf is the edition of a file: proto2 and proto3 are
// EDITION_PROTO2 and EDITION_PROTO3.
func editionOf(f *descriptorpb.FileDescriptorProto) descriptorpb.Edition {
	switch f.GetSyntax() {
	case "", "proto2":
		return descriptorpb.Edition_EDITION_PROTO2
	case "proto3":
		return descriptorpb.Edition_EDITION_PROTO3
	}
	return f.GetEdition()
}

// editionDefaults is the FeatureSet every element of a file in edition e
// starts from.
func editionDefaults(e descriptorpb.Edition) (*descriptorpb.FeatureSet, error) {
	var best *descriptorpb.FeatureSetDefaults_FeatureSetEditionDefault
	for _, d := range defaults.GetDefaults() {
		if d.GetEdition() <= e {
			best = d
		}
	}
	if best == nil || e > defaults.GetMaximumEdition() {
		return nil, fmt.Errorf("protoc-gen-mcp has no feature defaults for %s", e)
	}
	fs := proto.Clone(best.GetFixedFeatures()).(*descriptorpb.FeatureSet)
	proto.Merge(fs, best.GetOverridableFeatures())
	return fs, nil
}

// resolveFeatures resolves the features of every file of req.
func resolveFeatures(req *pluginpb.CodeGeneratorRequest) (*features, error) {
	source := map[string]*descriptorpb.FileDescriptorProto{}
	for _, f := range req.GetSourceFileDescriptors() {
		source[f.GetName()] = f
	}
	r := &features{byKey: map[string]*descriptorpb.FeatureSet{}}
	for _, f := range req.GetProtoFile() {
		if s := source[f.GetName()]; s != nil {
			f = s
		}
		if err := r.file(f); err != nil {
			return nil, err
		}
	}
	return r, nil
}

// child is parent with own merged over it.
func child(parent, own *descriptorpb.FeatureSet) *descriptorpb.FeatureSet {
	fs := proto.Clone(parent).(*descriptorpb.FeatureSet)
	if own != nil {
		proto.Merge(fs, own)
	}
	return fs
}

func (r *features) file(f *descriptorpb.FileDescriptorProto) error {
	e := editionOf(f)
	base, err := editionDefaults(e)
	if err != nil {
		return fmt.Errorf("%s: %w", f.GetName(), err)
	}
	fs := child(base, f.GetOptions().GetFeatures())
	r.byKey["file:"+f.GetName()] = fs
	scope := f.GetPackage()
	for _, m := range f.GetMessageType() {
		r.message(e, fs, scope, m)
	}
	for _, en := range f.GetEnumType() {
		r.enum(fs, scope, en)
	}
	for _, x := range f.GetExtension() {
		r.field(e, fs, scope, x)
	}
	for _, s := range f.GetService() {
		sfs := child(fs, s.GetOptions().GetFeatures())
		name := join(scope, s.GetName())
		r.byKey["service:"+name] = sfs
		for _, m := range s.GetMethod() {
			r.byKey["method:"+join(name, m.GetName())] = child(sfs, m.GetOptions().GetFeatures())
		}
	}
	return nil
}

func (r *features) message(e descriptorpb.Edition, parent *descriptorpb.FeatureSet, scope string, m *descriptorpb.DescriptorProto) {
	name := join(scope, m.GetName())
	fs := child(parent, m.GetOptions().GetFeatures())
	r.byKey["message:"+name] = fs
	oneofs := make([]*descriptorpb.FeatureSet, len(m.GetOneofDecl()))
	for i, o := range m.GetOneofDecl() {
		oneofs[i] = child(fs, o.GetOptions().GetFeatures())
		r.byKey["oneof:"+join(name, o.GetName())] = oneofs[i]
	}
	for _, f := range m.GetField() {
		p := fs
		if f.OneofIndex != nil && int(f.GetOneofIndex()) < len(oneofs) {
			p = oneofs[f.GetOneofIndex()]
		}
		r.field(e, p, name, f)
	}
	for _, x := range m.GetExtension() {
		r.field(e, fs, name, x)
	}
	for _, n := range m.GetNestedType() {
		r.message(e, fs, name, n)
	}
	for _, en := range m.GetEnumType() {
		r.enum(fs, name, en)
	}
}

func (r *features) field(e descriptorpb.Edition, parent *descriptorpb.FeatureSet, scope string, f *descriptorpb.FieldDescriptorProto) {
	fs := child(parent, legacy(e, f))
	if own := f.GetOptions().GetFeatures(); own != nil {
		proto.Merge(fs, own)
	}
	r.byKey["field:"+join(scope, f.GetName())] = fs
}

// legacy returns the features that a proto2 or proto3 field states with its
// syntax, or nil.
func legacy(e descriptorpb.Edition, f *descriptorpb.FieldDescriptorProto) *descriptorpb.FeatureSet {
	if e != descriptorpb.Edition_EDITION_PROTO2 && e != descriptorpb.Edition_EDITION_PROTO3 {
		return nil
	}
	fs := &descriptorpb.FeatureSet{}
	set := false
	if f.GetLabel() == descriptorpb.FieldDescriptorProto_LABEL_REQUIRED {
		fs.FieldPresence = descriptorpb.FeatureSet_LEGACY_REQUIRED.Enum()
		set = true
	}
	if f.GetProto3Optional() {
		fs.FieldPresence = descriptorpb.FeatureSet_EXPLICIT.Enum()
		set = true
	}
	if f.GetType() == descriptorpb.FieldDescriptorProto_TYPE_GROUP {
		fs.MessageEncoding = descriptorpb.FeatureSet_DELIMITED.Enum()
		set = true
	}
	if f.GetOptions() != nil && f.GetOptions().Packed != nil {
		if f.GetOptions().GetPacked() {
			fs.RepeatedFieldEncoding = descriptorpb.FeatureSet_PACKED.Enum()
		} else {
			fs.RepeatedFieldEncoding = descriptorpb.FeatureSet_EXPANDED.Enum()
		}
		set = true
	}
	if !set {
		return nil
	}
	return fs
}

func (r *features) enum(parent *descriptorpb.FeatureSet, scope string, en *descriptorpb.EnumDescriptorProto) {
	fs := child(parent, en.GetOptions().GetFeatures())
	r.byKey["enum:"+join(scope, en.GetName())] = fs
	// Enum values are named in the enum's scope, not inside the enum.
	for _, v := range en.GetValue() {
		r.byKey["value:"+join(scope, v.GetName())] = child(fs, v.GetOptions().GetFeatures())
	}
}

// join is a full name in scope.
func join(scope, name string) string {
	if scope == "" {
		return name
	}
	return scope + "." + name
}

// of returns the resolved features of an element, or the defaults of the
// newest edition when the request does not hold it.
func (r *features) of(kind, name string) *descriptorpb.FeatureSet {
	if fs := r.byKey[kind+":"+name]; fs != nil {
		return fs
	}
	return &descriptorpb.FeatureSet{}
}

// codegen is (mcp.v1.codegen) of an element.
func (r *features) codegen(kind, name string) *mcpv1.McpFeatures {
	fs := r.of(kind, name)
	m, _ := proto.GetExtension(fs, mcpv1.E_Codegen).(*mcpv1.McpFeatures)
	return m
}

// The plugin's features, each resolved on the element it is read on, then
// the parameter, then the old behaviour. See protobuf/mcp/v1/features.proto.

// annotatedOnly reports whether only RPCs with (mcp.v1.tool) of the
// service become tools.
func (a *api) annotatedOnly(service string) bool {
	switch a.features.codegen("service", service).GetToolSelection() {
	case mcpv1.McpFeatures_TOOL_SELECTION_ALL:
		return false
	case mcpv1.McpFeatures_TOOL_SELECTION_ANNOTATED:
		return true
	}
	return a.p.annotated
}

// declaresOutputSchema reports whether the tool of a method has an
// outputSchema.
func (a *api) declaresOutputSchema(method string) bool {
	switch a.features.codegen("method", method).GetOutputSchema() {
	case mcpv1.McpFeatures_OUTPUT_SCHEMA_DECLARED:
		return true
	case mcpv1.McpFeatures_OUTPUT_SCHEMA_OMITTED:
		return false
	}
	return a.p.outputSchema
}

// firstSentenceOnly reports whether the field's description may be cut to
// its first sentence where the schema is deep or shared.
func (a *api) firstSentenceOnly(field string) bool {
	switch a.features.codegen("field", field).GetDescriptionStyle() {
	case mcpv1.McpFeatures_DESCRIPTION_STYLE_FULL:
		return false
	case mcpv1.McpFeatures_DESCRIPTION_STYLE_FIRST_SENTENCE:
		return true
	}
	return a.p.shortDescriptions
}

// enumAsPattern reports whether an enum of n values is written as a
// pattern, not as the list of its values.
func (a *api) enumAsPattern(enum string, n int) bool {
	switch a.features.codegen("enum", enum).GetEnumListing() {
	case mcpv1.McpFeatures_ENUM_LISTING_FULL:
		return false
	case mcpv1.McpFeatures_ENUM_LISTING_PATTERN:
		return true
	}
	return a.p.maxEnumValues > 0 && n > a.p.maxEnumValues
}
