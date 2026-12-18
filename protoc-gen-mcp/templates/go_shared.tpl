{{- /* Copyright 2026 The Protobuf Project authors.
       SPDX-License-Identifier: Apache-2.0 */ -}}
{{ .Header }}

// This file holds the helpers every *.pb.mcp.go in this package calls. They are
// emitted once per Go package rather than once per proto file: a package whose
// services are split across two protos gets two generated files, and a helper
// declared in each of them is a redeclaration the package cannot compile.

package {{ .GoPackage }}

import (
	"encoding/json"

	"github.com/the-protobuf-project/runtime-go/agents/mcp"
)

// newTool builds a tool descriptor carrying both schemas and the behavioural
// hints a client uses to decide whether the call needs confirmation. An empty
// outputSchemaJSON declares none (protoc-gen-mcp's output_schema=false).
// mcp.MustCreateTool covers the input side; the rest is set here so the runtime
// keeps a stable signature.
func newTool(name, description, inputSchemaJSON, outputSchemaJSON string, annotations *mcp.ToolAnnotations, title string, icons []mcp.Icon) *mcp.Tool {
	tool := mcp.MustCreateTool(name, description, inputSchemaJSON)
	if outputSchemaJSON != "" {
		tool.OutputSchema = mcp.MustParseSchema(outputSchemaJSON)
	}
	tool.Annotations = annotations
	tool.Title = title
	tool.Icons = icons
	return tool
}

// boolPtr addresses a literal for the ToolAnnotations fields the SDK models as
// *bool, where nil means the hint was not stated at all.
func boolPtr(b bool) *bool { return &b }

// structuredResult returns a tool result carrying the response both as text and
// as the structured value the tool's outputSchema describes. A declared
// outputSchema without structuredContent advertises a contract the result does
// not meet, so the two are always produced together.
//
// The payload is already JSON, and the SDK marshals structuredContent without
// inspecting it, so it is handed through as json.RawMessage. Decoding it into a
// map first would re-parse and re-serialise every response for identical bytes.
func structuredResult(payload []byte) (*mcp.CallToolResult, error) {
	result := mcp.TextResult(string(payload))
	result.StructuredContent = json.RawMessage(payload)
	return result, nil
}
