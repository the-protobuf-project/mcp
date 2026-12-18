package mcppbv1_test

// The store#87 guard. mcppbv1 and the Buf SDK package of mcp.v1 register the
// same files (mcp/v1/*.proto) and the same extensions (51000-51006 on the
// google.protobuf option messages) with protobuf-go, so a binary that links
// both panics during init. This repository uses mcppbv1 only; the test fails
// if any binary or test binary of its Go modules links both.

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/the-protobuf-project/mcp/v2/protobuf/mcppbv1"
)

const (
	// local is this package.
	local = "github.com/the-protobuf-project/mcp/v2/protobuf/mcppbv1"
	// bufSDK is the prefix of the Buf SDK packages of the mcp module.
	bufSDK = "buf.build/gen/go/the-protobuf-project/mcp/"
)

// modules are the Go modules of the repository, relative to its root, with
// the environment their CI job tests them in.
var modules = []struct {
	dir string
	env []string
}{
	{dir: "."},
	{dir: "examples"},
	// examples/mime is outside go.work (see its go.mod).
	{dir: "examples/mime", env: []string{"GOWORK=off"}},
}

type pkg struct {
	ImportPath string
	Name       string
	Deps       []string
}

// bothLinked returns the packages of list that link local and a Buf SDK
// package of mcp.v1, with the SDK packages each one links.
func bothLinked(list []pkg) map[string][]string {
	out := map[string][]string{}
	for _, p := range list {
		var hasLocal bool
		var sdk []string
		for _, d := range append([]string{p.ImportPath}, p.Deps...) {
			switch {
			case d == local:
				hasLocal = true
			case strings.HasPrefix(d, bufSDK):
				sdk = append(sdk, d)
			}
		}
		if hasLocal && len(sdk) > 0 {
			sort.Strings(sdk)
			out[p.ImportPath] = sdk
		}
	}
	return out
}

// list runs go list -test over every package of the module in dir. Each
// main package and each test binary ("p.test") carries in Deps everything
// it links.
func list(t *testing.T, dir string, env []string) []pkg {
	t.Helper()
	cmd := exec.Command("go", "list", "-test", "-json=ImportPath,Name,Deps", "./...")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go list in %s: %v\n%s", dir, err, stderr.String())
	}
	var pkgs []pkg
	dec := json.NewDecoder(bytes.NewReader(out))
	for {
		var p pkg
		if err := dec.Decode(&p); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			t.Fatalf("go list in %s: %v", dir, err)
		}
		pkgs = append(pkgs, p)
	}
	return pkgs
}

// TestNoBinaryLinksBothPackages is the guard itself.
func TestNoBinaryLinksBothPackages(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Fatalf("this test runs go list: %v", err)
	}
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	linksLocal := 0
	for _, m := range modules {
		pkgs := list(t, filepath.Join(root, m.dir), m.env)
		for _, p := range pkgs {
			for _, d := range p.Deps {
				if d == local {
					linksLocal++
					break
				}
			}
		}
		for p, sdk := range bothLinked(pkgs) {
			t.Errorf("%s (module %s) links %s and %s: both register mcp/v1/*.proto (store#87). Use %s only; generate with a go_package override to it (protobuf/README.md)",
				p, m.dir, local, strings.Join(sdk, ", "), local)
		}
	}
	// The guard reads real dependency lists: the plugin, its tests and the
	// examples link this package.
	if linksLocal == 0 {
		t.Fatalf("no package of %v links %s; go list returned nothing useful", modules, local)
	}
}

// TestBothLinkedDetects proves the check is not vacuous.
func TestBothLinkedDetects(t *testing.T) {
	got := bothLinked([]pkg{
		{ImportPath: "a", Name: "main", Deps: []string{local, bufSDK + "protocolbuffers/go/mcp/v1"}},
		{ImportPath: "b", Name: "main", Deps: []string{local}},
		{ImportPath: "c", Name: "main", Deps: []string{bufSDK + "protocolbuffers/go/mcp/v1"}},
	})
	if len(got) != 1 || got["a"] == nil {
		t.Fatalf("bothLinked = %v, want only a", got)
	}
}

// TestRegistration checks that this package registers mcp.v1 under the
// file names other packages import it by.
func TestRegistration(t *testing.T) {
	if got := mcppbv1.File_mcp_v1_annotations_proto.Path(); got != "mcp/v1/annotations.proto" {
		t.Errorf("annotations path = %q", got)
	}
	if got := mcppbv1.E_Codegen.TypeDescriptor().FullName(); got != "mcp.v1.codegen" {
		t.Errorf("codegen = %q", got)
	}
}
