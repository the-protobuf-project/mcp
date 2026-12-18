<!-- markdownlint-disable MD041 -->
<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/mcp/icon-dark.svg">
    <img src="docs/assets/mcp/icon-light.svg" alt="The Model Context Protocol logo" width="80" height="80">
  </picture>
  <br>
  <sub>for the <a href="https://modelcontextprotocol.io/">Model Context Protocol</a></sub>
</p>

<h1 align="center">mcp</h1>

<p align="center">
  Generates Model Context Protocol (MCP) servers from your <code>.proto</code> files, in Go, Rust and C++.<br>
  The schema that describes your gRPC API also describes it to AI agents.
</p>

<p align="center">
  <a href="https://github.com/the-protobuf-project/mcp/actions/workflows/ci.yaml"><img src="https://github.com/the-protobuf-project/mcp/actions/workflows/ci.yaml/badge.svg" alt="CI"></a>
  <a href="https://github.com/the-protobuf-project/mcp/actions/workflows/release.yaml"><img src="https://github.com/the-protobuf-project/mcp/actions/workflows/release.yaml/badge.svg" alt="Release"></a>
  <a href="https://pkg.go.dev/github.com/the-protobuf-project/mcp/v2"><img src="https://pkg.go.dev/badge/github.com/the-protobuf-project/mcp/v2.svg" alt="Go Reference"></a>
  <a href="https://modelcontextprotocol.io/specification"><img src="https://img.shields.io/badge/MCP%20spec-2026--07--28-6E56CF" alt="MCP spec 2026-07-28"></a>
  <a href="https://buf.build/the-protobuf-project/mcp"><img src="https://img.shields.io/badge/BSR-the--protobuf--project%2Fmcp-blue" alt="Buf Schema Registry"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-Apache%202.0-blue.svg" alt="License: Apache 2.0"></a>
  <img src="https://img.shields.io/badge/Go-1.27%2B-00ADD8?logo=go&logoColor=white" alt="Go 1.27+">
  <img src="https://img.shields.io/badge/Rust-1.93%2B-000000?logo=rust&logoColor=white" alt="Rust 1.93+">
  <img src="https://img.shields.io/badge/C%2B%2B-17-00599C?logo=cplusplus&logoColor=white" alt="C++17">
</p>

> **Status: v2.0.1 is prepared and not yet released.** The Go, Rust and C++
> outputs, the `mcp.v1` options and the Bazel module are tested on this branch.
> The release waits for one thing: the editions features in
> [`protobuf/mcp/v1/features.proto`](protobuf/mcp/v1/features.proto) use the
> provisional extension number 9995, and the release workflow refuses to run
> until a registered number replaces it. Until the `v2.0.1` tag exists, the
> `@v2.0.1`, Homebrew and `tpp_mcp` commands below do not resolve; build from a
> checkout instead. The latest release is v1.10.0 (module
> `github.com/the-protobuf-project/mcp`, plugin in `plugin/`), which this README
> no longer describes.

