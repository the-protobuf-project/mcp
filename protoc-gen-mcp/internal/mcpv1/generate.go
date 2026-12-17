// Package mcpv1 holds the Go types of the mcp.v1 options and features
// (../../../protobuf/mcp/v1), generated for this plugin alone. The plugin
// does not use the Buf SDK of mcp.v1: features.proto is not published, and
// one copy of the types keeps the protobuf registry free of clashes.
//
// defaults.binpb is the google.protobuf.FeatureSetDefaults of the standard
// features and of (mcp.v1.codegen), for proto2 to edition 2024, as protoc
// computes them from features.proto. The extension number of
// (mcp.v1.codegen) lives only in features.proto; both outputs follow it.
//
// Regenerate with "go generate ./internal/mcpv1" (protoc and protoc-gen-go
// on PATH).
package mcpv1

import _ "embed"

//go:generate protoc -I ../../../protobuf --go_out=. --go_opt=module=github.com/the-protobuf-project/mcp/v2/protoc-gen-mcp/internal/mcpv1 --go_opt=Mmcp/v1/annotations.proto=github.com/the-protobuf-project/mcp/v2/protoc-gen-mcp/internal/mcpv1;mcpv1 --go_opt=Mmcp/v1/app.proto=github.com/the-protobuf-project/mcp/v2/protoc-gen-mcp/internal/mcpv1;mcpv1 --go_opt=Mmcp/v1/cache.proto=github.com/the-protobuf-project/mcp/v2/protoc-gen-mcp/internal/mcpv1;mcpv1 --go_opt=Mmcp/v1/elicitation.proto=github.com/the-protobuf-project/mcp/v2/protoc-gen-mcp/internal/mcpv1;mcpv1 --go_opt=Mmcp/v1/enum.proto=github.com/the-protobuf-project/mcp/v2/protoc-gen-mcp/internal/mcpv1;mcpv1 --go_opt=Mmcp/v1/features.proto=github.com/the-protobuf-project/mcp/v2/protoc-gen-mcp/internal/mcpv1;mcpv1 --go_opt=Mmcp/v1/field_type.proto=github.com/the-protobuf-project/mcp/v2/protoc-gen-mcp/internal/mcpv1;mcpv1 --go_opt=Mmcp/v1/field.proto=github.com/the-protobuf-project/mcp/v2/protoc-gen-mcp/internal/mcpv1;mcpv1 --go_opt=Mmcp/v1/icon.proto=github.com/the-protobuf-project/mcp/v2/protoc-gen-mcp/internal/mcpv1;mcpv1 --go_opt=Mmcp/v1/mime_type.proto=github.com/the-protobuf-project/mcp/v2/protoc-gen-mcp/internal/mcpv1;mcpv1 --go_opt=Mmcp/v1/progress.proto=github.com/the-protobuf-project/mcp/v2/protoc-gen-mcp/internal/mcpv1;mcpv1 --go_opt=Mmcp/v1/prompt.proto=github.com/the-protobuf-project/mcp/v2/protoc-gen-mcp/internal/mcpv1;mcpv1 --go_opt=Mmcp/v1/resource.proto=github.com/the-protobuf-project/mcp/v2/protoc-gen-mcp/internal/mcpv1;mcpv1 --go_opt=Mmcp/v1/service_options.proto=github.com/the-protobuf-project/mcp/v2/protoc-gen-mcp/internal/mcpv1;mcpv1 mcp/v1/annotations.proto mcp/v1/app.proto mcp/v1/cache.proto mcp/v1/elicitation.proto mcp/v1/enum.proto mcp/v1/features.proto mcp/v1/field_type.proto mcp/v1/field.proto mcp/v1/icon.proto mcp/v1/mime_type.proto mcp/v1/progress.proto mcp/v1/prompt.proto mcp/v1/resource.proto mcp/v1/service_options.proto
//go:generate protoc -I ../../../protobuf --edition_defaults_out=defaults.binpb --edition_defaults_minimum=PROTO2 --edition_defaults_maximum=2024 mcp/v1/features.proto

// Defaults is the encoded google.protobuf.FeatureSetDefaults.
//
//go:embed defaults.binpb
var Defaults []byte
