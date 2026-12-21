{{- /* Copyright 2026 The Protobuf Project authors.
       SPDX-License-Identifier: Apache-2.0 */ -}}
{{ .Header }}

#include "{{ .IncludePath }}"

#include <grpcpp/grpcpp.h>
#include <google/protobuf/util/json_util.h>
#include <stdexcept>

{{ .NamespaceOpen }}

// A method throws when the call fails, and the Rust bridge turns the exception
// into an MCP tool error (isError) with its message.
[[maybe_unused]] static std::string _mcp_msg_to_json(const ::google::protobuf::Message& msg) {
    std::string json;
    ::google::protobuf::util::JsonPrintOptions opts;
    opts.preserve_proto_field_names = true;
    auto st = ::google::protobuf::util::MessageToJsonString(msg, &json, opts);
    if (!st.ok()) throw std::runtime_error(std::string(st.message()));
    return json;
}
{{ range $svcName, $methods := .Services }}
{{ $svcName }}McpImpl::{{ $svcName }}McpImpl(std::shared_ptr<{{ $svcName }}::Stub> stub)
    : stub_(std::move(stub)) {}
{{ range $methName, $info := $methods }}
rust::String {{ $svcName }}McpImpl::{{ $info.CppMethodName }}(rust::Str args_json) const {
    std::string json(args_json.data(), args_json.size());
    {{ $info.InputType }} req;
    auto parse_st = ::google::protobuf::util::JsonStringToMessage(json, &req);
    if (!parse_st.ok())
        throw std::runtime_error(std::string(parse_st.message()));
    ::grpc::ClientContext ctx;
    {{ $info.OutputType }} resp;
    auto st = stub_->{{ $info.GoName }}(&ctx, req, &resp);
    if (!st.ok())
        throw std::runtime_error(st.error_message());
    return rust::String(_mcp_msg_to_json(resp));
}
{{ end }}
std::unique_ptr<{{ $svcName }}McpImpl> new_{{ index $.SvcSnake $svcName }}_mcp() {
    auto channel = ::grpc::CreateChannel(
        "localhost:50051", ::grpc::InsecureChannelCredentials());
    auto stub = {{ $svcName }}::NewStub(channel);
    return std::make_unique<{{ $svcName }}McpImpl>(std::move(stub));
}
{{ end }}
{{ .NamespaceClose }}