mcp is part of [The Protobuf Project](https://github.com/the-protobuf-project),
in the Agents pillar. You annotate your gRPC services with `mcp.v1` options,
and its plugin, `protoc-gen-mcp`, generates a Model Context Protocol server for
each service: no hand-written glue, and no second schema to keep in sync. The
plugin is a [kiln](https://github.com/the-protobuf-project/kiln) plugin: kiln
compiles the protos once into an API graph with typed facts, and the plugin
reads that graph. The Go runtime that the generated Go code links against
lives in [runtime-go](https://github.com/the-protobuf-project/runtime-go).

<p align="center">
  <img src="docs/assets/pipeline.svg" alt="A .proto with mcp.v1 options goes through kiln or protoc into protoc-gen-mcp, which writes Go, Rust and C++ MCP servers for MCP clients." width="900">
</p>

A `.proto` file with `mcp.v1` options and features goes in. Either kiln
(`kiln --emit=mcp`) or `protoc` and `buf generate` run `protoc-gen-mcp`, which
reads kiln's API graph (IR) and facts. Under `protoc` and `buf` the plugin runs
kiln itself to get them. Out come MCP servers: `*.pb.mcp.go` for Go,
`*.mcp.rs` for Rust, and `*.mcp.h` and `*.mcp.cc` with a Rust bridge for C++.
Any MCP client (an agent, the MCP Inspector, an IDE) can then call them.

## Contents

- [Why](#why)
- [Install](#install)
- [Quick start](#quick-start)
- [How it works](#how-it-works)
- [Features](#features)
- [MCP annotations](#mcp-annotations)
- [Editions features](#editions-features)
- [Plugin options](#plugin-options)
- [Generated code](#generated-code)
- [Transport configuration](#transport-configuration)
- [Examples](#examples)
- [Testing with MCP Inspector](#testing-with-mcp-inspector)
- [Repository layout](#repository-layout)
- [Status](#status)
- [License](#license)

## Why

| Today | With mcp |
| --- | --- |
| An MCP server is written by hand next to the gRPC service it wraps. | The server is generated from the service you already have, and delegates to your implementation: in-process, or forwarded to a remote gRPC server. |
| Each tool's input schema is a second copy of a message, kept in sync by hand. | Each tool's JSON Schema comes from the request message, its `buf.validate` rules and `google.api.field_behavior`. |
| Prompts, resources and confirmation dialogs live in server code. | They are declared in the proto: `(mcp.v1.prompt)`, `google.api.resource`, `(mcp.v1.elicitation)`. |
| Each language needs its own server. | One proto gives Go, Rust and C++ servers with the same tools, which [`examples/conformance`](examples/conformance) checks with a real MCP client. |

The definitions you already maintain become:

| MCP concept | What it is for agents | Comes from |
| --- | --- | --- |
| Tools | Functions an agent can call | Each unary RPC, or only those marked `(mcp.v1.tool)` |
| Prompts | Structured interaction templates | `(mcp.v1.prompt)` |
| Resources | Context and data to read | `google.api.resource`, or `(mcp.v1.service).resources` |
| Elicitation | Input asked of the user before a call | `(mcp.v1.elicitation)` |
| Progress | Updates from long-running calls | Server streaming with `mcp.v1.McpProgress` |

The generated server implements the
[MCP specification](https://modelcontextprotocol.io/specification) at protocol
version `2026-07-28`. It builds on the official MCP SDKs: Go `go-sdk` v1.7 or
newer, and Rust `rmcp` 3.1 or newer, which also backs the C++ bridge.

## Install

### The plugin

| Channel | How |
| --- | --- |
| Go | `go install github.com/the-protobuf-project/mcp/v2/protoc-gen-mcp@v2.0.1` |
| Homebrew | `brew install the-protobuf-project/tap/protoc-gen-mcp` (a cask) |
| Binaries | Linux, macOS and Windows archives on [GitHub Releases](https://github.com/the-protobuf-project/mcp/releases) |
| Bazel | `bazel_dep(name = "tpp_mcp", version = "2.0.1")`, then `@tpp_mcp//protoc-gen-mcp` |
| From a checkout | `go install ./protoc-gen-mcp` or `just install` |

Every channel carries the same version. `go install` gives a binary named
`protoc-gen-mcp`:

```console
$ go install ./protoc-gen-mcp
$ protoc-gen-mcp --version
protoc-gen-mcp v2.0.1
```

The Bazel module `tpp_mcp` gives these targets:

| Label | What it is |
| --- | --- |
| `@tpp_mcp//protoc-gen-mcp` | The plugin (`go_binary`) |
| `@tpp_mcp//protobuf/mcp/v1:mcppbv1_proto` | The `mcp.v1` options and features (`proto_library`) |
| `@tpp_mcp//protobuf/mcp/v1:mcppbv1_go_proto` | Their Go code, package `mcppbv1` |
| `@tpp_mcp//protobuf/mcp/v1:mcppbv1_descriptor_set` | Their descriptor set |

[`e2e/`](e2e) is a Bazel module that uses `tpp_mcp` the way a consumer would.

### kiln

`protoc-gen-mcp` reads kiln's API graph and facts, so it needs
[kiln](https://github.com/the-protobuf-project/kiln). It is tested with kiln
0.2.0.

| How you run it | Where the graph and facts come from | kiln must be installed |
| --- | --- | --- |
| `kiln --emit=mcp=gen -C mcp.lang=go api/` | kiln sends them with the request | It is the runner |
| `protoc --mcp_out=gen`, `buf generate` | The plugin runs kiln, found as `KILN` or on `PATH` | Yes |

Under `protoc` and `buf` the plugin caches what kiln made, keyed by the
request's files, the kiln program and `kiln.yaml`, so a run on the same files
does not run kiln again. `KILN_PLUGIN_CACHE=off` turns the cache off, and
`KILN_PLUGIN_CACHE=DIR` keeps it in `DIR`. See
[protoc-gen-mcp/README.md](protoc-gen-mcp/README.md) for the details.

### The mcp.v1 types

Generated code imports the `mcp.v1` types, as it would
`googleapis-common-protos` for Google API types.

| Language | Where the types come from |
| --- | --- |
| Go | The package [`protobuf/mcppbv1`](protobuf/mcppbv1) in this repository: `go get github.com/the-protobuf-project/mcp/v2/protobuf/mcppbv1` |
| Bazel | `@tpp_mcp//protobuf/mcp/v1:mcppbv1_go_proto` |
| Other languages | The published Buf module [`buf.build/the-protobuf-project/mcp`](https://buf.build/the-protobuf-project/mcp): add it as a dependency and generate the types in your own build (see [Quick start](#quick-start)) |

`mcppbv1` is protoc-gen-go output of every file in
[`protobuf/mcp/v1`](protobuf/mcp/v1), `features.proto` included, and the
`go_package` of each of them. **Do not use the Buf SDK Go package**
(`buf.build/gen/go/the-protobuf-project/mcp/protocolbuffers/go/mcp/v1`). It
registers the same files with protobuf-go, so a binary that links it next to
`mcppbv1` panics at start. `protobuf/mcppbv1/link_test.go` fails if any binary
in this repository links both. With buf managed mode, set the module's
`go_package` to `mcppbv1` (shown in the Quick start); with `protoc`, pass one
`--go_opt=Mmcp/v1/<file>.proto=github.com/the-protobuf-project/mcp/v2/protobuf/mcppbv1;mcppbv1`
per imported file. [protobuf/README.md](protobuf/README.md#go) explains why.

## Quick start

### 1. Add the proto dependency

```yaml
# buf.yaml
version: v2
deps:
  - buf.build/googleapis/googleapis
  - buf.build/the-protobuf-project/mcp
```

```bash
buf dep update
```

### 2. Annotate your proto

```protobuf
syntax = "proto3";
package todo.v1;

import "mcp/v1/annotations.proto";

service TodoService {
  option (mcp.v1.service) = {
    app: {
      display_name: "Todo App"
      version: "1.0.0"
      description: "A simple todo management application"
    }
  };

  rpc CreateTodo(CreateTodoRequest) returns (Todo) {
    option (mcp.v1.tool) = {
      description: "Creates a new todo item."
    };
    option (mcp.v1.elicitation) = {
      message: "Please confirm the todo details before creating."
      schema: "todo.v1.CreateTodoConfirmation"
    };
  }

  rpc GetTodo(GetTodoRequest) returns (Todo) {
    option (mcp.v1.tool) = {
      description: "Retrieves a todo by resource name."
    };
    option (mcp.v1.prompt) = {
      id: "summarize_todos"
      description: "Summarize all pending todo items for a user"
      schema: "todo.v1.SummarizeTodosArgs"
    };
  }
}

// Enum with descriptions for MCP tool schema
enum Priority {
  option (mcp.v1.enum) = { description: "Priority level for a todo item." };

  PRIORITY_UNSPECIFIED = 0 [(mcp.v1.enum_value) = { description: "Unspecified; use default priority." }];
  PRIORITY_LOW = 1 [(mcp.v1.enum_value) = { description: "Low priority; can be done when convenient." }];
  PRIORITY_MEDIUM = 2 [(mcp.v1.enum_value) = { description: "Normal priority; default for most todos." }];
  PRIORITY_HIGH = 3 [(mcp.v1.enum_value) = { description: "High priority; should be done soon." }];
  PRIORITY_URGENT = 4 [(mcp.v1.enum_value) = { description: "Urgent; do first." }];
}
```

### 3. Generate code

With buf. The `managed` block points the Go code at `mcppbv1`, as
[`examples/buf.gen.yaml`](examples/buf.gen.yaml) does:

```yaml
# buf.gen.yaml
version: v2
managed:
  enabled: true
  override:
    - file_option: go_package
      module: buf.build/the-protobuf-project/mcp
      value: github.com/the-protobuf-project/mcp/v2/protobuf/mcppbv1;mcppbv1
plugins:
  # --- Go ---
  - local: protoc-gen-go
    out: generated/go
    opt: [module=example/generated/go]
  - local: protoc-gen-mcp
    out: generated/go
    opt: [lang=go, module=example/generated/go]

  # --- Rust ---
  - remote: buf.build/community/neoeinstein-prost
    out: generated/rust
  - local: protoc-gen-mcp
    out: generated/rust
    opt: [lang=rust, paths=source_relative]

  # --- C++ (Rust bridge + C++ gRPC client) ---
  - local: protoc-gen-mcp
    out: generated/cpp
    opt: [lang=cpp, paths=source_relative]
```

```bash
buf generate
```

Or with kiln, which compiles once and passes the graph to the plugin. Name
the directory that holds `mcp/v1/*.proto` with `-I`, as you would for `protoc`:

```bash
kiln -I . -I path/to/mcp-protos --emit=mcp=generated/go -C mcp.lang=go todo
```

### 4. Run with MCP Inspector

```bash
# Go
cd examples/go/stdio && go run .
npx @modelcontextprotocol/inspector -- go run .

# Rust
cd examples/rust && cargo build --bin stdio
npx @modelcontextprotocol/inspector -- ./target/debug/stdio

# C++
cd examples/cpp && make
MCP_TRANSPORT=stdio npx @modelcontextprotocol/inspector -- ./server
```

## How it works

<p align="center">
  <img src="docs/assets/calls.svg" alt="An MCP client lists and calls tools on the generated server, which may ask the user to confirm, then calls your service and returns its result." width="900">
</p>

| Step | From | To | What happens |
| --- | --- | --- | --- |
| 1 | MCP client | MCP server | `tools/list` |
| 2 | MCP server | MCP client | Each tool's name, description and `inputSchema` |
| 3 | MCP client | MCP server | `tools/call` with the tool's name and arguments |
| 4 | MCP server | MCP client | `elicitation/create`, only when the RPC has `(mcp.v1.elicitation)` |
| 5 | MCP client | MCP server | The user's answer |
| 6 | MCP server | gRPC service | The RPC, with the request built from the arguments |
| 7 | gRPC service | MCP server | The response |
| 8 | MCP server | MCP client | The tool result, as JSON |

The MCP server is the generated code; the gRPC service is your
implementation, in the same process or behind a gRPC connection. To get there:

1. **Annotate** your `.proto` services with MCP options (tools, prompts, resources, elicitation).
2. **Generate** MCP server code with `protoc-gen-mcp`, under `buf generate`, `protoc` or kiln.
3. **Implement** your gRPC service logic as usual.
4. **Serve**: the generated code starts an MCP server on the transports you choose.
5. **Connect**: MCP clients (Claude Desktop, MCP Inspector, your own agents) discover and call your tools.

Inside the plugin, resources, fields and methods come from kiln's API graph
(`kiln.ir.v1`), and the method class, read-only, required and reference
answers come from kiln's facts (`kiln.facts.v1`), so the plugin does not derive
them again. The [kiln plugin contract](https://github.com/the-protobuf-project/kiln/blob/main/docs/plugins.md)
describes both.

## Features

| Feature | What it does |
| --- | --- |
| Multi-language | Generates MCP server code for Go, Rust and C++ from one `.proto` file |
| Editions | Accepts `proto2`, `proto3` and editions `2023` and `2024`, and generates from each element's resolved features, not from the syntax keyword |
| Codegen features | `features.(mcp.v1.codegen)` sets tool selection, output schemas, description length and enum listing per file, service, method, message, field or enum ([Editions features](#editions-features)) |
| Tools | Every unary RPC becomes an MCP tool with a JSON Schema derived from its request message, or only the annotated ones with `tools=annotated` |
| Prompts | Attaches prompt templates to RPCs, with schema-validated arguments, through `(mcp.v1.prompt)` |
| Field descriptions | `(mcp.v1.field) = { description: "..." }` on a message field becomes its schema description |
| Enum descriptions | `(mcp.v1.enum)` and `(mcp.v1.enum_value)` give enum-level and per-value descriptions in the schema |
| Progress | gRPC server streaming with `mcp.v1.McpProgress` becomes MCP progress notifications on long-running tools |
| Resources | MCP resources are detected from `google.api.resource` annotations |
| Elicitation | Generates confirmation dialogs before a tool runs, through `(mcp.v1.elicitation)` |
| Transports | stdio, SSE and streamable-http, several at once in one process |
| gRPC forwarding | Forwards MCP tool calls to a remote gRPC server instead of an in-process implementation (Go) |
| Published protos | The MCP annotations are on the BSR as [`buf.build/the-protobuf-project/mcp`](https://buf.build/the-protobuf-project/mcp) |

| Language | Generated files | Example |
| --- | --- | --- |
| Go | `*_service.pb.mcp.go` and one `mcp_shared.pb.mcp.go` per package | [`examples/go`](examples/go) |
| Rust | `*_service.mcp.rs` | [`examples/rust`](examples/rust) |
| C++ | `*_service.mcp.h` and `*_service.mcp.cc`, and a Rust bridge crate in `rust/` | [`examples/cpp`](examples/cpp) |

## MCP annotations

All annotations are imported from `mcp/v1/annotations.proto` (in [`protobuf/mcp/v1`](protobuf/mcp/v1), and on the [BSR](https://buf.build/the-protobuf-project/mcp)). [protobuf/README.md](protobuf/README.md) lists every file and message.

### Service-level: `mcp.v1.service`

Defines app metadata for the MCP server:

```protobuf
option (mcp.v1.service) = {
  app: { display_name: "My App" version: "1.0.0" description: "..." }
};
```

### Tool: `mcp.v1.tool`

Override auto-generated tool name or description:

```protobuf
rpc CreateItem(CreateItemRequest) returns (Item) {
  option (mcp.v1.tool) = {
    id: "custom_tool_name"
    description: "Custom description for LLMs."
  };
}
```

#### Exposing only some RPCs

By default every eligible RPC becomes a tool. To publish a subset of a service,
pass the `tools=annotated` [plugin option](#plugin-options) and mark the RPCs you
want with `(mcp.v1.tool)`. Only the tool option marks an RPC: `(mcp.v1.prompt)`
and `(mcp.v1.elicitation)` on an unmarked RPC are generated with nothing. The
shortest marker is an empty tool option:

```protobuf
service TodoService {
  rpc GetTodo(GetTodoRequest) returns (Todo) {
    option (mcp.v1.tool) = {};   // exposed
  }
  rpc PurgeAll(PurgeRequest) returns (google.protobuf.Empty);   // not exposed
}
```

```yaml
# buf.gen.yaml
- local: protoc-gen-mcp
  out: generated/go
  opt: [lang=go, tools=annotated]
```

```bash
# protoc
protoc -I . -I path/to/mcp-protos --mcp_out=. --mcp_opt=lang=go,tools=annotated svc.proto
```

The selection is the same for Go, Rust and C++. An unmarked RPC generates no
tool, no prompt or elicitation, and no resource detected from its response's
`google.api.resource`; resources declared on the service are unaffected. A
marked RPC that cannot be a tool (client-streaming, a server stream without
`McpProgress`, or any server stream in C++) fails generation rather than being
dropped. A service with no marked RPC generates no tools.

### Prompt: `mcp.v1.prompt`

Attach a prompt template to an RPC. The `schema` references a proto message whose fields become prompt arguments:

```protobuf
rpc GetItem(GetItemRequest) returns (Item) {
  option (mcp.v1.prompt) = {
    id: "summarize_items"
    description: "Summarize all items"
    schema: "mypackage.SummarizeItemsArgs"
  };
}
```

### Elicitation: `mcp.v1.elicitation`

Request user input before executing a tool. In **form mode**, `schema` is the
fully-qualified name of a proto message whose fields become the form:

```protobuf
rpc DeleteItem(DeleteItemRequest) returns (google.protobuf.Empty) {
  option (mcp.v1.elicitation) = {
    message: "Are you sure you want to delete this item?"
    schema: "mypackage.DeleteConfirmation"
    required: true            // optional: abort the call if the user declines
  };
}
```

In **URL mode**, the user is sent to an external URL instead of a form:

```protobuf
rpc Authenticate(AuthRequest) returns (AuthResponse) {
  option (mcp.v1.elicitation) = {
    mode: MCP_ELICITATION_MODE_URL
    message: "Complete authentication via the link below."
    url: "https://example.com/auth"
    elicitation_id: "auth-session-abc"
  };
}
```

When `mode` is unset it is inferred: form if `schema` is set, URL if `url` is set.

Elicitation is supported in Go and Rust. If the client does not support elicitation, the tool proceeds without confirmation, unless `required` is set. The C++ generator does not emit elicitation handlers.

### Field: `mcp.v1.field`

Add JSON Schema metadata to a message field for the MCP tool inputSchema:

```protobuf
message User {
  string name = 1 [
    (google.api.field_behavior) = IDENTIFIER,
    (mcp.v1.field) = {
      description: "The resource name of the user. You can parse the user id from the resource name."
      examples: "users/alice"
      examples: "users/bob"
      format: MCP_FIELD_FORMAT_URI  // optional: override the JSON Schema format
      deprecated: false             // optional: mark field as deprecated
    }
  ];
}
```

| Field | What it sets |
| --- | --- |
| `description` | A human-readable description (recommended for LLMs) |
| `examples` | Example values to guide LLMs (repeated) |
| `deprecated` | Marks the field as deprecated in the schema |
| `format` | Overrides the JSON Schema format (for example `uri`, `email`, `uuid`) |

### Enum: `mcp.v1.enum` and `mcp.v1.enum_value`

Add descriptions to enum types and individual enum values for the MCP tool inputSchema:

```protobuf
enum Priority {
  option (mcp.v1.enum) = { description: "Priority level for a todo item." };

  PRIORITY_UNSPECIFIED = 0 [(mcp.v1.enum_value) = { description: "Unspecified; use default priority." }];
  PRIORITY_LOW = 1 [(mcp.v1.enum_value) = { description: "Low priority; can be done when convenient." }];
  PRIORITY_MEDIUM = 2 [(mcp.v1.enum_value) = { description: "Normal priority; default for most todos." }];
  PRIORITY_HIGH = 3 [(mcp.v1.enum_value) = { description: "High priority; should be done soon." }];
  PRIORITY_URGENT = 4 [(mcp.v1.enum_value) = { description: "Urgent; do first." }];
}
```

The schema includes:

| Keyword | What it holds |
| --- | --- |
| `description` | The enum-level and per-value descriptions, combined |
| `enumDescriptions` | A map from value name to description, for structured access |

For enum fields, enum descriptions take precedence over `(mcp.v1.field)` description when both are present.

### Progress (server streaming)

For long-running operations, use gRPC server streaming with `mcp.v1.McpProgress` to send progress notifications to MCP clients. Define a stream response with a oneof:

```protobuf
import "mcp/v1/progress.proto";

message CreateTodoStreamChunk {
  oneof payload {
    mcp.v1.McpProgress progress = 1;
    Todo result = 2;
  }
}

rpc CreateTodo(CreateTodoRequest) returns (stream CreateTodoStreamChunk);
```

The plugin auto-generates tool handlers that send MCP `notifications/progress` for each progress chunk and return the final result. Progress is supported when using `ForwardTo*MCPClient` (gRPC forwarding). Clients request progress by including `progressToken` in `params._meta`.

**Progress and timeouts**: Long-running requests that send progress must not time out. The generated HTTP server uses `ReadTimeout: 0` and `WriteTimeout: 0` by default so streaming progress is never interrupted. If you set `WriteTimeout` in `MCPServerConfig`, use `0` or a very high value for progress-enabled tools. MCP clients (e.g. Inspector) may have their own timeout; enable timeout reset on progress when available (`MCP_REQUEST_TIMEOUT_RESET_ON_PROGRESS`). If you see **"MCP error -32001: Maximum total timeout exceeded"**, the client has a hard cap on total request time (Inspector default: 60s). Increase it, e.g. `MCP_REQUEST_MAX_TOTAL_TIMEOUT=300000` (5 min, in ms).

### Resources

Resources are auto-detected from `google.api.resource` annotations on proto
messages, with no additional MCP annotation. They can also be declared
explicitly on the service via `mcp.v1.service.resources`:

```protobuf
service TodoService {
  option (mcp.v1.service) = {
    resources: [
      {
        pattern: "todo://users/{user}/todos/{todo}"
        id: "Todo"
        title: "Todo item"
        description: "A single todo item belonging to a user."
        mime_type: "application/json"
        annotations: { audience: [MCP_ROLE_USER, MCP_ROLE_ASSISTANT] priority: 0.8 }
      }
    ]
  };
}
```

Set `uri` for a fixed resource, or `pattern` for a URI template. The two are a
oneof, so exactly one applies.

### Media types

`mime_type` is the field that tells an MCP client how to present a resource.
The same bytes are prose, a table, an image, or a download depending only on it:

```protobuf
resources: [
  {uri: "gallery://docs/overview.md"   id: "overview"  mime_type: "text/markdown"},
  {uri: "gallery://docs/report.html"   id: "report"    mime_type: "text/html"},
  {uri: "gallery://data/downloads.csv" id: "downloads" mime_type: "text/csv"},
  {uri: "gallery://images/logo.png"    id: "logo"      mime_type: "image/png"},
  {uri: "gallery://docs/spec.pdf"      id: "spec"      mime_type: "application/pdf"}
]
```

It is a **free-form IANA media type string, not an enum**. The registry is
open-ended and grows without this schema changing, per
[AIP-143](https://google.aip.dev/143). Any registered type works, including ones
nothing here enumerates.

The value also decides how a read returns content: `text/*` and
`application/json` come back as text, everything else as base64-encoded bytes.

[`examples/mime`](examples/mime) is a runnable gallery serving one asset per
media type, alongside the MCP App UI resource, resource icons with light/dark
themes, and audience/priority annotations.

## Editions features

Settings that change how code is generated, and not what the API is, are
editions features. [`mcp/v1/features.proto`](protobuf/mcp/v1/features.proto)
extends `google.protobuf.FeatureSet` with `(mcp.v1.codegen)`, the way
`protoc-gen-go` defines `pb.go`. Set a feature on a file, or on any element
it targets; nested elements inherit it. A value set in the proto wins over the
plugin parameter it replaces.

```protobuf
edition = "2023";

package shop.v1;

import "mcp/v1/annotations.proto";
import "mcp/v1/features.proto";

option features.(mcp.v1.codegen).tool_selection = TOOL_SELECTION_ANNOTATED;

service ShopService {
  rpc GetItem(GetItemRequest) returns (Item) {
    option (mcp.v1.tool) = {};
    option features.(mcp.v1.codegen).output_schema = OUTPUT_SCHEMA_OMITTED;
  }

  // Not marked with (mcp.v1.tool), so not a tool.
  rpc PurgeItems(PurgeItemsRequest) returns (PurgeItemsResponse);
}
```

Here `GetItem` is the only tool, and it declares no `outputSchema`; kiln and
`protoc` generate the same code from it.

| Feature | Targets | Values | Replaces the parameter |
| --- | --- | --- | --- |
| `tool_selection` | file, service | `TOOL_SELECTION_ALL`, `TOOL_SELECTION_ANNOTATED` | `tools` |
| `output_schema` | file, service, method | `OUTPUT_SCHEMA_DECLARED`, `OUTPUT_SCHEMA_OMITTED` | `output_schema` |
| `description_style` | file, message, field | `DESCRIPTION_STYLE_FULL`, `DESCRIPTION_STYLE_FIRST_SENTENCE` | `short_descriptions` |
| `enum_listing` | file, enum | `ENUM_LISTING_FULL`, `ENUM_LISTING_PATTERN` | `max_enum_values` (the threshold itself stays a parameter) |

- Every edition defaults each feature to `UNSPECIFIED`, which leaves the
  parameter in force. A file that sets no feature generates what it did before
  features existed.
- Features exist only in edition files. A `proto2` or `proto3` file cannot set
  them and gets the defaults.
- Only bool and enum features are possible, so `max_enum_values`,
  `package_suffix` and `rust_license` stay plugin parameters.
- The plugin also resolves the standard features of every element
  (`field_presence`, `enum_type`, `repeated_field_encoding`, `utf8_validation`,
  `message_encoding`, `json_format`, and edition 2024's `enforce_naming_style`
  and symbol visibility) and generates from the resolved value. A
  `LEGACY_REQUIRED` field, for example, is required in the schema.
- The cases that prove each feature are `protoc-gen-mcp/testdata/feat_*` and
  `std_*`. With Bazel, other modules use the features through
  `@tpp_mcp//protobuf/mcp/v1:mcppbv1_proto`.
- The extension number, 9995, is provisional until it is registered with
  protobuf. It is kept in one place, and the release waits for the change.

## Plugin options

| Option           | Values                        | Description                                              |
|------------------|-------------------------------|----------------------------------------------------------|
| `lang`           | `go` (default), `rust`, `cpp`, `all` | Target language for generated code; `all` writes all three |
| `module`         | Go module path                | Go module prefix for output path resolution              |
| `package_suffix` | any string (Go only)          | Sub-package suffix for generated `.pb.mcp.go` files      |
| `paths`          | `source_relative`             | Place output relative to the proto source (Rust)         |
| `M`              | `Mfile.proto=import/path`     | Go import path of a proto file, as `protoc-gen-go` reads it |
| `tools`          | `all` (default), `annotated`  | Which RPCs become tools: every eligible RPC, or only those with `(mcp.v1.tool)` |
| `max_enum_values` | integer, default `0` (all)   | Enums with more values become a pattern on their common prefix, with examples |
| `short_descriptions` | `true`, default `false`   | Below the request and the messages it holds, a field description keeps its first sentence |
| `output_schema`  | `false`, default `true`       | Declare each tool's `outputSchema` (optional in MCP)     |
| `rust_license`   | SPDX expression, default unset | `license` of the generated Rust crate's `Cargo.toml` (C++ target's `rust/` bridge) |

A tool's schema writes a message or enum used by several fields once, under
its `$defs`, and refers to it from each (`$ref`); a message on a cycle is a
`$ref` to itself. The last three options trade completeness for size, for
vocabularies with large code lists and long documentation: an agent reads
every tool's schema into its context. The server validates every request in
full whatever the schema states.

`rust_license` applies only where the plugin writes a crate manifest: the C++
target's `rust/Cargo.toml` (`lang=cpp` or `all`). The Go and Rust targets emit
source files only, so it changes nothing there. Unset, the `[package]` table
has no `license` field, since generated code belongs to you and the plugin does
not choose its license. Any SPDX expression is accepted (`MIT OR Apache-2.0`),
but not quotes, backslashes or newlines, and, as with every plugin option, not
commas. cargo checks the expression itself when the crate is published.

## Generated code

For each proto service, the plugin generates:

| Feature             | Go                                                  | Rust                              | C++                              |
| ------------------- | --------------------------------------------------- | --------------------------------- | -------------------------------- |
| **Tools** (per RPC) | `s.AddTool(...)`                                    | `ServerHandler::call_tool()`      | `TodoServiceMcpImpl` (cxx FFI)   |
| **Prompts**         | `s.AddPrompt(...)`                                  | `ServerHandler::get_prompt()`     | Not generated                    |
| **Resources**       | `s.AddResource(...)` / `s.AddResourceTemplate(...)` | `ServerHandler::list_resources()` | Not generated                    |
| **Elicitation**     | `mcp.RunElicitation(...)`                           | `peer.create_elicitation(...)`    | Not generated                    |
| **Serve function**  | `ServeTodoServiceMCP()`                             | `serve_todo_service_mcp()`        | `start_*_mcp_http` / `_stdio`    |
| **gRPC forwarding** | `ForwardToTodoServiceMCPClient()`                   | Not generated                     | In-process (C++ gRPC server)     |
| **Interface/trait** | `TodoServiceMCPServer`                              | `TodoServiceMcpServer` (trait)    | `TodoServiceMcpImpl` (C++ class) |

### JSON Schema derivation

The tool's `inputSchema` is derived from the protobuf request message:

- Field types → JSON Schema types
- `google.api.field_behavior` REQUIRED or `(buf.validate.field).required` → JSON Schema `required` (never for `oneof` members or fields with `IGNORE_ALWAYS`)
- `buf.validate` rules:
  - string: `const`, `in`, `len`, `min_len`, `max_len`, `pattern`, and `email`, `hostname`, `ipv4`, `ipv6`, `uri`, `uri_ref`, `uuid` → `format`
  - 32-bit integers, `float` and `double`: `const`, `in`, `gt`/`gte` → `minimum`/`exclusiveMinimum`, `lt`/`lte` → `maximum`/`exclusiveMaximum` (exclusive integer bounds become inclusive)
  - enum: `const`, `in`, `not_in` narrow the listed values; bool: `const`
  - repeated: `min_items`, `max_items`, `unique`, and `items` rules on each element; map: `min_pairs`, `max_pairs` → `minProperties`, `maxProperties`
  - `IGNORE_IF_ZERO_VALUE` keeps the zero value valid through `anyOf`; `IGNORE_ALWAYS` drops the field's rules
  - In an input schema, a message, repeated message or message map field with `IGNORE_ALWAYS` (typically the resource of an AIP-134 partial update) also drops everything beneath it: no `buf.validate` keywords and no `required`, not even from REQUIRED `field_behavior`. The field's own `required` is unchanged
  - CEL expressions, predefined rules, 64-bit integer bounds (JSON strings) and exclusive-outside ranges (`gt` > `lt`) are left to server-side validation
  - OpenAI-compatible schemas keep only the strict Structured Outputs subset: `const` becomes a one-value `enum`; `minLength`, `maxLength`, `uniqueItems` and unsupported formats are dropped; `IGNORE_IF_ZERO_VALUE` fields stay unconstrained
- Well-known types (Timestamp, Duration, FieldMask, Struct, Any, wrappers) → appropriate JSON Schema
- Protobuf `oneof` → JSON Schema `oneOf`/`anyOf`
- Enums → JSON Schema `enum` with string values; `(mcp.v1.enum)` / `(mcp.v1.enum_value)` → `description` and `enumDescriptions`

## Transport configuration

### Supported transports

| Transport       | Value             | Protocol                      | Use Case                            |
|-----------------|-------------------|-------------------------------|-------------------------------------|
| stdio           | `stdio`           | stdin/stdout pipes            | Local tools, IDE integrations       |
| SSE (legacy)    | `sse`             | HTTP + Server-Sent Events     | Browser clients, legacy MCP clients |
| Streamable HTTP | `streamable-http` | HTTP + bidirectional JSON-RPC | Production deployments, modern SDKs |

### Multiple transports

Run multiple transports concurrently with comma-separated values:

```bash
MCP_TRANSPORT=stdio,streamable-http go run .
MCP_TRANSPORT=stdio,streamable-http cargo run --bin http
```

### Environment variables

| Variable        | Default     | Description                                        |
|-----------------|-------------|----------------------------------------------------|
| `MCP_TRANSPORT` | per-example | Comma-separated: `stdio`, `sse`, `streamable-http` |
| `MCP_HOST`      | `0.0.0.0`   | Bind address for HTTP transports                   |
| `MCP_PORT`      | `8082`      | Listen port for HTTP transports                    |
| `GRPC_PORT`     | `50051`     | gRPC server listen port                            |

### Go runtime configuration

The Go runtime that generated code links against lives in
[runtime-go](https://github.com/the-protobuf-project/runtime-go); this repository
ships the plugin, the annotations and their Go package (`mcppbv1`).

```sh
go get github.com/the-protobuf-project/runtime-go/agents
```

```go
import "github.com/the-protobuf-project/runtime-go/agents/mcp"

cfg := &mcp.MCPServerConfig{
    Name:       "my-service",
    Version:    "1.0.0",
    Transports: []mcp.Transport{mcp.TransportStdio, mcp.TransportStreamableHTTP},
    Addr:       ":8082",
    BasePath:   "/todo/v1/todoservice/mcp",
}

todopbv1.ServeTodoServiceMCP(ctx, server, cfg)
```

### Rust progress streaming

A server-streaming RPC's generated trait method receives an `McpProgressSink`
alongside its arguments. Report progress through it and return the final result;
when the client sent no `progressToken` the sink is inert, so there is nothing
to branch on:

```rust
async fn stream_count(&self, args: Value, progress: McpProgressSink) -> Result<Value, McpError> {
    let target = args.get("target").and_then(Value::as_i64).unwrap_or(0);
    for n in 1..=target {
        progress.send(n as f64, Some(target as f64), Some(format!("counted {n}"))).await;
    }
    Ok(json!({ "count": target }))
}
```

### Rust configuration

```rust
let config = TodoServiceMcpTransportConfig {
    transport: "streamable-http".into(),
    host: "0.0.0.0".into(),
    port: 8082,
    ..Default::default()
};
serve_todo_service_mcp(server, config).await?;
```

## Examples

The [`examples/`](examples/) directory contains **TodoService** (CRUD, prompts, elicitation) and **CounterService** (progress streaming) implementations:

| Service            | Proto                 | Description                                      |
|--------------------|-----------------------|--------------------------------------------------|
| **TodoService**    | `proto/todo/v1/`      | CRUD, prompts, elicitation, resources            |
| **CounterService** | `proto/counter/v1/`   | Server-streaming with MCP progress notifications |

| Language | Directory                             | Transports                     | Test                                    |
|----------|---------------------------------------|--------------------------------|-----------------------------------------|
| Go       | [`examples/go/`](examples/go)         | http, stdio, sse, grpc-gateway, counter | `go test ./examples/go/...`      |
| Rust     | [`examples/rust/`](examples/rust)     | http, stdio, sse               | `cargo check`                           |
| C++      | [`examples/cpp/`](examples/cpp)       | streamable-http, stdio         | `make`                                  |

Two more examples cover the whole surface:

| Example | What it shows |
|---------|---------------|
| [`examples/mime/`](examples/mime) | A gallery serving one resource per media type, an MCP App UI resource, resource icons with light and dark themes, and audience and priority annotations (Go and Rust) |
| [`examples/conformance/`](examples/conformance) | One MCP client that drives every example server over a real transport and checks the same tools in Go, Rust and C++ |

See each language's README for detailed setup and run instructions.

## Testing with MCP Inspector

```bash
# stdio (Inspector spawns the process)
npx @modelcontextprotocol/inspector -- <command>

# HTTP (start server first, then open Inspector)
npx @modelcontextprotocol/inspector
# Enter URL, e.g. http://localhost:8082/todo/v1/todoservice/mcp or http://localhost:8083/counter/v1/counterservice/mcp
```

For long-running tools with progress, increase the Inspector's max total timeout (default 60s):

```bash
MCP_REQUEST_MAX_TOTAL_TIMEOUT=300000 npx @modelcontextprotocol/inspector
```

## Repository layout

| Path | Its job |
| --- | --- |
| `go.mod` | The root Go module, `github.com/the-protobuf-project/mcp/v2`. It retracts v2.0.0, which was published with the wrong module path |
| `go.work` | The workspace: the root module and `examples` |
| `MODULE.bazel` | The Bazel module `tpp_mcp` |
| `Justfile` | Common tasks: `just build`, `just install`, `just test-plugin`, `just generate` |
| [`protobuf/mcp/v1/`](protobuf/mcp/v1) | The `mcp.v1` options and `features.proto`, published as `buf.build/the-protobuf-project/mcp` |
| [`protobuf/mcppbv1/`](protobuf/mcppbv1) | The Go package of `mcp.v1` (protoc-gen-go output, `go generate`) and the test that no binary links it with the Buf SDK |
| [`protoc-gen-mcp/`](protoc-gen-mcp) | The plugin, a kiln plugin and the `go install` target |
| `protoc-gen-mcp/templates/` | The layout of the generated Go, Rust and C++ files |
| `protoc-gen-mcp/testdata/` | Test cases and their golden output (`kiln plugin test`) |
| `protoc-gen-mcp/bazel/` | Bazel rules for the plugin's tests, and the kiln binary they pin |
| [`e2e/`](e2e) | A Bazel module that uses `tpp_mcp` as a consumer would |
| [`examples/`](examples) | A separate Go module: TodoService and CounterService in Go, Rust and C++, the `mime` gallery and the conformance suite |
| `docs/assets/` | The README's diagrams, each with its `.diagram.ts` source, and the Model Context Protocol icon (`mcp/`) |
| `scripts/` | `set-version.ts`, which stamps the release version |
| `.bcr/` | The Bazel Central Registry templates of `tpp_mcp` |
| `.github/workflows/` | CI, and the release on `v*` tags |

### Development

```bash
go test ./...                              # the plugin, its cases and errors, and mcppbv1
(cd protoc-gen-mcp && kiln plugin test)    # every case under kiln and as protoc runs it
bazel test //...                           # the same cases under Bazel
node docs/assets/kit/render.ts docs/assets # redraw the diagrams from their sources
```

The diagrams are drawn with The Protobuf Project's diagram kit
([`docs/assets/kit/`](docs/assets/kit)). Change a diagram by editing its
`.diagram.ts` source; CI runs the same command with `--check` and fails when
an SVG is not what its source makes.

## Status

| Area | Status |
| --- | --- |
| Go, Rust and C++ output | Tested: golden cases, `go test`, `cargo test`, `make`, and the MCP conformance suite for each language |
| C++ | Tools only: no prompts, resources or elicitation (see [Generated code](#generated-code)) |
| proto2, proto3, editions 2023 and 2024 | Tested, one case per standard feature |
| `(mcp.v1.codegen)` features | Work under kiln, `protoc` and Bazel (tested). The extension number 9995 is provisional |
| v2.0.1 | Prepared, not tagged. The release workflow stops while the extension number is 9995 |
| Release channels | One release on a `v*` tag publishes the Go module, the binaries, the Homebrew cask, the BSR label and `tpp_mcp` at one version |
| Bazel Central Registry | `tpp_mcp` is not published yet. It also waits for `tpp_kiln.abi` 0.2.0 in the registry |
| v2.0.0 | Retracted: it was published with the wrong module path |

## License

Licensed under the [Apache License, Version 2.0](LICENSE). See also [NOTICE](NOTICE).

Model Context Protocol and its logo are trademarks of Model Context Protocol, a
Series of LF Projects, LLC. This project is not affiliated with or endorsed by
it. The logo files and their origin are in
[`docs/assets/mcp/`](docs/assets/mcp/SOURCE.md).
