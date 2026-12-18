# protoc-gen-mcp

A plugin for [kiln](https://github.com/the-protobuf-project/kiln) that turns
gRPC services into [MCP](https://modelcontextprotocol.io) servers: one tool
per RPC, with JSON Schemas from the messages, plus prompts, resources and
apps from the `mcp.v1` options. It writes Go, Rust or C++.

It is an ordinary `protoc` plugin, so kiln, `protoc` and `buf generate` all
run it:

```console
$ kiln --emit=mcp=gen -C mcp.lang=go api/
$ protoc --mcp_out=gen --mcp_opt=lang=go api.proto
```

It reads kiln's API graph and facts. kiln sends them with the request. Under
`protoc` and `buf` the plugin runs kiln to get them, so **kiln must be
installed** there, or `KILN` must name it.

### Under protoc and buf

There each run of the plugin runs kiln once more, on the request's files: it
compiles and lints them again to make the graph and the facts, which takes
tens of milliseconds even for a small API, and `buf generate` with
`strategy: directory` runs the plugin once for each directory.
`kiln --emit=mcp=gen` compiles once and sends the graph with the request, so
it has no such cost.

The plugin keeps what kiln made in a cache, `kiln/plugin-context` in the
user's cache directory (`~/.cache` or `~/Library/Caches`), under the
request's files, the kiln program and `kiln.yaml`, so a run on the same files
does not run kiln again. The cache holds at most 256 MiB; the entries used
longest ago go first. `KILN_PLUGIN_CACHE=off` turns it off, and
`KILN_PLUGIN_CACHE=DIR` keeps it in DIR.

## Parameters

| Parameter | Values | Default |
| --- | --- | --- |
| `lang` | `go`, `rust`, `cpp`, `all` | `go` |
| `tools` | `all`, `annotated` (only RPCs with `(mcp.v1.tool)`) | `all` |
| `output_schema` | `true`, `false` | `true` |
| `short_descriptions` | `true`, `false`: the first sentence of nested fields | `false` |
| `max_enum_values` | a number: enums with more values become a pattern | `0`, no limit |
| `package_suffix` | a Go identifier: the generated Go goes to a sub-package | none |
| `rust_license` | an SPDX expression for the generated C++ bridge's Cargo.toml | none |
| `paths`, `module`, `M` | as `protoc-gen-go` has them | |

## Editions features

`mcp/v1/features.proto` declares `(mcp.v1.codegen)`, a feature set
extension. A file, service, method, message, field or enum can set what its
`feature_support` allows, and a feature set overrides the parameter:

```proto
edition = "2023";
import "mcp/v1/features.proto";
option features.(mcp.v1.codegen) = {tool_selection: TOOL_SELECTION_ANNOTATED};
```

| Feature | Levels | Parameter it overrides |
| --- | --- | --- |
| `tool_selection` | file, service | `tools` |
| `output_schema` | file, service, method | `output_schema` |
| `description_style` | file, message, field | `short_descriptions` |
| `enum_listing` | file, enum | `max_enum_values` |

Every edition defaults each feature to `UNSPECIFIED`, which leaves the
parameter in force. The plugin reads proto2, proto3 and editions 2023 and
2024, and resolves the standard features (`field_presence`, `enum_type`,
`repeated_field_encoding`, `message_encoding` and the rest) from the
edition defaults: a `LEGACY_REQUIRED` field is required in the schema.

The extension number, 9995, is not registered with protobuf yet, so these
features are not released.

## Layout

```text
main.go              the entry point and the header of the generated files
generate.go          checks the parameters and the graph, then runs a language
params.go            the parameters
features.go          resolves the standard and the mcp.v1 features (types: protobuf/mcppbv1)
model.go, tools.go   the graph, the services and the tools
options*.go          the mcp.v1 options
schema*.go           the JSON Schemas
golang.go rust.go cpp.go  the three languages
render.go templates/ the layout of the generated files
defaults.go, defaults.binpb  the features' edition defaults, from features.proto (go generate)
testdata/NAME/       a case: proto/ the protos, params, golden/ the output
testdata/_errors/    protos of the runs that must fail (errors_test.go)
```

## Testing

```console
$ kiln plugin test            # build, run each case, compare with golden/
$ kiln plugin test --update   # rewrite golden/ from the output
$ go test ./...               # the cases, the errors, and the features under kiln and protoc
```

`kiln plugin test` also runs each case twice and fails when the two runs
differ, and runs it as `protoc` would, where the plugin runs kiln itself, and
fails when that output differs. Under `protoc` the graph has no spans, the
facts have no `at`, and files that are only imported have no comments, so the
output must not depend on them.

See [the plugin contract](https://github.com/the-protobuf-project/kiln/blob/main/docs/plugins.md).
