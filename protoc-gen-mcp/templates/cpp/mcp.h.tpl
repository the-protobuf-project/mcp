{{- /* Copyright 2026 The Protobuf Project authors.
       SPDX-License-Identifier: Apache-2.0 */ -}}
{{ .Header }}

#pragma once

#include <memory>
#include <string>
#include "rust/cxx.h"
#include "{{ .GrpcInclude }}"

{{ .NamespaceOpen }}
{{ range $svcName, $methods := .Services }}
class {{ $svcName }}McpImpl {
public:
    explicit {{ $svcName }}McpImpl(std::shared_ptr<{{ $svcName }}::Stub> stub);
{{- range $methName, $info := $methods }}
    rust::String {{ $info.CppMethodName }}(rust::Str args_json) const;
{{- end }}

private:
    std::shared_ptr<{{ $svcName }}::Stub> stub_;
};

std::unique_ptr<{{ $svcName }}McpImpl> new_{{ index $.SvcSnake $svcName }}_mcp();
{{ end }}
{{ .NamespaceClose }}
