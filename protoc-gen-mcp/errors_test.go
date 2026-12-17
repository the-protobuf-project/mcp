package main

import (
	"bytes"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/pluginpb"

	"github.com/the-protobuf-project/kiln/abi/go/plugin"
	"github.com/the-protobuf-project/kiln/abi/go/plugintest"
	"github.com/the-protobuf-project/mcp/v2/protoc-gen-mcp/internal/mcpv1"
)

// runError runs the generator on the protos in dir with param and returns
// the error of the response.
func runError(t *testing.T, dir, param string) string {
	t.Helper()
	req := plugintest.Request(t, dir, param)
	var out bytes.Buffer
	if err := options.Serve(bytes.NewReader(req), &out, generate); err != nil {
		t.Fatal(err)
	}
	resp := &pluginpb.CodeGeneratorResponse{}
	if err := proto.Unmarshal(out.Bytes(), resp); err != nil {
		t.Fatal(err)
	}
	return resp.GetError()
}

// TestErrors covers the runs that must fail: the old generator's failures,
// each with what it says.
func TestErrors(t *testing.T) {
	streaming := filepath.Join("testdata", "_errors", "streaming")
	collision := filepath.Join("testdata", "_errors", "shared_collision")
	for _, c := range []struct{ name, dir, param, want string }{
		{"annotated streaming RPC in C++", streaming, "lang=cpp,tools=annotated",
			"counter/v1/counter_service.proto: counter.v1.CounterService.StreamCount carries (mcp.v1.tool) but cannot be a cpp tool: server-streaming RPCs are not supported in C++"},
		{"annotated streaming RPC in every language", streaming, "lang=all,tools=annotated,Mcounter/v1/counter.proto=example.com/c;c,Mcounter/v1/counter_service.proto=example.com/c;c",
			"cannot be a cpp tool"},
		{"unknown language", streaming, "lang=java", `unsupported language "java" (supported: go, rust, cpp, all)`},
		{"unknown tool selection", streaming, "lang=rust,tools=some", `unsupported tools="some" (supported: all, annotated)`},
		{"unknown parameter", streaming, "lang=rust,colour=red", `unknown parameter "colour"`},
		{"bad max_enum_values", streaming, "lang=rust,max_enum_values=many", "max_enum_values"},
		{"bad rust_license", streaming, `lang=cpp,rust_license=MIT"`, "must not contain quotes"},
		{"blank rust_license", streaming, "lang=cpp,rust_license= ", "want an SPDX license expression"},
		{"bad package_suffix", streaming, "lang=go,package_suffix=1x", `package_suffix "1x" is not a valid Go identifier`},
		{"proto named mcp_shared", collision, "lang=go,paths=source_relative",
			`collides with the shared file protoc-gen-mcp emits for package "example.com/errorcases/collide/v1"; rename the proto`},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := runError(t, c.dir, c.param); !strings.Contains(got, c.want) {
				t.Errorf("error %q, want it to contain %q", got, c.want)
			}
		})
	}
}

// TestFeatureTargetChecked shows that a feature on an element its
// feature_support does not allow is refused before the plugin runs, by
// kiln and by protoc alike.
func TestFeatureTargetChecked(t *testing.T) {
	kiln, err := plugin.FindKiln()
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join("testdata", "_errors", "invalid_target")
	out, err := exec.Command(kiln, "--emit=descriptors=/dev/null", dir).CombinedOutput()
	if err == nil || !strings.Contains(string(out), `field "mcp.v1.McpFeatures.tool_selection" is allowed on [file,service], not on method`) {
		t.Errorf("kiln: %v\n%s", err, out)
	}
	protoc, err := protocPath()
	if err != nil {
		t.Skip("protoc is not installed")
	}
	deps := filepath.Join(t.TempDir(), "deps.binpb")
	googleAPI(t, kiln, filepath.Join("testdata", "feat_element_level_2023", "proto"), deps)
	cmd := exec.Command(protoc, "--descriptor_set_in="+deps, "-I", dir, "-o", "/dev/null", "featurecases/invalid/v1/library.proto")
	out, err = cmd.CombinedOutput()
	if err == nil || !strings.Contains(string(out), "Option mcp.v1.McpFeatures.tool_selection cannot be set on an entity of type `method`.") {
		t.Errorf("protoc: %v\n%s", err, out)
	}
}

// TestLegacyFieldFormat reads a format written as a string, before
// McpFieldOptions.format became an enum.
func TestLegacyFieldFormat(t *testing.T) {
	opts := &mcpv1.McpFieldOptions{}
	// Field 4, wire type 2 (bytes): "uri".
	if err := proto.Unmarshal([]byte{0x22, 3, 'u', 'r', 'i'}, opts); err != nil {
		t.Fatal(err)
	}
	if got := legacyFieldFormat(opts); got != "uri" {
		t.Errorf("legacyFieldFormat = %q, want uri", got)
	}
	if got := legacyFieldFormat(&mcpv1.McpFieldOptions{}); got != "" {
		t.Errorf("no legacy value: %q", got)
	}
	if got := legacyFieldFormat(nil); got != "" {
		t.Errorf("nil: %q", got)
	}
}
