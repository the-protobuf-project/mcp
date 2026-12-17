package main

import (
	"crypto/sha1"
	"errors"
	"fmt"
	"math/big"
	"regexp"
	"strings"

	"github.com/the-protobuf-project/kiln/abi/go/irv1"
	"github.com/the-protobuf-project/kiln/abi/go/naming"
)

// serviceNode is a service of a file to generate.
type serviceNode struct {
	*irv1.Service
	file    string
	methods []*methodNode
}

// methodNode is a method of a service.
type methodNode struct {
	*irv1.Method
	// goName is the method's name as protoc-gen-go spells it, which the Go
	// stubs, and the keys of the generated code, use.
	goName string
}

// services are the services of a file, in declaration order.
func services(f *irv1.File) []*serviceNode {
	var out []*serviceNode
	for i := range f.Services {
		s := &serviceNode{Service: &f.Services[i], file: f.Name}
		for j := range s.Methods {
			m := &s.Methods[j]
			s.methods = append(s.methods, &methodNode{Method: m, goName: goCamelCase(shortName(m.Name))})
		}
		out = append(out, s)
	}
	return out
}

// includeMethod reports whether m of s is selected: every RPC, or with
// tool_selection ANNOTATED (feature, else tools=annotated) only those with
// (mcp.v1.tool). Every generator asks it first, so the languages agree.
func (a *api) includeMethod(s *serviceNode, m *methodNode) bool {
	return !a.annotatedOnly(s.Name) || hasToolAnnotation(m)
}

// checkToolSelection fails the run when, under ANNOTATED, an RPC carries
// (mcp.v1.tool) but cannot become a tool in one of langs: the author asked
// for it by name. Under ALL the same RPCs are skipped silently.
func (a *api) checkToolSelection(langs []string) error {
	var errs []error
	for _, path := range a.order {
		f := a.file(path)
		for _, s := range services(f) {
			if !a.annotatedOnly(s.Name) {
				continue
			}
			for _, m := range s.methods {
				if !hasToolAnnotation(m) {
					continue
				}
				for _, lang := range langs {
					if why := a.unsupportedAsTool(m, lang); why != "" {
						errs = append(errs, fmt.Errorf("%s: %s carries (mcp.v1.tool) but cannot be a %s tool: %s",
							f.Name, m.Name, lang, why))
					}
				}
			}
		}
	}
	return errors.Join(errs...)
}

// unsupportedAsTool says why m cannot be a tool in lang, or "" when it can.
func (a *api) unsupportedAsTool(m *methodNode, lang string) string {
	switch {
	case m.ClientStreaming:
		return "client-streaming RPCs are not supported"
	case !m.ServerStreaming:
		return ""
	case lang == langCpp:
		return "server-streaming RPCs are not supported in C++"
	case a.progressStream(m) == nil:
		return "a server-streaming RPC needs a response oneof holding mcp.v1.McpProgress and a result"
	}
	return ""
}

// mcpProgressNames are McpProgress and its earlier names, so protos made
// against published versions of mcp.v1 keep working.
var mcpProgressNames = map[string]bool{
	"mcp.v1.McpProgress":       true,
	"mcp.v1.MCPProgress":       true,
	"mcp.MCPProgress":          true,
	"mcp.protobuf.MCPProgress": true,
}

// progress is a server-streaming RPC whose streamed message has a oneof of
// McpProgress and the result.
type progress struct {
	chunk    *message
	result   *message
	progress *field
	resultF  *field
}

// progressStream returns the progress convention of m, or nil.
func (a *api) progressStream(m *methodNode) *progress {
	if !m.ServerStreaming || m.ClientStreaming {
		return nil
	}
	msg := a.message(m.Output)
	if msg == nil {
		return nil
	}
	for _, oo := range msg.Oneofs {
		if oo.Synthetic {
			continue
		}
		var prog, res *field
		for _, f := range msg.fields {
			if f.Oneof != oo.Name || f.Type != "message" {
				continue
			}
			if mcpProgressNames[f.TypeName] {
				prog = f
			} else {
				res = f
			}
		}
		if prog != nil && res != nil && a.message(res.TypeName) != nil {
			return &progress{chunk: msg, result: a.message(res.TypeName), progress: prog, resultF: res}
		}
	}
	return nil
}

// tool is what every language writes of one selected RPC.
type tool struct {
	key      string // ServiceName_MethodGoName
	method   *methodNode
	opts     *MCPMethodOpts
	meta     ToolMeta
	input    string // the inputSchema, as JSON
	output   string // the outputSchema, as JSON, or ""
	progress *progress
}

