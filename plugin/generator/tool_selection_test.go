// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"strings"
	"testing"

	mcppb "github.com/the-protobuf-project/mcp/protobuf/mcppb"
	"github.com/the-protobuf-project/protokit/factory"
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
func selectionPlugin(t *testing.T) *protogen.Plugin {
	t.Helper()
	prompt := &descriptorpb.MethodOptions{}
	proto.SetExtension(prompt, mcppb.E_Prompt, &mcppb.McpPrompt{})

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
				for _, name := range []string{"Exposed", "Prompted"} {
					if !strings.Contains(out, strings.ToLower(name)) {
						t.Errorf("%s missing from output", name)
					}
				}
				if strings.Contains(out, "unlisted") {
					t.Error("unannotated RPC Unlisted was generated")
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
	if !got["Exposed"] || !got["Prompted"] || got["Unlisted"] {
		t.Errorf("got %v, want Exposed and Prompted selected, Unlisted not", got)
	}
}
