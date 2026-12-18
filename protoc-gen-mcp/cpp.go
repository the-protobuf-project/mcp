package main

import (
	"bytes"
	"path"
	"sort"
	"strings"

	"github.com/the-protobuf-project/kiln/abi/go/header"
	"github.com/the-protobuf-project/kiln/abi/go/plugin"
)

// CppMethodInfo carries the C++ names of one RPC.
type CppMethodInfo struct {
	CppMethodName string // snake_case, e.g. create_todo
	GoName        string // the RPC's name for the stub call, e.g. CreateTodo
	ConstName     string
	ToolName      string
	Description   string
	InputType     string // C++ request type
	OutputType    string // C++ response type
	MethodOpts    *MCPMethodOpts
}

// cppParams is what the C++ templates get.
type cppParams struct {
	Header            string
	ProtoPackage      string // e.g. "todo.v1"
	CppNamespace      string // e.g. "todo::v1"
	NamespaceOpen     string
	NamespaceClose    string
	IncludePath       string // e.g. "todo/v1/todo_service.mcp.h"
	GrpcInclude       string // e.g. "todo/v1/todo_service.grpc.pb.h"
	SchemaJSON        map[string]string
	OutputSchemaJSON  map[string]string
	ToolMeta          map[string]ToolMeta
	Services          map[string]map[string]CppMethodInfo
	ServiceBasePaths  map[string]string
	ServiceOpts       map[string]*MCPServiceOpts
	SvcSnake          map[string]string
	SvcScreaming      map[string]string
	CrateName         string // e.g. "todo_v1_mcp_cpp"
	CrateLicense      string // SPDX expression for Cargo.toml; empty writes none
	McpCcPath         string
	GenRoot           string // the generated root, relative to rust/
	FirstServiceName  string
	FirstServiceSnake string
}

// generateCpp writes the C++ adapter of every file with services, in path
// order, and once, from one file, the shared files (rust/*, Makefile,
// main.cc): from the first file that has a tool, else the first file.
// The C++ output has no streaming tools.
func (a *api) generateCpp(g *plugin.Gen) error {
	var paths []string
	for _, fd := range g.Generate {
		if len(services(a.file(fd.Path()))) > 0 {
			paths = append(paths, fd.Path())
		}
	}
	sort.Strings(paths)
	shared := 0
found:
	for i, p := range paths {
		for _, s := range services(a.file(p)) {
			if len(a.tools(s, false)) > 0 {
				shared = i
				break found
			}
		}
	}
	for i, p := range paths {
		if err := a.cppFile(g, p, i == shared); err != nil {
			return err
		}
	}
	return nil
}

func (a *api) cppFile(g *plugin.Gen, file string, withShared bool) error {
	f := a.file(file)
	dir := path.Dir(file)
	stem := strings.TrimSuffix(path.Base(file), ".proto")
	pkg := f.Package
	ss := services(f)
	p := cppParams{
		ProtoPackage:     pkg,
		CppNamespace:     strings.ReplaceAll(pkg, ".", "::"),
		IncludePath:      path.Join(dir, stem+".mcp.h"),
		GrpcInclude:      path.Join(dir, stem+".grpc.pb.h"),
		SchemaJSON:       map[string]string{},
		OutputSchemaJSON: map[string]string{},
		ToolMeta:         map[string]ToolMeta{},
		Services:         map[string]map[string]CppMethodInfo{},
		ServiceBasePaths: map[string]string{},
		ServiceOpts:      map[string]*MCPServiceOpts{},
		SvcSnake:         map[string]string{},
		SvcScreaming:     map[string]string{},
		CrateName:        strings.ReplaceAll(pkg, ".", "_") + "_mcp_cpp",
		CrateLicense:     a.p.rustLicense,
		McpCcPath:        path.Join(dir, stem+".mcp.cc"),
		GenRoot:          "..",
	}
	parts := strings.Split(pkg, ".")
	open := make([]string, len(parts))
	closers := make([]string, len(parts))
	for i, part := range parts {
		open[i] = "namespace " + part + " {"
		closers[i] = "}"
	}
	p.NamespaceOpen = strings.Join(open, " ")
	p.NamespaceClose = strings.Join(closers, " ") + " // namespace " + p.CppNamespace
	for _, s := range ss {
		methods := map[string]CppMethodInfo{}
		for _, t := range a.tools(s, false) {
			methods[t.method.goName] = CppMethodInfo{
				CppMethodName: snake(t.method.goName),
				GoName:        t.method.goName,
				ConstName:     screaming(t.key),
				ToolName:      t.meta.Name,
				Description:   t.meta.Description,
				InputType:     a.cppTypeName(t.method.Input, pkg),
				OutputType:    a.cppTypeName(t.method.Output, pkg),
				MethodOpts:    t.opts,
			}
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
	// main.cc serves the first service in declaration order.
	if len(ss) > 0 {
		p.FirstServiceName = shortName(ss[0].Name)
		p.FirstServiceSnake = snake(p.FirstServiceName)
	}
	hdr := func(prefix string) string {
		return header.Render(prefix, header.Info{PluginVersion: version, Compiler: g.Compiler(), Source: file})
	}
	write := func(out, tpl, prefix string) error {
		p.Header = hdr(prefix)
		var buf bytes.Buffer
		if err := render(&buf, tpl, p); err != nil {
			return err
		}
		g.Write(out, buf.Bytes())
		return nil
	}
	outs := [][3]string{
		{path.Join(dir, stem+".mcp.h"), "mcp.h.tpl", "//"},
		{path.Join(dir, stem+".mcp.cc"), "impl.tpl", "//"},
	}
	if withShared {
		outs = append(outs,
			[3]string{"rust/lib.rs", "bridge.tpl", "//"},
			[3]string{"rust/mcp_handler.rs", "handler.tpl", "//"},
			[3]string{"rust/Cargo.toml", "cargo_toml.tpl", "#"},
			[3]string{"rust/build.rs", "build_rs.tpl", "//"},
			[3]string{"rust/mcp_include.h", "mcp_include.tpl", "//"},
			[3]string{"Makefile", "makefile.tpl", "#"},
			[3]string{"main.cc", "main.tpl", "//"},
		)
	}
	for _, o := range outs {
		if err := write(o[0], o[1], o[2]); err != nil {
			return err
		}
	}
	return nil
}

// cppTypeName is the C++ name of a message as the code of package pkg
// refers to it: nested names joined with _, and the namespace when the
// message is in another package.
func (a *api) cppTypeName(full, pkg string) string {
	msgPkg := ""
	if m := a.message(full); m != nil {
		msgPkg = a.file(m.file).Package
	}
	local := strings.ReplaceAll(strings.TrimPrefix(full, msgPkg+"."), ".", "_")
	if msgPkg == pkg {
		return local
	}
	return "::" + strings.ReplaceAll(msgPkg, ".", "::") + "::" + local
}
