package main

import (
	"os"
	"reflect"
	"slices"
	"testing"

	"github.com/the-protobuf-project/kiln/abi/go/factsv1"
	"github.com/the-protobuf-project/kiln/abi/go/plugin"

	"github.com/the-protobuf-project/kiln/abi/go/golden"
	"github.com/the-protobuf-project/kiln/abi/go/plugintest"
)

// TestCases runs the generator on each case in testdata, on the request that
// kiln makes, and compares what it writes with the case's golden files. Run
// "go test -update" or "kiln plugin test --update" to rewrite them. kiln
// must be installed, or KILN must name it.
func TestCases(t *testing.T) {
	for _, c := range plugintest.Cases(t, "testdata") {
		t.Run(c.Name, func(t *testing.T) {
			req := plugintest.Request(t, c.Protos, c.Param)
			got := plugintest.Generate(t, options, req, generate)
			golden.Check(t, c.Golden, got)
			// A second run must write the same.
			golden.Same(t, got, plugintest.Generate(t, options, req, generate))
		})
	}
}

// TestFileDecodeMatchesWhole checks, on each case, that what IRFile and
// FactsFile decode of every file of the request, imported ones too, is what
// IR and Facts decode of it, and that the Context lists the files in the
// order of the graph, which the generator keeps.
func TestFileDecodeMatchesWhole(t *testing.T) {
	for _, c := range plugintest.Cases(t, "testdata") {
		t.Run(c.Name, func(t *testing.T) {
			req := plugintest.Request(t, c.Protos, c.Param)
			plugintest.Generate(t, options, req, func(g *plugin.Gen) error {
				ctx, err := g.Context()
				if err != nil {
					return err
				}
				graph, err := g.IR()
				if err != nil {
					return err
				}
				facts, err := g.Facts()
				if err != nil {
					return err
				}
				var order []string
				for _, f := range ctx.GetFiles() {
					order = append(order, f.GetPath())
				}
				var irOrder []string
				for _, f := range graph.Files {
					irOrder = append(irOrder, f.Name)
				}
				if !slices.Equal(order, irOrder) {
					t.Errorf("Context files %v, graph files %v", order, irOrder)
				}
				for _, fd := range g.Request.GetProtoFile() {
					path := fd.GetName()
					one, err := g.IRFile(path)
					if err != nil {
						return err
					}
					if !reflect.DeepEqual(one, graph.File(path)) {
						t.Errorf("%s: IRFile differs from IR", path)
					}
					fs, err := g.FactsFile(path)
					if err != nil {
						return err
					}
					var want []factsv1.Node
					for _, n := range facts.Nodes {
						if n.File == path {
							want = append(want, n)
						}
					}
					if !reflect.DeepEqual(fs.Nodes, want) && len(fs.Nodes)+len(want) > 0 {
						t.Errorf("%s: FactsFile has %d nodes, Facts %d", path, len(fs.Nodes), len(want))
					}
				}
				return nil
			})
		})
	}
}

// TestDecodesOnlyWhatItFollows checks that the generator decodes the files
// to generate and only those imported files that a type leads into: never
// descriptor.proto, whose types no schema uses, and in all fewer files than
// the request has.
func TestDecodesOnlyWhatItFollows(t *testing.T) {
	for _, c := range plugintest.Cases(t, "testdata") {
		t.Run(c.Name, func(t *testing.T) {
			req := plugintest.Request(t, c.Protos, c.Param)
			var a *api
			total := 0
			plugintest.Generate(t, options, req, func(g *plugin.Gen) error {
				total = len(g.Request.GetProtoFile())
				var err error
				a, err = run(g)
				return err
			})
			var decoded []string
			for path := range a.files {
				decoded = append(decoded, path)
			}
			slices.Sort(decoded)
			for _, path := range a.order {
				if a.files[path] == nil {
					t.Errorf("%s is to generate but was not decoded", path)
				}
			}
			if a.files["google/protobuf/descriptor.proto"] != nil {
				t.Error("decoded google/protobuf/descriptor.proto")
			}
			if len(decoded) >= total {
				t.Errorf("decoded all %d files: %v", total, decoded)
			}
			t.Logf("decoded %d of %d files: %v", len(decoded), total, decoded)
		})
	}
}

// TestProtocModeCache runs each case as protoc and buf would, where the
// plugin runs kiln itself, with kiln's Context cache off, empty, and
// filled by the run before. All three must write what the plugin writes
// under kiln, so the cache cannot make the output stale or wrong.
func TestProtocModeCache(t *testing.T) {
	dir := t.TempDir()
	for _, c := range plugintest.Cases(t, "testdata") {
		t.Run(c.Name, func(t *testing.T) {
			req := plugintest.Request(t, c.Protos, c.Param)
			want := plugintest.Generate(t, options, req, generate)
			detached := plugintest.Detach(t, req)
			for _, run := range []struct{ name, cache string }{{"off", "off"}, {"cold", dir + "/" + c.Name}, {"warm", dir + "/" + c.Name}} {
				t.Setenv(plugin.CacheEnv, run.cache)
				got := plugintest.Generate(t, options, detached, generate)
				if !reflect.DeepEqual(got, want) {
					t.Errorf("cache %s: the output differs from the one under kiln", run.name)
				}
			}
			entries, err := os.ReadDir(dir + "/" + c.Name)
			if err != nil || len(entries) != 1 {
				t.Errorf("the cache holds %d entries (%v); want 1", len(entries), err)
			}
		})
	}
}
