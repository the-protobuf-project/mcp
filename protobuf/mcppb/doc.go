// Package mcppb is the mcp.v1 option vocabulary at its GitHub import path.
// It forwards to the Buf SDK package, which owns the registration (store#87).
//
// To change the schema: edit protobuf/mcp/v1, buf push (a branch label is
// enough), go get buf.build/gen/go/the-protobuf-project/mcp/protocolbuffers/go@<commit>, then go generate ./protobuf/mcppb.
package mcppb

//go:generate go run ../../internal/aliasgen -pkg mcppb -out aliases.go buf.build/gen/go/the-protobuf-project/mcp/protocolbuffers/go/mcp/v1
