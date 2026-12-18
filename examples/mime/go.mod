// examples/mime is its own module, outside go.work and outside the examples
// module.
//
// Its generated code blank-imports github.com/the-protobuf-project/mcp/v2/protobuf/mcppbv1,
// the one Go package of the mcp.v1 annotations. The other examples import the
// same package now (they used to import the Buf SDK, which registers the same
// files, and a binary with both panics during package init), so the module
// boundary is no longer what keeps them apart. Its protos still resolve
// mcp/v1 from protobuf/ rather than from the published module (see
// README.md), and folding it back into examples/ is left to a later change.
// protobuf/mcppbv1/link_test.go checks that no binary here links the Buf SDK
// next to mcppbv1.
module github.com/the-protobuf-project/mcp/examples/mime

go 1.27.0

require (
	github.com/the-protobuf-project/mcp/v2 v2.0.0-00010101000000-000000000000
	github.com/the-protobuf-project/runtime-go/agents v0.1.0
	google.golang.org/genproto/googleapis/api v0.0.0-20261019180522-ce908d29299b
	google.golang.org/grpc v1.85.1
	google.golang.org/protobuf v1.36.12
)

require (
	github.com/google/jsonschema-go v0.4.3 // indirect
	github.com/modelcontextprotocol/go-sdk v1.9.1 // indirect
	github.com/segmentio/asm v1.2.1 // indirect
	github.com/segmentio/encoding v0.5.4 // indirect
	github.com/the-protobuf-project/runtime-go/telemetry v0.0.0-20261118052056-98385b147b4d // indirect
	github.com/yosida95/uritemplate/v3 v3.0.2 // indirect
	golang.org/x/net v0.61.0 // indirect
	golang.org/x/oauth2 v0.37.0 // indirect
	golang.org/x/sync v0.24.0 // indirect
	golang.org/x/sys v0.49.0 // indirect
	golang.org/x/text v0.43.0 // indirect
	golang.org/x/time v0.16.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20261019180522-ce908d29299b // indirect
)

replace github.com/the-protobuf-project/mcp/v2 => ../..
