package main

import (
	"bytes"
	"fmt"
	"go/format"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"google.golang.org/protobuf/compiler/protogen"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/pluginpb"

	"github.com/the-protobuf-project/kiln/abi/go/header"
	"github.com/the-protobuf-project/kiln/abi/go/irv1"
	"github.com/the-protobuf-project/kiln/abi/go/plugin"
)

// The Go output: a <prefix>.pb.mcp.go per file with services, next to the
// .pb.go of protoc-gen-go, and one mcp_shared.pb.mcp.go per Go package.
//
// The Go package, import path and file names follow protoc-gen-go's rules
// (go_package, M..., paths, module), and the Go names of messages, methods
// and oneof fields are protoc-gen-go's, which add no acronyms and resolve
// clashes. Only protoc-gen-go's own library, protogen, applies those rules
// exactly, so the Go output asks it for them and for nothing else.

const goExtension = ".pb.mcp.go"

// goSharedBasename is the stem of the per-package shared file. A proto named
// mcp_shared.proto is rejected rather than overwritten.
const goSharedBasename = "mcp_shared"

// ToolMeta holds the MCP tool name and description of one RPC.
type ToolMeta struct {
	Name        string
	Title       string
	Description string
	Icons       []MCPIconOpts
	// Hints is nil when the RPC declares no behavioural hints.
	Hints *MCPToolHints
}

// StreamProgressInfo describes a server-streaming RPC that uses McpProgress.
type StreamProgressInfo struct {
	StreamChunkType  string // Go type of the streamed message
	StreamClientType string // e.g. "TodoService_CreateTodoClient"
	StreamServerType string // e.g. "TodoService_CreateTodoServer"
	ResultType       string // Go type of the final result
	ProgressField    string // Go name of the progress oneof field
	ResultField      string // Go name of the result oneof field
	ServiceName      string
	MethodName       string
}

// MethodInfo carries the Go types the template needs for one RPC.
type MethodInfo struct {
	RequestType    string
	ResponseType   string
	MethodOpts     *MCPMethodOpts
	StreamProgress *StreamProgressInfo
	// FullMethod is the gRPC full method name ("/pkg.Service/Method").
	FullMethod string
}

// goParams is what go.tpl gets.
type goParams struct {
	Header            string
	GoPackage         string
	ExtraImports      []string
	SchemaJSON        map[string]string
	OutputSchemaJSON  map[string]string
	ToolMeta          map[string]ToolMeta
	Services          map[string]map[string]MethodInfo
	ServiceBasePaths  map[string]string
	ServiceOpts       map[string]*MCPServiceOpts
	HasStreamProgress bool
	HasAnyMethods     bool
}

// goSharedParams is what go_shared.tpl gets: nothing of any one proto.
type goSharedParams struct {
	Header    string
	GoPackage string
}

// goPackage is the Go package one generated file belongs to.
type goPackage struct {
	dir        string
	name       string
	importPath protogen.GoImportPath
}

// generateGo writes the Go output.
func (a *api) generateGo(g *plugin.Gen) error {
	gp, err := goNames(g.Request)
	if err != nil {
		return err
	}
	idents := map[string]*protogen.Message{}
	for _, f := range gp.Files {
		indexMessages(idents, f.Messages)
	}
	siblings := map[goPackage][]string{}
	var order []goPackage
	for _, fd := range g.Generate {
		f := a.file(fd.Path())
		pf := gp.FilesByPath[fd.Path()]
		ss := services(f)
		if len(ss) == 0 || pf == nil {
			continue
		}
		pkg, out, err := a.goFile(g, f, pf, ss, idents)
		if err != nil {
			return err
		}
		if _, seen := siblings[pkg]; !seen {
			order = append(order, pkg)
		}
		siblings[pkg] = append(siblings[pkg], path.Base(out))
	}
	for _, pkg := range order {
		if err := a.goShared(g, pkg, siblings[pkg]); err != nil {
			return err
		}
	}
	return nil
}

// goNames runs protogen on req for the Go names and paths of its files, and
// nothing else. protogen also turns each file's SourceCodeInfo into
// comments, which the Go output takes from kiln's graph instead, so the
// SourceCodeInfo is held back while it runs: on a large request that is
// about half of protogen's time. req is as it was when goNames returns.
func goNames(req *pluginpb.CodeGeneratorRequest) (*protogen.Plugin, error) {
	saved := make([]*descriptorpb.SourceCodeInfo, len(req.GetProtoFile()))
	for i, f := range req.GetProtoFile() {
		saved[i], f.SourceCodeInfo = f.SourceCodeInfo, nil
	}
	defer func() {
		for i, f := range req.GetProtoFile() {
			f.SourceCodeInfo = saved[i]
		}
	}()
	return protogen.Options{ParamFunc: func(string, string) error { return nil }}.New(req)
}

func indexMessages(idents map[string]*protogen.Message, ms []*protogen.Message) {
	for _, m := range ms {
		idents[string(m.Desc.FullName())] = m
		indexMessages(idents, m.Messages)
	}
}