// tools are the RPCs of s that become tools in a language: unary ones, and
// server-streaming ones with the progress convention where streaming is
// supported. The tools of a service, with their schemas, are worked out
// once and shared by every language; they are not changed after.
func (a *api) tools(s *serviceNode, streaming bool) []*tool {
	all, ok := a.toolsOf[s.Name]
	if !ok {
		all = a.buildTools(s)
		a.toolsOf[s.Name] = all
	}
	if streaming {
		return all
	}
	// A server-streaming RPC is a tool only with the progress convention.
	var out []*tool
	for _, t := range all {
		if t.progress == nil {
			out = append(out, t)
		}
	}
	return out
}

// buildTools are the tools of s where streaming is supported.
func (a *api) buildTools(s *serviceNode) []*tool {
	var out []*tool
	for _, m := range s.methods {
		if !a.includeMethod(s, m) || m.ClientStreaming {
			continue
		}
		var p *progress
		if m.ServerStreaming {
			if p = a.progressStream(m); p == nil {
				continue
			}
		}
		t := &tool{key: shortName(s.Name) + "_" + m.goName, method: m, progress: p}
		name := buildToolName(m.Name)
		desc := a.comment(s.file, m.Node)
		t.opts = a.methodOptions(m)
		if t.opts != nil {
			if t.opts.ToolName != "" {
				name = t.opts.ToolName
			}
			if t.opts.ToolDescription != "" {
				desc = t.opts.ToolDescription
			}
		}
		t.meta = ToolMeta{Name: name, Description: desc}
		if t.opts != nil {
			t.meta.Title = t.opts.ToolTitle
			t.meta.Icons = t.opts.ToolIcons
			t.meta.Hints = t.opts.Hints
		}
		if in := a.message(m.Input); in != nil {
			t.input = schemaJSON(a.inputSchema(in, false, desc))
		}
		out2 := a.message(m.Output)
		if p != nil {
			out2 = p.result
		}
		if out2 != nil {
			t.output = a.outputSchemaFor(m.Name, out2)
		}
		out = append(out, t)
	}
	return out
}

// basePath is the default HTTP path of a service's MCP endpoint.
func basePath(service string) string {
	return "/" + strings.ToLower(strings.ReplaceAll(service, ".", "/")) + "/mcp"
}

const maxToolNameLen = 64

var versionRe = regexp.MustCompile(`^v\d+$`)

// buildToolName is the MCP tool name of a method: service-method_vN in
// snake_case, from its full name, at most 64 characters.
func buildToolName(fullName string) string {
	parts := strings.Split(fullName, ".")
	if len(parts) < 2 {
		return mangleHeadIfTooLong(strings.ToLower(strings.ReplaceAll(fullName, ".", "_")), maxToolNameLen)
	}
	method, service := parts[len(parts)-1], parts[len(parts)-2]
	version := ""
	for i := len(parts) - 3; i >= 0; i-- {
		if versionRe.MatchString(parts[i]) {
			version = parts[i]
			break
		}
	}
	name := naming.Snake(service) + "-" + naming.Snake(method)
	if version != "" {
		name += "_" + version
	}
	return mangleHeadIfTooLong(name, maxToolNameLen)
}

// mangleHeadIfTooLong keeps the tail of a name longer than maxLen and puts a
// short hash of the whole before it.
func mangleHeadIfTooLong(name string, maxLen int) string {
	if len(name) <= maxLen {
		return name
	}
	hash := sha1.Sum([]byte(name))
	prefix := new(big.Int).SetBytes(hash[:]).Text(36)[:6]
	available := maxLen - len(prefix) - 1
	if available <= 0 {
		return prefix
	}
	return prefix + "_" + name[len(name)-available:]
}

// goCamelCase is a proto name as protoc-gen-go turns it into a Go name:
// words start at an underscore or a capital, each starts upper case, a
// leading underscore is an X, and digits stay.
//
// It is a port of GoCamelCase in google.golang.org/protobuf/internal/strs,
// Copyright 2019 The Go Authors, under the BSD 3-Clause licence of
// https://github.com/protocolbuffers/protobuf-go/blob/master/LICENSE.
func goCamelCase(s string) string {
	var b []byte
	lower := func(c byte) bool { return c >= 'a' && c <= 'z' }
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '.' && i+1 < len(s) && lower(s[i+1]):
		case c == '.':
			b = append(b, '_')
		case c == '_' && (i == 0 || s[i-1] == '.'):
			b = append(b, 'X')
		case c == '_' && i+1 < len(s) && lower(s[i+1]):
		case c >= '0' && c <= '9':
			b = append(b, c)
		default:
			if lower(c) {
				c -= 'a' - 'A'
			}
			b = append(b, c)
			for ; i+1 < len(s) && lower(s[i+1]); i++ {
				b = append(b, s[i+1])
			}
		}
	}
	return string(b)
}
