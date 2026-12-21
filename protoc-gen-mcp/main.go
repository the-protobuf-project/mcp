// Command protoc-gen-mcp is a kiln plugin. It is an ordinary protoc
// plugin, so kiln, protoc and buf all run it:
//
//	kiln --emit=mcp=gen
//	protoc --mcp_out=gen api.proto
//
// Under kiln the API graph and the facts come with the request. Under protoc
// and buf the plugin runs kiln to get them, so kiln must be installed.
package main

import (
	"fmt"
	"os"

	"github.com/the-protobuf-project/kiln/abi/go/header"
	"github.com/the-protobuf-project/kiln/abi/go/plugin"
)

// version is the plugin's version, written in the header of each file. A
// release stamps it (scripts/set-version.ts, and GoReleaser with
// -ldflags "-X main.version=vX.Y.Z" from the tag).
var version = "v2.0.2"

// options are the editions the plugin supports. The zero value is proto2 to
// edition 2024.
var options = plugin.Options{}

// init sets up the header of the generated files. It runs in tests too,
// where the program is the test binary, so the header names the plugin.
func init() {
	header.SetTool("protoc-gen-mcp")
	header.SetProject("github.com/the-protobuf-project/mcp")
}

func main() {
	if len(os.Args) == 2 && os.Args[1] == "--version" {
		fmt.Println("protoc-gen-mcp " + version)
		return
	}
	options.Run(generate)
}
