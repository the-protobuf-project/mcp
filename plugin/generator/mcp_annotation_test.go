// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"testing"

	mcppb "github.com/the-protobuf-project/mcp/protobuf/mcppb"
	"google.golang.org/protobuf/compiler/protogen"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/pluginpb"
)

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

func TestHasMCPAnnotation(t *testing.T) {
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
		{"(mcp.v1.prompt) alone", prompt, true},
		{"(mcp.v1.elicitation) alone", elicit, true},
		{"MCP option next to an unrelated one", mixed, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			meth := methodWithOptions(t, tt.opts)
			if got := hasMCPAnnotation(meth); got != tt.want {
				t.Errorf("hasMCPAnnotation = %v, want %v", got, tt.want)
			}
		})
	}
}

// Presence must survive protoc's wire round trip, since that is how the plugin
// receives options: an empty message extension is a zero-length field.
func TestHasMCPAnnotationSurvivesWireRoundTrip(t *testing.T) {
	b, err := proto.Marshal(withTool(&mcppb.McpToolOptions{}))
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	opts := &descriptorpb.MethodOptions{}
	if err := proto.Unmarshal(b, opts); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if !hasMCPAnnotation(methodWithOptions(t, opts)) {
		t.Error("empty (mcp.v1.tool) lost its presence after a wire round trip")
	}
}

func TestHasMCPAnnotationOnlyLooksAtTheGivenMethod(t *testing.T) {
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
		got[m.GoName] = hasMCPAnnotation(m)
	}
	if !got["Exposed"] || got["Internal"] {
		t.Errorf("got %v, want Exposed=true Internal=false", got)
	}
}