// goFile writes the .pb.mcp.go of one file and returns its package and the
// stem of its name.
func (a *api) goFile(g *plugin.Gen, f *irv1.File, pf *protogen.File, ss []*serviceNode, idents map[string]*protogen.Message) (goPackage, string, error) {
	importPath := pf.GoImportPath
	pkgName := string(pf.GoPackageName)
	prefix := filepath.ToSlash(pf.GeneratedFilenamePrefix)
	if s := a.p.packageSuffix; s != "" {
		pkgName += s
		prefix = path.Join(path.Dir(prefix), pkgName, path.Base(prefix))
		importPath = protogen.GoImportPath(path.Join(string(pf.GoImportPath), pkgName))
	}
	pkg := goPackage{dir: path.Dir(prefix), name: pkgName, importPath: importPath}

	extra := map[protogen.GoImportPath]string{}
	resolve := func(id protogen.GoIdent) string {
		if id.GoImportPath == importPath {
			return id.GoName
		}
		alias := path.Base(string(id.GoImportPath))
		extra[id.GoImportPath] = alias
		return alias + "." + id.GoName
	}
	p := goParams{
		Header:           header.Render("//", header.Info{PluginVersion: version, Compiler: g.Compiler(), Source: f.Name}),
		GoPackage:        pkgName,
		SchemaJSON:       map[string]string{},
		OutputSchemaJSON: map[string]string{},
		ToolMeta:         map[string]ToolMeta{},
		Services:         map[string]map[string]MethodInfo{},
		ServiceBasePaths: map[string]string{},
		ServiceOpts:      map[string]*MCPServiceOpts{},
	}
	for _, s := range ss {
		methods := map[string]MethodInfo{}
		for _, t := range a.tools(s, true) {
			in, out := idents[t.method.Input], idents[t.method.Output]
			if in == nil || out == nil {
				return pkg, "", fmt.Errorf("%s: no Go type of the input or output of %s", f.Name, t.method.Name)
			}
			info := MethodInfo{
				RequestType:  resolve(in.GoIdent),
				ResponseType: resolve(out.GoIdent),
				MethodOpts:   t.opts,
				FullMethod:   "/" + s.Name + "/" + shortName(t.method.Name),
			}
			if t.progress != nil {
				sp, err := goProgress(s, t, out, idents, resolve)
				if err != nil {
					return pkg, "", err
				}
				info.StreamProgress = sp
				info.ResponseType = sp.ResultType
				p.HasStreamProgress = true
			}
			methods[t.method.goName] = info
			p.SchemaJSON[t.key] = t.input
			p.OutputSchemaJSON[t.key] = t.output
			p.ToolMeta[t.key] = t.meta
			p.HasAnyMethods = true
		}
		name := shortName(s.Name)
		p.Services[name] = methods
		p.ServiceBasePaths[name] = basePath(s.Name)
		p.ServiceOpts[name] = a.allServiceOptions(s)
	}
	// One sorted block of third-party imports: gofmt sorts within a block
	// but never across blocks.
	for importPath, alias := range extra {
		p.ExtraImports = append(p.ExtraImports, alias+" "+`"`+string(importPath)+`"`)
	}
	if p.HasAnyMethods {
		p.ExtraImports = append(p.ExtraImports, `"google.golang.org/grpc"`, `"google.golang.org/protobuf/encoding/protojson"`)
	}
	sort.Strings(p.ExtraImports)
	name := prefix + goExtension
	if err := writeGo(g, name, "go.tpl", p); err != nil {
		return pkg, "", err
	}
	return pkg, path.Base(prefix), nil
}

// goProgress is the Go view of a progress stream.
func goProgress(s *serviceNode, t *tool, chunk *protogen.Message, idents map[string]*protogen.Message, resolve func(protogen.GoIdent) string) (*StreamProgressInfo, error) {
	var progressField, resultField string
	for _, f := range chunk.Fields {
		switch string(f.Desc.FullName()) {
		case t.progress.progress.Name:
			progressField = f.GoName
		case t.progress.resultF.Name:
			resultField = f.GoName
		}
	}
	result := idents[t.progress.result.Name]
	if result == nil || progressField == "" || resultField == "" {
		return nil, fmt.Errorf("%s: no Go types of the progress stream", t.method.Name)
	}
	svc := shortName(s.Name)
	return &StreamProgressInfo{
		StreamChunkType:  resolve(chunk.GoIdent),
		StreamClientType: svc + "_" + t.method.goName + "Client",
		StreamServerType: svc + "_" + t.method.goName + "Server",
		ResultType:       resolve(result.GoIdent),
		ProgressField:    progressField,
		ResultField:      resultField,
		ServiceName:      svc,
		MethodName:       t.method.goName,
	}, nil
}

// goShared writes the helpers every .pb.mcp.go of a package calls, once
// per package. siblings are the stems of the package's protos.
func (a *api) goShared(g *plugin.Gen, pkg goPackage, siblings []string) error {
	out := path.Join(pkg.dir, goSharedBasename+goExtension)
	for _, base := range siblings {
		if base == goSharedBasename {
			return fmt.Errorf("%s: a proto named %s.proto collides with the shared file protoc-gen-mcp emits for package %s; rename the proto",
				out, goSharedBasename, pkg.importPath)
		}
	}
	p := goSharedParams{
		Header:    header.Render("//", header.Info{PluginVersion: version, Compiler: g.Compiler()}),
		GoPackage: pkg.name,
	}
	return writeGo(g, out, "go_shared.tpl", p)
}

// writeGo renders a Go template and writes it gofmt'ed. With the
// parameter module, the module's prefix is taken off the file's name, as
// protoc-gen-go does.
func writeGo(g *plugin.Gen, name, tpl string, data any) error {
	if module := g.Params()["module"]; module != "" {
		rel, ok := strings.CutPrefix(name, module+"/")
		if !ok {
			return fmt.Errorf("%s: generated file does not match prefix %q", name, module)
		}
		name = rel
	}
	var buf bytes.Buffer
	if err := render(&buf, tpl, data); err != nil {
		return err
	}
	src, err := format.Source(buf.Bytes())
	if err != nil {
		return fmt.Errorf("%s: unparsable Go source: %v", name, err)
	}
	g.Write(name, src)
	return nil
}
