// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"fmt"

	"google.golang.org/protobuf/compiler/protogen"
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
