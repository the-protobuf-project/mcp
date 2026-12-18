package main

import _ "embed"

// defaults.binpb is the google.protobuf.FeatureSetDefaults of the standard
// features and of (mcp.v1.codegen), for proto2 to edition 2024, as protoc
// computes them from ../protobuf/mcp/v1/features.proto. The extension number
// of (mcp.v1.codegen) lives only in features.proto; this file and the Go
// types in protobuf/mcppbv1 both follow it.
//
// Regenerate with "go generate ./protoc-gen-mcp" (or "just proto-gen-go"),
// protoc on PATH. CI fails when it differs from what protoc computes now:
// the "Generated mcppbv1 is current" job, and //protoc-gen-mcp:defaults_test.
//
//go:generate protoc -I ../protobuf --edition_defaults_out=defaults.binpb --edition_defaults_minimum=PROTO2 --edition_defaults_maximum=2024 mcp/v1/features.proto
//go:embed defaults.binpb
var defaultsBinpb []byte
