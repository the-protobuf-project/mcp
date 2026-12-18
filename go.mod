module github.com/the-protobuf-project/mcp/v2

go 1.27.0

retract v2.0.0 // published with the wrong module path

require (
	buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go v1.36.12-20261204210525-474a40234d2e.2
	github.com/the-protobuf-project/kiln/abi/go v0.2.0
	google.golang.org/protobuf v1.36.12
)
