package main

import (
	"bytes"
	"path"
	"strings"

	"github.com/the-protobuf-project/kiln/abi/go/header"
	"github.com/the-protobuf-project/kiln/abi/go/naming"
	"github.com/the-protobuf-project/kiln/abi/go/plugin"
)

// RsMethodInfo carries the Rust names of one RPC.
type RsMethodInfo struct {
	RsMethodName    string // snake_case method name, e.g. create_todo
	ConstName       string // SCREAMING_SNAKE constant prefix, e.g. TODO_SERVICE_CREATE_TODO
	ToolName        string
	Description     string
	MethodOpts      *MCPMethodOpts
	StreamProgress  *StreamProgressInfo // non-nil for a progress stream
	RequestType     string
	ResponseType    string // the result type for a progress stream
	StreamChunkType string
}

// rsParams is what rust.tpl gets.
type rsParams struct {
	Header           string
	SchemaJSON       map[string]string
	OutputSchemaJSON map[string]string
	ToolMeta         map[string]ToolMeta
	Services         map[string]map[string]RsMethodInfo
	ServiceBasePaths map[string]string
	ServiceOpts      map[string]*MCPServiceOpts
	SvcSnake         map[string]string
	SvcScreaming     map[string]string
}

// snake is a CamelCase name in snake_case, a run of capitals one word.
func snake(s string) string { return naming.Snake(s) }

// screaming is a name in SCREAMING_SNAKE_CASE: the upper case of snake, so
// "TodoService_CreateTodo" is TODO_SERVICE__CREATE_TODO, as the constants
// of the generated code have always been named.
func screaming(s string) string { return strings.ToUpper(snake(s)) }

// generateRust writes <dir>/<stem>.mcp.rs for each file with services.
func (a *api) generateRust(g *plugin.Gen) error {
	for _, fd := range g.Generate {
		f := a.file(fd.Path())
		ss := services(f)
		if len(ss) == 0 {
			continue
		}
		p := rsParams{
			Header:           header.Render("//", header.Info{PluginVersion: version, Compiler: g.Compiler(), Source: f.Name}),
			SchemaJSON:       map[string]string{},
			OutputSchemaJSON: map[string]string{},
			ToolMeta:         map[string]ToolMeta{},
			Services:         map[string]map[string]RsMethodInfo{},
			ServiceBasePaths: map[string]string{},
			ServiceOpts:      map[string]*MCPServiceOpts{},
			SvcSnake:         map[string]string{},
			SvcScreaming:     map[string]string{},
		}
		for _, s := range ss {
			methods := map[string]RsMethodInfo{}
			for _, t := range a.tools(s, true) {
				info := RsMethodInfo{
					RsMethodName: snake(t.method.goName),
					ConstName:    screaming(t.key),
					ToolName:     t.meta.Name,
					Description:  t.meta.Description,
					MethodOpts:   t.opts,
					RequestType:  shortName(t.method.Input),
					ResponseType: shortName(t.method.Output),
				}
				if t.progress != nil {
					info.StreamProgress = &StreamProgressInfo{ServiceName: shortName(s.Name), MethodName: t.method.goName}
					info.ResponseType = shortName(t.progress.result.Name)
					info.StreamChunkType = shortName(t.method.Output)
				}
				methods[t.method.goName] = info
				p.SchemaJSON[t.key] = t.input
				p.OutputSchemaJSON[t.key] = t.output
				p.ToolMeta[t.key] = t.meta
			}
			name := shortName(s.Name)
			p.Services[name] = methods
			p.ServiceBasePaths[name] = basePath(s.Name)
			p.ServiceOpts[name] = a.allServiceOptions(s)
			p.SvcSnake[name] = snake(name)
			p.SvcScreaming[name] = screaming(name)
		}
		var buf bytes.Buffer
		if err := render(&buf, "rust.tpl", p); err != nil {
			return err
		}
		g.Write(path.Join(path.Dir(f.Name), strings.TrimSuffix(path.Base(f.Name), ".proto")+".mcp.rs"), buf.Bytes())
	}
	return nil
}
