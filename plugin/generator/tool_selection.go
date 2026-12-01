// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"fmt"

	mcppb "github.com/the-protobuf-project/mcp/protobuf/mcppb"
	"google.golang.org/protobuf/compiler/protogen"
	"google.golang.org/protobuf/proto"
)

// ToolSelection says which RPCs of a service become MCP tools.
type ToolSelection string

const (
	// ToolsAll exposes every eligible RPC. It is the default, and what the
	// plugin did before tool selection existed.
	ToolsAll ToolSelection = "all"
	// ToolsAnnotated exposes only the RPCs carrying an MCP option, see
	// [hasMCPAnnotation]. It is how a service publishes a subset of its RPCs.
	ToolsAnnotated ToolSelection = "annotated"
)

// Tools is the selection of this run, set from the plugin's parameters.
var Tools = ToolsAll

// ParseToolSelection reads the value of the tools plugin parameter. An empty
// value selects the default.
func ParseToolSelection(s string) (ToolSelection, error) {
	switch sel := ToolSelection(s); sel {
	case "":
		return ToolsAll, nil
	case ToolsAll, ToolsAnnotated:
		return sel, nil
	}
	return "", fmt.Errorf("unsupported tools=%q (supported: %s, %s)", s, ToolsAll, ToolsAnnotated)
}

// includeMethod reports whether the run selects meth. Every generator asks it
// before anything else about an RPC, so the languages cannot disagree on which
// RPCs a service exposes.
//
// Only ToolsAll lifts the annotation requirement, so a value this function does
// not know exposes less, not more.
func includeMethod(meth *protogen.Method) bool {
	return Tools == ToolsAll || hasMCPAnnotation(meth)
}

// hasMCPAnnotation reports whether the RPC carries at least one method-level MCP
// option: (mcp.v1.tool), (mcp.v1.prompt) or (mcp.v1.elicitation).
//
// It tests presence, not content, so an empty `option (mcp.v1.tool) = {};` counts:
// that is the shortest way to opt an RPC in. Reading the extension with
// proto.GetExtension would not do, since it returns an empty message for an unset
// message-typed extension.
func hasMCPAnnotation(meth *protogen.Method) bool {
	opts := meth.Desc.Options()
	if opts == nil {
		return false
	}
	return proto.HasExtension(opts, mcppb.E_Tool) ||
		proto.HasExtension(opts, mcppb.E_Prompt) ||
		proto.HasExtension(opts, mcppb.E_Elicitation)
}
