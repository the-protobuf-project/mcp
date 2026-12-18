// Package mcppbv1 is the Go package of the mcp.v1 protos in
// ../mcp/v1: the MCP options (annotations.proto and the files it imports) and
// the code generation features of protoc-gen-mcp (features.proto). Every
// *.pb.go file here is protoc-gen-go output; this file is the only one
// written by hand.
//
// It is the one Go home of mcp.v1. Do not use the Buf SDK package
// buf.build/gen/go/the-protobuf-project/mcp/protocolbuffers/go/mcp/v1: it
// registers the same files and extensions, so a binary that links both
// panics at init (store#87). link_test.go fails if any binary of this
// repository links both. Code generated with buf managed mode reaches this
// package through a go_package override; see ../README.md.
//
// Regenerate with "go generate ./protobuf/mcppbv1" (or "just proto-gen-go")
// with protoc on PATH. protoc-gen-go is built from the
// google.golang.org/protobuf version in go.mod, into ../../bin. CI fails
// when the files here differ from what that produces.
package mcppbv1

//go:generate go build -o ../../bin/protoc-gen-go google.golang.org/protobuf/cmd/protoc-gen-go
//go:generate protoc -I .. --plugin=protoc-gen-go=../../bin/protoc-gen-go --go_out=. --go_opt=module=github.com/the-protobuf-project/mcp/v2/protobuf/mcppbv1 mcp/v1/annotations.proto mcp/v1/app.proto mcp/v1/cache.proto mcp/v1/elicitation.proto mcp/v1/enum.proto mcp/v1/features.proto mcp/v1/field.proto mcp/v1/field_type.proto mcp/v1/icon.proto mcp/v1/mime_type.proto mcp/v1/progress.proto mcp/v1/prompt.proto mcp/v1/resource.proto mcp/v1/service_options.proto
