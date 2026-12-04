// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"strings"
	"testing"

	mcppb "github.com/the-protobuf-project/mcp/protobuf/mcppb"
	"github.com/the-protobuf-project/protokit/factory"
	"google.golang.org/genproto/googleapis/api/annotations"
	"google.golang.org/protobuf/compiler/protogen"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/pluginpb"
)

func useTools(t *testing.T, sel ToolSelection) {
	t.Helper()
	prev := Tools
	Tools = sel
	t.Cleanup(func() { Tools = prev })
}

func TestParseToolSelection(t *testing.T) {
	for _, tt := range []struct {
		in      string
		want    ToolSelection
		wantErr bool
	}{
		{"", ToolsAll, false},
		{"all", ToolsAll, false},
		{"annotated", ToolsAnnotated, false},
		{"ANNOTATED", "", true},
		{"none", "", true},
	} {
		t.Run(tt.in, func(t *testing.T) {
			got, err := ParseToolSelection(tt.in)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if err != nil && !strings.Contains(err.Error(), tt.in) {
				t.Errorf("error %q does not name the bad value", err)
			}
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestDefaultSelectionIsAll(t *testing.T) {
	if Tools != ToolsAll {
		t.Fatalf("default selection = %q, want %q: existing users must see no change", Tools, ToolsAll)
	}
}

// selectionPlugin compiles one service with three unary RPCs: Exposed carries
// (mcp.v1.tool), Prompted only (mcp.v1.prompt), and Unlisted nothing.
// Prompted's name is in its prompt id too, so its absence from the output means
// neither the tool nor the prompt was generated.
func selectionPlugin(t *testing.T) *protogen.Plugin {
	t.Helper()
	prompt := &descriptorpb.MethodOptions{}
	proto.SetExtension(prompt, mcppb.E_Prompt, &mcppb.McpPrompt{Id: proto.String("prompted_prompt")})

	m := func(name string, opts *descriptorpb.MethodOptions) *descriptorpb.MethodDescriptorProto {
		return &descriptorpb.MethodDescriptorProto{
			Name: proto.String(name), InputType: proto.String(".sel.v1.Req"),
			OutputType: proto.String(".sel.v1.Resp"), Options: opts,
		}
	}
	req := &pluginpb.CodeGeneratorRequest{
		FileToGenerate: []string{"sel/v1/sel.proto"},
		ProtoFile: []*descriptorpb.FileDescriptorProto{{
			Name: proto.String("sel/v1/sel.proto"), Package: proto.String("sel.v1"), Syntax: proto.String("proto3"),
			Options:     &descriptorpb.FileOptions{GoPackage: proto.String("example.com/sel/v1;selv1")},
			MessageType: []*descriptorpb.DescriptorProto{{Name: proto.String("Req")}, {Name: proto.String("Resp")}},
			Service: []*descriptorpb.ServiceDescriptorProto{{
				Name: proto.String("SelService"),
				Method: []*descriptorpb.MethodDescriptorProto{
					m("Exposed", withTool(&mcppb.McpToolOptions{})),
					m("Prompted", prompt),
					m("Unlisted", nil),
				},
			}},
		}},
	}
	plugin, err := (protogen.Options{}).New(req)
	if err != nil {
		t.Fatalf("build plugin: %v", err)
	}
	return plugin
}

func generateLang(t *testing.T, lang string) string {
	t.Helper()
	plugin := selectionPlugin(t)
	model := &Model{Files: plugin.Files}
	if err := (Target{}).Generate(factory.Ctx{Plugin: plugin}, model, lang); err != nil {
		t.Fatalf("generate %s: %v", lang, err)
	}
	resp := plugin.Response()
	if resp.Error != nil {
		t.Fatalf("generate %s: %s", lang, resp.GetError())
	}
	var all strings.Builder
	for _, f := range resp.File {
		all.WriteString(f.GetContent())
	}
	// Rust spells RPC names in snake_case and its constants in upper case, so
	// the search is case-insensitive.
	return strings.ToLower(all.String())
}

// The same selection must hold in every language: a service must not expose one
// set of tools in Go and another in Rust.
func TestToolSelectionPerLanguage(t *testing.T) {
	for _, lang := range []string{LangGo, LangRust, LangCpp} {
		t.Run(lang, func(t *testing.T) {
			t.Run("all exposes every RPC", func(t *testing.T) {
				useTools(t, ToolsAll)
				out := generateLang(t, lang)
				for _, name := range []string{"Exposed", "Prompted", "Unlisted"} {
					if !strings.Contains(out, strings.ToLower(name)) {
						t.Errorf("%s missing from output", name)
					}
				}
			})
			t.Run("annotated exposes only annotated RPCs", func(t *testing.T) {
				useTools(t, ToolsAnnotated)
				out := generateLang(t, lang)
				if !strings.Contains(out, "exposed") {
					t.Error("Exposed missing from output")
				}
				for _, name := range []string{"Prompted", "Unlisted"} {
					if strings.Contains(out, strings.ToLower(name)) {
						t.Errorf("RPC %s without (mcp.v1.tool) was generated", name)
					}
				}
			})
		})
	}
}

func TestToolSelectionAnnotatedWithNothingAnnotated(t *testing.T) {
	useTools(t, ToolsAnnotated)
	req := &pluginpb.CodeGeneratorRequest{
		FileToGenerate: []string{"a.proto"},
		ProtoFile: []*descriptorpb.FileDescriptorProto{{
			Name: proto.String("a.proto"), Package: proto.String("a.v1"), Syntax: proto.String("proto3"),
			Options:     &descriptorpb.FileOptions{GoPackage: proto.String("example.com/a;a")},
			MessageType: []*descriptorpb.DescriptorProto{{Name: proto.String("Req")}, {Name: proto.String("Resp")}},
			Service: []*descriptorpb.ServiceDescriptorProto{{
				Name: proto.String("S"),
				Method: []*descriptorpb.MethodDescriptorProto{{
					Name: proto.String("Do"), InputType: proto.String(".a.v1.Req"), OutputType: proto.String(".a.v1.Resp"),
				}},
			}},
		}},
	}
	for _, lang := range []string{LangGo, LangRust, LangCpp} {
		t.Run(lang, func(t *testing.T) {
			plugin, err := (protogen.Options{}).New(req)
			if err != nil {
				t.Fatal(err)
			}
			if err := (Target{}).Generate(factory.Ctx{Plugin: plugin}, &Model{Files: plugin.Files}, lang); err != nil {
				t.Fatalf("generate: %v", err)
			}
			if resp := plugin.Response(); resp.Error != nil {
				t.Fatalf("generation failed on a service with no selected RPC: %s", resp.GetError())
			}
		})
	}
}

// A selection the generator does not recognise must not publish RPCs the author
// never annotated.
func TestUnknownSelectionFailsClosed(t *testing.T) {
	useTools(t, ToolSelection("something-new"))
	plugin := selectionPlugin(t)
	got := map[string]bool{}
	for _, m := range plugin.FilesByPath["sel/v1/sel.proto"].Services[0].Methods {
		got[m.GoName] = includeMethod(m)
	}
	if !got["Exposed"] || got["Prompted"] || got["Unlisted"] {
		t.Errorf("got %v, want only Exposed selected", got)
	}
}

// methodWithOptions builds a one-RPC service through protogen, the way protoc
// would hand it to the plugin, and returns that RPC. A nil opts leaves the
// method without any options message at all.
func methodWithOptions(t *testing.T, opts *descriptorpb.MethodOptions) *protogen.Method {
	t.Helper()
	req := &pluginpb.CodeGeneratorRequest{
		FileToGenerate: []string{"svc.proto"},
		ProtoFile: []*descriptorpb.FileDescriptorProto{{
			Name:    proto.String("svc.proto"),
			Package: proto.String("svc.v1"),
			Syntax:  proto.String("proto3"),
			Options: &descriptorpb.FileOptions{GoPackage: proto.String("example.com/svc;svcpb")},
			MessageType: []*descriptorpb.DescriptorProto{
				{Name: proto.String("Request")},
				{Name: proto.String("Response")},
			},
			Service: []*descriptorpb.ServiceDescriptorProto{{
				Name: proto.String("Service"),
				Method: []*descriptorpb.MethodDescriptorProto{{
					Name:       proto.String("Do"),
					InputType:  proto.String(".svc.v1.Request"),
					OutputType: proto.String(".svc.v1.Response"),
					Options:    opts,
				}},
			}},
		}},
	}
	plugin, err := (protogen.Options{}).New(req)
	if err != nil {
		t.Fatalf("build plugin: %v", err)
	}
	return plugin.FilesByPath["svc.proto"].Services[0].Methods[0]
}

func withTool(tool *mcppb.McpToolOptions) *descriptorpb.MethodOptions {
	opts := &descriptorpb.MethodOptions{}
	proto.SetExtension(opts, mcppb.E_Tool, tool)
	return opts
}

func TestHasToolAnnotation(t *testing.T) {
	prompt := &descriptorpb.MethodOptions{}
	proto.SetExtension(prompt, mcppb.E_Prompt, &mcppb.McpPrompt{})

	elicit := &descriptorpb.MethodOptions{}
	proto.SetExtension(elicit, mcppb.E_Elicitation, &mcppb.McpElicitation{})

	mixed := &descriptorpb.MethodOptions{Deprecated: proto.Bool(true)}
	proto.SetExtension(mixed, mcppb.E_Tool, &mcppb.McpToolOptions{})

	// A service-level MCP option says nothing about any one RPC.
	svcOnly := &descriptorpb.MethodOptions{}

	tests := []struct {
		name string
		opts *descriptorpb.MethodOptions
		want bool
	}{
		{"no options at all", nil, false},
		{"empty options message", &descriptorpb.MethodOptions{}, false},
		{"only an unrelated option", &descriptorpb.MethodOptions{Deprecated: proto.Bool(true)}, false},
		{"service-level annotations do not leak to the method", svcOnly, false},
		{"empty (mcp.v1.tool) = {} counts: presence, not content", withTool(&mcppb.McpToolOptions{}), true},
		{"(mcp.v1.tool) with a description", withTool(&mcppb.McpToolOptions{Description: proto.String("Does a thing.")}), true},
		{"(mcp.v1.tool) with only a zero-valued bool", withTool(&mcppb.McpToolOptions{ReadOnly: proto.Bool(false)}), true},
		{"(mcp.v1.prompt) alone does not opt in", prompt, false},
		{"(mcp.v1.elicitation) alone does not opt in", elicit, false},
		{"tool option next to an unrelated one", mixed, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			meth := methodWithOptions(t, tt.opts)
			if got := hasToolAnnotation(meth); got != tt.want {
				t.Errorf("hasToolAnnotation = %v, want %v", got, tt.want)
			}
		})
	}
}

// Presence must survive protoc's wire round trip, since that is how the plugin
// receives options: an empty message extension is a zero-length field.
func TestHasToolAnnotationSurvivesWireRoundTrip(t *testing.T) {
	b, err := proto.Marshal(withTool(&mcppb.McpToolOptions{}))
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	opts := &descriptorpb.MethodOptions{}
	if err := proto.Unmarshal(b, opts); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if !hasToolAnnotation(methodWithOptions(t, opts)) {
		t.Error("empty (mcp.v1.tool) lost its presence after a wire round trip")
	}
}

func TestHasToolAnnotationOnlyLooksAtTheGivenMethod(t *testing.T) {
	req := &pluginpb.CodeGeneratorRequest{
		FileToGenerate: []string{"svc.proto"},
		ProtoFile: []*descriptorpb.FileDescriptorProto{{
			Name:    proto.String("svc.proto"),
			Package: proto.String("svc.v1"),
			Syntax:  proto.String("proto3"),
			Options: &descriptorpb.FileOptions{GoPackage: proto.String("example.com/svc;svcpb")},
			MessageType: []*descriptorpb.DescriptorProto{
				{Name: proto.String("Request")},
				{Name: proto.String("Response")},
			},
			Service: []*descriptorpb.ServiceDescriptorProto{{
				Name: proto.String("Service"),
				Method: []*descriptorpb.MethodDescriptorProto{
					{Name: proto.String("Exposed"), InputType: proto.String(".svc.v1.Request"), OutputType: proto.String(".svc.v1.Response"), Options: withTool(&mcppb.McpToolOptions{})},
					{Name: proto.String("Internal"), InputType: proto.String(".svc.v1.Request"), OutputType: proto.String(".svc.v1.Response")},
				},
			}},
		}},
	}
	plugin, err := (protogen.Options{}).New(req)
	if err != nil {
		t.Fatalf("build plugin: %v", err)
	}
	got := map[string]bool{}
	for _, m := range plugin.FilesByPath["svc.proto"].Services[0].Methods {
		got[m.GoName] = hasToolAnnotation(m)
	}
	if !got["Exposed"] || got["Internal"] {
		t.Errorf("got %v, want Exposed=true Internal=false", got)
	}
}

// streamingPlugin compiles a service whose RPCs are all annotated with
// (mcp.v1.tool): a client stream, a server stream with the McpProgress
// convention, and a plain server stream.
func streamingPlugin(t *testing.T, methods ...string) *protogen.Plugin {
	t.Helper()
	all := map[string]*descriptorpb.MethodDescriptorProto{
		"Upload": {Name: proto.String("Upload"), InputType: proto.String(".st.v1.Req"), OutputType: proto.String(".st.v1.Resp"),
			ClientStreaming: proto.Bool(true), Options: withTool(&mcppb.McpToolOptions{})},
		"Plain": {Name: proto.String("Plain"), InputType: proto.String(".st.v1.Req"), OutputType: proto.String(".st.v1.Resp"),
			ServerStreaming: proto.Bool(true), Options: withTool(&mcppb.McpToolOptions{})},
		"Unary": {Name: proto.String("Unary"), InputType: proto.String(".st.v1.Req"), OutputType: proto.String(".st.v1.Resp"),
			Options: withTool(&mcppb.McpToolOptions{})},
		"Hidden": {Name: proto.String("Hidden"), InputType: proto.String(".st.v1.Req"), OutputType: proto.String(".st.v1.Resp"),
			ClientStreaming: proto.Bool(true)},
	}
	var ms []*descriptorpb.MethodDescriptorProto
	for _, n := range methods {
		ms = append(ms, all[n])
	}
	req := &pluginpb.CodeGeneratorRequest{
		FileToGenerate: []string{"st/v1/st.proto"},
		ProtoFile: []*descriptorpb.FileDescriptorProto{{
			Name: proto.String("st/v1/st.proto"), Package: proto.String("st.v1"), Syntax: proto.String("proto3"),
			Options:     &descriptorpb.FileOptions{GoPackage: proto.String("example.com/st/v1;stv1")},
			MessageType: []*descriptorpb.DescriptorProto{{Name: proto.String("Req")}, {Name: proto.String("Resp")}},
			Service:     []*descriptorpb.ServiceDescriptorProto{{Name: proto.String("StService"), Method: ms}},
		}},
	}
	plugin, err := (protogen.Options{}).New(req)
	if err != nil {
		t.Fatalf("build plugin: %v", err)
	}
	return plugin
}

// An RPC the author marked but that cannot be a tool must fail the run under
// tools=annotated instead of vanishing from the server.
func TestAnnotatedUnsupportedRPCFails(t *testing.T) {
	for _, tt := range []struct {
		method, lang, want string
	}{
		{"Upload", LangGo, "client-streaming"},
		{"Upload", LangRust, "client-streaming"},
		{"Upload", LangCpp, "client-streaming"},
		{"Plain", LangGo, "McpProgress"},
		{"Plain", LangRust, "McpProgress"},
		{"Plain", LangCpp, "not supported in C++"},
	} {
		t.Run(tt.method+"/"+tt.lang, func(t *testing.T) {
			useTools(t, ToolsAnnotated)
			err := Generate(streamingPlugin(t, tt.method, "Unary"), tt.lang, "")
			if err == nil {
				t.Fatal("generation succeeded, want an error naming the RPC")
			}
			for _, s := range []string{"st.v1.StService." + tt.method, tt.want} {
				if !strings.Contains(err.Error(), s) {
					t.Errorf("error %q does not mention %q", err, s)
				}
			}
		})
	}
}

// The check only concerns RPCs the author marked, and only under
// tools=annotated: tools=all keeps skipping unsupported RPCs silently.
func TestUnsupportedRPCSkippedWhenNotAsked(t *testing.T) {
	for _, tt := range []struct {
		name    string
		sel     ToolSelection
		methods []string
	}{
		{"annotated, unsupported RPC unmarked", ToolsAnnotated, []string{"Hidden", "Unary"}},
		{"all, unsupported RPC marked", ToolsAll, []string{"Upload", "Plain", "Unary"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			useTools(t, tt.sel)
			for _, lang := range []string{LangGo, LangRust, LangCpp} {
				plugin := streamingPlugin(t, tt.methods...)
				if err := Generate(plugin, lang, ""); err != nil {
					t.Errorf("%s: %v", lang, err)
				}
				if resp := plugin.Response(); resp.Error != nil {
					t.Errorf("%s: %s", lang, resp.GetError())
				}
			}
		})
	}
}

// A hidden RPC must not advertise its response as a resource template.
func TestAnnotatedSkipsResourcesOfHiddenRPCs(t *testing.T) {
	plugin := resourcePlugin(t)
	svc := plugin.FilesByPath["res/v1/res.proto"].Services[0]

	useTools(t, ToolsAll)
	if got := ExtractGoogleAPIResources(svc); len(got) != 2 {
		t.Fatalf("tools=all: got %d resources, want 2: %+v", len(got), got)
	}
	useTools(t, ToolsAnnotated)
	got := ExtractGoogleAPIResources(svc)
	if len(got) != 1 || got[0].URITemplate != "book://shelves/{shelf}/books/{book}" {
		t.Fatalf("tools=annotated: got %+v, want only the Book resource of the annotated GetBook", got)
	}
}

// resourcePlugin compiles a service with two Get RPCs whose responses carry
// google.api.resource: GetBook is annotated with (mcp.v1.tool), GetShelf is not.
func resourcePlugin(t *testing.T) *protogen.Plugin {
	t.Helper()
	res := func(typ, singular, pattern string) *descriptorpb.MessageOptions {
		o := &descriptorpb.MessageOptions{}
		proto.SetExtension(o, annotations.E_Resource, &annotations.ResourceDescriptor{
			Type: typ, Singular: singular, Pattern: []string{pattern},
		})
		return o
	}
	req := &pluginpb.CodeGeneratorRequest{
		FileToGenerate: []string{"res/v1/res.proto"},
		ProtoFile: []*descriptorpb.FileDescriptorProto{{
			Name: proto.String("res/v1/res.proto"), Package: proto.String("res.v1"), Syntax: proto.String("proto3"),
			Options: &descriptorpb.FileOptions{GoPackage: proto.String("example.com/res/v1;resv1")},
			MessageType: []*descriptorpb.DescriptorProto{
				{Name: proto.String("Req")},
				{Name: proto.String("Book"), Options: res("library.example.com/Book", "book", "shelves/{shelf}/books/{book}")},
				{Name: proto.String("Shelf"), Options: res("library.example.com/Shelf", "shelf", "shelves/{shelf}")},
			},
			Service: []*descriptorpb.ServiceDescriptorProto{{
				Name: proto.String("Library"),
				Method: []*descriptorpb.MethodDescriptorProto{
					{Name: proto.String("GetBook"), InputType: proto.String(".res.v1.Req"), OutputType: proto.String(".res.v1.Book"),
						Options: withTool(&mcppb.McpToolOptions{})},
					{Name: proto.String("GetShelf"), InputType: proto.String(".res.v1.Req"), OutputType: proto.String(".res.v1.Shelf")},
				},
			}},
		}},
	}
	plugin, err := (protogen.Options{}).New(req)
	if err != nil {
		t.Fatalf("build plugin: %v", err)
	}
	return plugin
}
