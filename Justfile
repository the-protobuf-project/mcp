# mcp Justfile
# Run `just --list` to see all available recipes.

mod := "github.com/the-protobuf-project/mcp/v2"
bin := "protoc-gen-mcp"

# Default: list all recipes
default:
    @just --list

# Build the protoc-gen-mcp plugin
build:
    go build -o ./bin/{{bin}} ./protoc-gen-mcp/

# Build with version info baked in (for releases)
build-release version="dev":
    go build -trimpath -ldflags "-s -w -X main.version={{version}}" -o ./bin/{{bin}} ./protoc-gen-mcp/

# Cross-compile for a specific OS/ARCH
build-cross os arch version="dev":
    GOOS={{os}} GOARCH={{arch}} go build -trimpath -ldflags "-s -w -X main.version={{version}}" \
        -o ./bin/{{bin}}-{{os}}-{{arch}}{{if os == "windows" { ".exe" } else { "" } }} \
        ./protoc-gen-mcp/

# Build binaries for all release platforms
build-all version="dev":
    just build-cross linux   amd64 {{version}}
    just build-cross linux   arm64 {{version}}
    just build-cross darwin  amd64 {{version}}
    just build-cross darwin  arm64 {{version}}
    just build-cross windows amd64 {{version}}
    just build-cross windows arm64 {{version}}

# Install the plugin to $GOPATH/bin
install:
    go install ./protoc-gen-mcp/

# Run golangci-lint
lint:
    golangci-lint run ./...

# Run go vet
vet:
    go vet ./...

# Check formatting
fmt-check:
    @test -z "$(gofmt -l .)" || (echo "Files need formatting:" && gofmt -l . && exit 1)

# Format all Go files
fmt:
    gofmt -w .

# Lint proto files
buf-lint:
    cd protobuf && buf lint

# Regenerate protobuf/mcppb, which forwards to the Buf SDK pinned in go.mod
# (store#87: the SDK owns the only registration of mcp.v1). After editing
# protobuf/mcp/v1: buf push (a branch label is enough), then
# go get buf.build/gen/go/the-protobuf-project/mcp/protocolbuffers/go@<commit>,
# then run this. It also regenerates the plugin's own copy of the mcp.v1
# types and the features' edition defaults (protoc-gen-mcp/internal/mcpv1),
# which come from protobuf/mcp/v1 directly (protoc and protoc-gen-go on PATH).
proto-gen-go:
    go generate ./protobuf/mcppb
    go generate ./protoc-gen-mcp/internal/mcpv1

# Run all Go tests (the plugin's tests need kiln and protoc on PATH)
test:
    go test ./...

# Run every test case of the plugin under kiln and as protoc runs it
test-plugin:
    cd protoc-gen-mcp && kiln plugin test

# Run tests with verbose output
test-verbose:
    go test -v ./...

# Run tests with race detector
test-race:
    go test -race ./...

# Run tests with coverage
test-cover:
    go test -coverprofile=coverage.out ./...
    go tool cover -func=coverage.out

# Run Rust tests (covers the generated streaming/progress path via CounterService)
test-rust:
    cd examples/rust && cargo test

# Run C++ example build (Make)
test-cpp:
    cd examples/cpp && make

# Drive every built example server with a real MCP client (examples/conformance).
#
# Servers that are not built are skipped, so this is useful before the Rust and
# C++ toolchains have run; use test-conformance-all to require all three.
test-conformance:
    cd examples && go test ./conformance/ -v

# Build all three example servers, then hold each to the same MCP contract.
test-conformance-all: build-cpp
    cd examples/rust && cargo build --bins
    cd examples && MCP_CONFORMANCE_REQUIRE=go,rust,cpp go test ./conformance/ -v

# Run all tests (Go + Rust + C++), then the cross-language conformance suite
test-all: test test-rust test-cpp test-conformance-all

