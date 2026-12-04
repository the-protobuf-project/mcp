// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"errors"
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
	// ToolsAnnotated exposes only the RPCs carrying (mcp.v1.tool), see
	// [hasToolAnnotation]. It is how a service publishes a subset of its RPCs.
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
	return Tools == ToolsAll || hasToolAnnotation(meth)
}

// hasToolAnnotation reports whether the RPC carries (mcp.v1.tool).
//
// Only the tool option opts an RPC in. (mcp.v1.prompt) and (mcp.v1.elicitation)
// describe a tool that is already exposed; letting them opt in too would make
// adding a prompt to an RPC publish it as a side effect.
//
// It tests presence, not content, so an empty `option (mcp.v1.tool) = {};` counts:
// that is the shortest way to opt an RPC in. Reading the extension with
// proto.GetExtension would not do, since it returns an empty message for an unset
// message-typed extension.
func hasToolAnnotation(meth *protogen.Method) bool {
	opts := meth.Desc.Options()
	if opts == nil {
		return false
	}
	return proto.HasExtension(opts, mcppb.E_Tool)
}

// checkToolSelection fails the run when, under ToolsAnnotated, an RPC carries
// (mcp.v1.tool) but cannot become a tool in one of langs. The author asked for
// that RPC by name, so dropping it would hand them a server missing a tool
// they believe they published.
//
// Under ToolsAll the same RPCs are skipped silently, as they always were.
func checkToolSelection(files []*protogen.File, langs []string) error {
	if Tools == ToolsAll {
		return nil
	}
	var errs []error
	for _, f := range files {
		if !f.Generate {
			continue
		}
		for _, svc := range f.Services {
			for _, meth := range svc.Methods {
				if !hasToolAnnotation(meth) {
					continue
				}
				for _, lang := range langs {
					if why := unsupportedAsTool(meth, lang); why != "" {
						errs = append(errs, fmt.Errorf(
							"%s: %s carries (mcp.v1.tool) but cannot be a %s tool: %s",
							f.Desc.Path(), meth.Desc.FullName(), lang, why))
					}
				}
			}
		}
	}
	return errors.Join(errs...)
}

// unsupportedAsTool says why meth cannot be a tool in lang, or "" when it can.
// It mirrors the streaming checks in each language's generator.
func unsupportedAsTool(meth *protogen.Method, lang string) string {
	switch {
	case meth.Desc.IsStreamingClient():
		return "client-streaming RPCs are not supported"
	case !meth.Desc.IsStreamingServer():
		return ""
	case lang == LangCpp:
		return "server-streaming RPCs are not supported in C++"
	case DetectProgressStream(meth, func(id protogen.GoIdent) string { return id.GoName }) == nil:
		return "a server-streaming RPC needs a response oneof holding mcp.v1.McpProgress and a result"
	}
	return ""
}
