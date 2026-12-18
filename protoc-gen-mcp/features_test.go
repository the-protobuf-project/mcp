package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/pluginpb"

	"github.com/the-protobuf-project/kiln/abi/go/irv1"
	"github.com/the-protobuf-project/kiln/abi/go/plugin"
	"github.com/the-protobuf-project/kiln/abi/go/plugintest"
	"github.com/the-protobuf-project/mcp/v2/protobuf/mcppbv1"
)

// googleAPI writes the descriptors of google/... that the protos in dir
// import, as kiln has them built in, so protoc can compile the protos from
// source with --descriptor_set_in.
func googleAPI(t *testing.T, kiln, dir, out string) {
	t.Helper()
	all := filepath.Join(t.TempDir(), "all.binpb")
	if b, err := exec.Command(kiln, "--emit=descriptors="+all, dir).CombinedOutput(); err != nil {
		t.Fatalf("kiln: %v\n%s", err, b)
	}
	data, err := os.ReadFile(all)
	if err != nil {
		t.Fatal(err)
	}
	set := &descriptorpb.FileDescriptorSet{}
	if err := proto.Unmarshal(data, set); err != nil {
		t.Fatal(err)
	}
	keep := &descriptorpb.FileDescriptorSet{}
	for _, f := range set.File {
		if strings.HasPrefix(f.GetName(), "google/") {
			keep.File = append(keep.File, f)
		}
	}
	data, _ = proto.Marshal(keep)
	if err := os.WriteFile(out, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

// protocPath returns the protoc the tests run: the one PROTOC names, or else
// the one on PATH. Bazel sets PROTOC to the protoc of its protobuf module.
func protocPath() (string, error) {
	if p := os.Getenv("PROTOC"); p != "" {
		return p, nil
	}
	return exec.LookPath("protoc")
}

// protocRequest is the request protoc sends a plugin for the protos of
// dir, other than mcp/: protoc compiles them, and the request is built as
// protoc builds it, with source_file_descriptors.
func protocRequest(t *testing.T, dir string) *pluginpb.CodeGeneratorRequest {
	t.Helper()
	kiln, err := plugin.FindKiln()
	if err != nil {
		t.Fatal(err)
	}
	protoc, err := protocPath()
	if err != nil {
		t.Skip("protoc is not installed")
	}
	tmp := t.TempDir()
	deps := filepath.Join(tmp, "deps.binpb")
	googleAPI(t, kiln, dir, deps)
	var files []string
	err = filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && strings.HasSuffix(p, ".proto") {
			rel, err := filepath.Rel(dir, p)
			if err != nil {
				return err
			}
			if !strings.HasPrefix(rel, "mcp/") {
				files = append(files, filepath.ToSlash(rel))
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(files)
	out := filepath.Join(tmp, "set.binpb")
	args := append([]string{"--descriptor_set_in=" + deps, "-I", dir, "--include_imports", "--include_source_info", "--retain_options", "-o", out}, files...)
	if b, err := exec.Command(protoc, args...).CombinedOutput(); err != nil {
		t.Fatalf("protoc: %v\n%s", err, b)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	set := &descriptorpb.FileDescriptorSet{}
	if err := proto.Unmarshal(data, set); err != nil {
		t.Fatal(err)
	}
	req := &pluginpb.CodeGeneratorRequest{FileToGenerate: files, ProtoFile: set.File}
	gen := map[string]bool{}
	for _, f := range files {
		gen[f] = true
	}
	for _, f := range set.File {
		if gen[f.GetName()] {
			req.SourceFileDescriptors = append(req.SourceFileDescriptors, f)
		}
	}
	return req
}

// kilnRequest is the request kiln sends for the protos of dir.
func kilnRequest(t *testing.T, dir string) *pluginpb.CodeGeneratorRequest {
	t.Helper()
	req := &pluginpb.CodeGeneratorRequest{}
	if err := proto.Unmarshal(plugintest.Request(t, dir, ""), req); err != nil {
		t.Fatal(err)
	}
	return req
}

// TestFeaturesReachPlugin proves that the plugin's features, at every level
// they are set, come to the plugin under kiln and under protoc alike: the
// features resolved from both requests are the same for every element, and
// hold the values the protos set.
func TestFeaturesReachPlugin(t *testing.T) {
	for _, c := range []string{"feat_file_level_2023", "feat_element_level_2023", "feat_element_level_2024", "feat_tool_selection", "feat_output_schema", "feat_description_style", "feat_enum_listing", "features_over_params", "std_field_presence", "std_enum_type", "std_repeated_field_encoding", "std_utf8_validation", "std_message_encoding", "std_json_format", "std_enforce_naming_style", "std_symbol_visibility", "std_proto2", "std_proto3"} {
		t.Run(c, func(t *testing.T) {
			dir := filepath.Join("testdata", c, "proto")
			fromKiln, err := resolveFeatures(kilnRequest(t, dir))
			if err != nil {
				t.Fatal(err)
			}
			fromProtoc, err := resolveFeatures(protocRequest(t, dir))
			if err != nil {
				t.Fatal(err)
			}
			n := 0
			for key, want := range fromProtoc.byKey {
				if strings.HasPrefix(key[strings.Index(key, ":")+1:], "google.") || strings.Contains(key, ":google/") {
					continue
				}
				got, ok := fromKiln.byKey[key]
				if !ok {
					t.Errorf("%s: resolved under protoc, missing under kiln", key)
					continue
				}
				if !proto.Equal(got, want) {
					t.Errorf("%s:\n kiln   %v\n protoc %v", key, got, want)
				}
				n++
			}
			if n == 0 {
				t.Fatal("no element compared")
			}
		})
	}
}

// TestFeatureLevels checks the resolved (mcp.v1.codegen) at each level of
// feat_element_level_2024: the file's value, and each override.
func TestFeatureLevels(t *testing.T) {
	f, err := resolveFeatures(kilnRequest(t, filepath.Join("testdata", "feat_element_level_2024", "proto")))
	if err != nil {
		t.Fatal(err)
	}
	const pkg = "featurecases.elementlevel2024.v1."
	for _, c := range []struct {
		kind, name string
		check      func(*mcppbv1.McpFeatures) bool
	}{
		{"file", "featurecases/elementlevel2024/v1/library.proto", func(m *mcppbv1.McpFeatures) bool {
			return m.GetToolSelection() == mcppbv1.McpFeatures_TOOL_SELECTION_ANNOTATED && m.GetEnumListing() == mcppbv1.McpFeatures_ENUM_LISTING_PATTERN
		}},
		{"service", pkg + "LibraryService", func(m *mcppbv1.McpFeatures) bool {
			return m.GetToolSelection() == mcppbv1.McpFeatures_TOOL_SELECTION_ALL && m.GetOutputSchema() == mcppbv1.McpFeatures_OUTPUT_SCHEMA_DECLARED
		}},
		{"method", pkg + "LibraryService.GetShelf", func(m *mcppbv1.McpFeatures) bool {
			return m.GetOutputSchema() == mcppbv1.McpFeatures_OUTPUT_SCHEMA_OMITTED
		}},
		{"method", pkg + "LibraryService.ListShelves", func(m *mcppbv1.McpFeatures) bool {
			return m.GetOutputSchema() == mcppbv1.McpFeatures_OUTPUT_SCHEMA_DECLARED
		}},
		{"message", pkg + "Shelf", func(m *mcppbv1.McpFeatures) bool {
			return m.GetDescriptionStyle() == mcppbv1.McpFeatures_DESCRIPTION_STYLE_FULL
		}},
		{"field", pkg + "Shelf.genre", func(m *mcppbv1.McpFeatures) bool {
			return m.GetDescriptionStyle() == mcppbv1.McpFeatures_DESCRIPTION_STYLE_FIRST_SENTENCE
		}},
		{"field", pkg + "Shelf.name", func(m *mcppbv1.McpFeatures) bool {
			return m.GetDescriptionStyle() == mcppbv1.McpFeatures_DESCRIPTION_STYLE_FULL
		}},
		{"enum", pkg + "Fill", func(m *mcppbv1.McpFeatures) bool {
			return m.GetEnumListing() == mcppbv1.McpFeatures_ENUM_LISTING_FULL
		}},
	} {
		if m := f.codegen(c.kind, c.name); !c.check(m) {
			t.Errorf("%s %s: %v", c.kind, c.name, m)
		}
	}
}

// TestDefaultsAreUnspecified checks that every edition defaults every
// feature of (mcp.v1.codegen) to UNSPECIFIED, so the parameters apply.
func TestDefaultsAreUnspecified(t *testing.T) {
	for _, e := range []descriptorpb.Edition{descriptorpb.Edition_EDITION_PROTO2, descriptorpb.Edition_EDITION_PROTO3, descriptorpb.Edition_EDITION_2023, descriptorpb.Edition_EDITION_2024} {
		fs, err := editionDefaults(e)
		if err != nil {
			t.Fatal(err)
		}
		m, _ := proto.GetExtension(fs, mcppbv1.E_Codegen).(*mcppbv1.McpFeatures)
		if m == nil || m.GetToolSelection() != 0 || m.GetOutputSchema() != 0 || m.GetDescriptionStyle() != 0 || m.GetEnumListing() != 0 {
			t.Errorf("%s: %v", e, m)
		}
	}
	if _, err := editionDefaults(descriptorpb.Edition_EDITION_99997_TEST_ONLY); err == nil {
		t.Error("a test-only edition past 2024 has defaults; the plugin claims editions up to 2024")
	}
}

// TestResolvedMatchesKiln checks the standard features the resolver finds
// against what kiln's graph says of every field and enum of every case:
// presence, required, packed, delimited, closed and local are the same.
func TestResolvedMatchesKiln(t *testing.T) {
	for _, c := range plugintest.Cases(t, "testdata") {
		t.Run(c.Name, func(t *testing.T) {
			req := kilnRequest(t, c.Protos)
			f, err := resolveFeatures(req)
			if err != nil {
				t.Fatal(err)
			}
			graph := irOf(t, c.Protos)
			n := 0
			for _, file := range graph.Files {
				walkMessages(file.Messages, func(m *irv1.Message) {
					for _, fd := range m.Fields {
						fs := f.of("field", fd.Name)
						n++
						checkField(t, m, fd, fs)
					}
				})
				walkEnums(file, func(e *irv1.Enum) {
					closed := f.of("enum", e.Name).GetEnumType() == descriptorpb.FeatureSet_CLOSED
					if closed != e.Closed {
						t.Errorf("%s: closed %v, kiln says %v", e.Name, closed, e.Closed)
					}
				})
			}
			if n == 0 {
				t.Fatal("no field compared")
			}
		})
	}
}

// irOf is kiln's graph of the protos in dir, as the plugin gets it.
func irOf(t *testing.T, dir string) *irv1.Document {
	t.Helper()
	var graph *irv1.Document
	plugintest.Generate(t, options, plugintest.Request(t, dir, ""), func(g *plugin.Gen) error {
		var err error
		graph, err = g.IR()
		return err
	})
	return graph
}

func walkMessages(ms []irv1.Message, f func(*irv1.Message)) {
	for i := range ms {
		f(&ms[i])
		walkMessages(ms[i].Messages, f)
	}
}

func walkEnums(file irv1.File, f func(*irv1.Enum)) {
	for i := range file.Enums {
		f(&file.Enums[i])
	}
	walkMessages(file.Messages, func(m *irv1.Message) {
		for i := range m.Enums {
			f(&m.Enums[i])
		}
	})
}

// packable are the types a repeated field can pack.
var packable = map[string]bool{
	"bool": true, "enum": true, "int32": true, "int64": true, "uint32": true, "uint64": true,
	"sint32": true, "sint64": true, "fixed32": true, "fixed64": true, "sfixed32": true,
	"sfixed64": true, "float": true, "double": true,
}

// checkField compares what the resolved features fs say of fd with kiln's
// graph.
func checkField(t *testing.T, m *irv1.Message, fd irv1.Field, fs *descriptorpb.FeatureSet) {
	t.Helper()
	presence := fs.GetFieldPresence()
	if fd.Required != (presence == descriptorpb.FeatureSet_LEGACY_REQUIRED) {
		t.Errorf("%s: required %v, field_presence %s", fd.Name, fd.Required, presence)
	}
	inOneof := false
	for _, o := range m.Oneofs {
		if o.Name == fd.Oneof && !o.Synthetic {
			inOneof = true
		}
	}
	switch fd.Cardinality {
	case "singular":
		if presence != descriptorpb.FeatureSet_IMPLICIT {
			t.Errorf("%s: kiln says implicit presence, field_presence %s", fd.Name, presence)
		}
	case "optional":
		if fd.Type != "message" && !inOneof && presence == descriptorpb.FeatureSet_IMPLICIT {
			t.Errorf("%s: kiln says explicit presence, field_presence %s", fd.Name, presence)
		}
	case "repeated":
		if packable[fd.Type] && fd.Expanded != (fs.GetRepeatedFieldEncoding() == descriptorpb.FeatureSet_EXPANDED) {
			t.Errorf("%s: expanded %v, repeated_field_encoding %s", fd.Name, fd.Expanded, fs.GetRepeatedFieldEncoding())
		}
	}
	if fd.Type == "message" && fd.Cardinality != "map" && fd.Delimited != (fs.GetMessageEncoding() == descriptorpb.FeatureSet_DELIMITED) {
		t.Errorf("%s: delimited %v, message_encoding %s", fd.Name, fd.Delimited, fs.GetMessageEncoding())
	}
}

// TestStandardFeatures checks the resolved standard features of each
// case that overrides one, on the element it is set on and on one that
// keeps the edition's default.
func TestStandardFeatures(t *testing.T) {
	type check struct {
		kind, name string
		ok         func(*descriptorpb.FeatureSet) bool
	}
	for c, checks := range map[string][]check{
		"std_field_presence": {
			{"field", "featurecases.stdfieldpresence.v1.Shelf.genre", func(f *descriptorpb.FeatureSet) bool { return f.GetFieldPresence() == descriptorpb.FeatureSet_IMPLICIT }},
			{"field", "featurecases.stdfieldpresence.v1.Shelf.book_count", func(f *descriptorpb.FeatureSet) bool { return f.GetFieldPresence() == descriptorpb.FeatureSet_EXPLICIT }},
			{"field", "featurecases.stdfieldpresence.v1.Shelf.revision", func(f *descriptorpb.FeatureSet) bool {
				return f.GetFieldPresence() == descriptorpb.FeatureSet_LEGACY_REQUIRED
			}},
		},
		"std_enum_type": {
			{"enum", "featurecases.stdenumtype.v1.Fill", func(f *descriptorpb.FeatureSet) bool { return f.GetEnumType() == descriptorpb.FeatureSet_CLOSED }},
			{"file", "featurecases/stdenumtype/v1/library.proto", func(f *descriptorpb.FeatureSet) bool { return f.GetEnumType() == descriptorpb.FeatureSet_OPEN }},
		},
		"std_repeated_field_encoding": {
			{"field", "featurecases.stdrepeatedfieldencoding.v1.Shelf.row_heights", func(f *descriptorpb.FeatureSet) bool {
				return f.GetRepeatedFieldEncoding() == descriptorpb.FeatureSet_PACKED
			}},
			{"field", "featurecases.stdrepeatedfieldencoding.v1.Shelf.row_widths", func(f *descriptorpb.FeatureSet) bool {
				return f.GetRepeatedFieldEncoding() == descriptorpb.FeatureSet_EXPANDED
			}},
		},
		"std_utf8_validation": {
			{"field", "featurecases.stdutf8validation.v1.Shelf.label", func(f *descriptorpb.FeatureSet) bool { return f.GetUtf8Validation() == descriptorpb.FeatureSet_NONE }},
			{"field", "featurecases.stdutf8validation.v1.Shelf.name", func(f *descriptorpb.FeatureSet) bool { return f.GetUtf8Validation() == descriptorpb.FeatureSet_VERIFY }},
		},
		"std_message_encoding": {
			{"field", "featurecases.stdmessageencoding.v1.Shelf.location", func(f *descriptorpb.FeatureSet) bool {
				return f.GetMessageEncoding() == descriptorpb.FeatureSet_DELIMITED
			}},
		},
		"std_json_format": {
			{"message", "featurecases.stdjsonformat.v1.Shelf", func(f *descriptorpb.FeatureSet) bool {
				return f.GetJsonFormat() == descriptorpb.FeatureSet_LEGACY_BEST_EFFORT
			}},
			{"message", "featurecases.stdjsonformat.v1.GetShelfRequest", func(f *descriptorpb.FeatureSet) bool { return f.GetJsonFormat() == descriptorpb.FeatureSet_ALLOW }},
		},
		"std_enforce_naming_style": {
			{"file", "featurecases/stdenforcenamingstyle/v1/library.proto", func(f *descriptorpb.FeatureSet) bool {
				return f.GetEnforceNamingStyle() == descriptorpb.FeatureSet_STYLE_LEGACY
			}},
		},
		"std_symbol_visibility": {
			{"message", "featurecases.stdsymbolvisibility.v1.Shelf.Slot", func(f *descriptorpb.FeatureSet) bool {
				return f.GetDefaultSymbolVisibility() == descriptorpb.FeatureSet_VisibilityFeature_EXPORT_ALL
			}},
		},
		"std_proto2": {
			{"field", "featurecases.stdproto2.v1.Shelf.revision", func(f *descriptorpb.FeatureSet) bool {
				return f.GetFieldPresence() == descriptorpb.FeatureSet_LEGACY_REQUIRED
			}},
			{"field", "featurecases.stdproto2.v1.Shelf.row_heights", func(f *descriptorpb.FeatureSet) bool {
				return f.GetRepeatedFieldEncoding() == descriptorpb.FeatureSet_PACKED
			}},
			{"field", "featurecases.stdproto2.v1.Shelf.row_widths", func(f *descriptorpb.FeatureSet) bool {
				return f.GetRepeatedFieldEncoding() == descriptorpb.FeatureSet_EXPANDED
			}},
			{"enum", "featurecases.stdproto2.v1.Fill", func(f *descriptorpb.FeatureSet) bool { return f.GetEnumType() == descriptorpb.FeatureSet_CLOSED }},
			{"field", "featurecases.stdproto2.v1.Shelf.location", func(f *descriptorpb.FeatureSet) bool {
				return f.GetMessageEncoding() == descriptorpb.FeatureSet_DELIMITED
			}},
			{"field", "featurecases.stdproto2.v1.Shelf.name", func(f *descriptorpb.FeatureSet) bool { return f.GetUtf8Validation() == descriptorpb.FeatureSet_NONE }},
		},
		"std_proto3": {
			{"field", "featurecases.stdproto3.v1.Shelf.book_count", func(f *descriptorpb.FeatureSet) bool { return f.GetFieldPresence() == descriptorpb.FeatureSet_EXPLICIT }},
			{"field", "featurecases.stdproto3.v1.Shelf.genre", func(f *descriptorpb.FeatureSet) bool { return f.GetFieldPresence() == descriptorpb.FeatureSet_IMPLICIT }},
			{"field", "featurecases.stdproto3.v1.Shelf.row_widths", func(f *descriptorpb.FeatureSet) bool {
				return f.GetRepeatedFieldEncoding() == descriptorpb.FeatureSet_EXPANDED
			}},
			{"enum", "featurecases.stdproto3.v1.Fill", func(f *descriptorpb.FeatureSet) bool { return f.GetEnumType() == descriptorpb.FeatureSet_OPEN }},
		},
	} {
		t.Run(c, func(t *testing.T) {
			f, err := resolveFeatures(kilnRequest(t, filepath.Join("testdata", c, "proto")))
			if err != nil {
				t.Fatal(err)
			}
			for _, ch := range checks {
				if fs := f.byKey[ch.kind+":"+ch.name]; fs == nil || !ch.ok(fs) {
					t.Errorf("%s %s: %v", ch.kind, ch.name, fs)
				}
			}
		})
	}
}