# Generate C++ proto stubs with local protoc (matches system libprotobuf)
generate-cpp:
    cd examples && buf export proto -o /tmp/proto_export
    mkdir -p examples/proto/generated/cpp
    # Only the dependency stubs are cleared: the service directories also hold
    # the *.mcp.cc/*.mcp.h that protoc-gen-mcp produced, and protoc will not put
    # them back. protoc overwrites the *.pb.* files in place.
    rm -rf examples/proto/generated/cpp/google examples/proto/generated/cpp/mcp
    protoc -I /tmp/proto_export \
        --cpp_out=examples/proto/generated/cpp \
        --grpc_out=examples/proto/generated/cpp \
        --plugin=protoc-gen-grpc=`which grpc_cpp_plugin` \
        /tmp/proto_export/mcp/v1/*.proto /tmp/proto_export/google/api/*.proto /tmp/proto_export/todo/v1/*.proto /tmp/proto_export/counter/v1/*.proto

# Build C++ example with Bazel
build-cpp-bazel:
    cd examples/cpp && bazel build //...

# Build C++ example with Make
build-cpp:
    cd examples/cpp && make

# Rebuild the plugin and regenerate all example proto code.
#
# buf resolves `local: protoc-gen-mcp` off PATH, where a released build — the
# Homebrew tap installs one — shadows the one just built and silently generates
# against the old templates. Every recipe that generates therefore puts ./bin
# first, so what runs is always what this working tree compiles.
generate: proto-gen-go build
    cd examples && PATH="{{justfile_directory()}}/bin:$PATH" buf generate
    # generated Go lives in the examples module, so it is formatted from there
    cd examples && go fmt ./proto/generated/go/...
    go fmt ./protoc-gen-mcp/...
    just generate-cpp
    just generate-mime

# Regenerate the examples/mime gallery for Go and Rust.
#
# Separate from `generate` because the gallery resolves the MCP annotations from
# protobuf/ rather than the published module, so it cannot share a buf image
# with the other examples: both schemas claim extension numbers 51000-51006.
generate-mime: build
    PATH="{{justfile_directory()}}/bin:$PATH" buf generate

# Validate the gallery in both languages.
check-mime: generate-mime
    cd examples/mime && go test ./...
    cd examples/mime/rust && cargo test

# Run all checks (fmt, vet, lint, test, build)
check: fmt-check vet lint test build
# Quick check (vet + test + build, no lint)
check-quick: vet test build

# Remove build artifacts
clean:
    rm -rf ./bin ./coverage.out
    rm -rf ./dist


# Push proto module to buf.build/the-protobuf-project/mcp
buf-push: check-feature-number
    cd protobuf && buf push

# Push proto module with a specific label (e.g. a release tag)
buf-push-label label: check-feature-number
    cd protobuf && buf push --label {{label}}

# Dry-run publish Rust proto library to crates.io
publish-crates-dry:
    cd protobuf/rust && cargo publish --dry-run

# Publish Rust proto library to crates.io
publish-crates:
    cd protobuf/rust && cargo publish

# Fail while (mcp.v1.codegen) still uses the placeholder extension number 9995,
# the same check as the verify job in .github/workflows/release.yaml.
check-feature-number:
    @if grep -nE '^[[:space:]]*McpFeatures[[:space:]]+codegen[[:space:]]*=[[:space:]]*9995[[:space:]]*;' protobuf/mcp/v1/features.proto; then \
        echo "error: (mcp.v1.codegen) still uses the placeholder extension number 9995; register a number before releasing" >&2; \
        exit 1; \
    fi

# Create release archives for all platforms and push protos to BSR
release version: check-feature-number clean (build-all version)
    mkdir -p dist
    cd bin && for f in {{bin}}-*; do \
        if echo "$f" | grep -q windows; then \
            zip ../dist/"$f".zip "$f"; \
        else \
            tar czf ../dist/"$f".tar.gz "$f"; \
        fi \
    done
    @echo "Release archives in ./dist/"
    @ls -lh dist/
    @echo ""
    @echo "Pushing proto module to BSR with label {{version}} ..."
    cd protobuf && buf push --label {{version}}
    @echo "Done. Proto published as buf.build/the-protobuf-project/mcp:{{version}}"
