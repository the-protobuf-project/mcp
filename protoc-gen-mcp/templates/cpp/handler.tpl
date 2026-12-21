{{- /* Copyright 2026 The Protobuf Project authors.
       SPDX-License-Identifier: Apache-2.0 */ -}}
{{ .Header }}

use std::sync::Arc;
use rmcp::{ErrorData as McpError, RoleServer, ServerHandler, ServiceExt, model::*, service::RequestContext};
use serde_json::{self, json, Value};

#[allow(dead_code)]
fn make_tool(name: &str, description: &str, schema_json: &str, output_schema_json: &str, annotations: Value, title: &str, icons: Value) -> Tool {
    let mut tool = json!({
        "name": name, "description": description,
        "inputSchema": serde_json::from_str::<Value>(schema_json).unwrap(),
    });
    // An empty output schema declares none (protoc-gen-mcp's output_schema=false).
    if !output_schema_json.is_empty() {
        tool["outputSchema"] = serde_json::from_str::<Value>(output_schema_json).unwrap();
    }
    // A hint the proto does not state stays absent: to a client, "unknown" is
    // not the same as "false".
    if !annotations.is_null() {
        tool["annotations"] = annotations;
    }
    if !title.is_empty() {
        tool["title"] = json!(title);
    }
    if !icons.is_null() {
        tool["icons"] = icons;
    }
    serde_json::from_value(tool).expect("generated tool schema must be valid")
}

// What the C++ side returned for a call: the response as JSON, both as text
// and as the structured value the tool's outputSchema describes (MCP requires
// structuredContent of a tool that declares an outputSchema), or a tool error
// with the message of the exception it threw.
#[allow(dead_code)]
fn tool_result(response: std::result::Result<String, cxx::Exception>) -> CallToolResult {
    let text = match response {
        Ok(text) => text,
        Err(e) => return CallToolResult::error(vec![ContentBlock::text(e.what())]),
    };
    // structuredContent is always a JSON object.
    let structured = serde_json::from_str::<Value>(&text).ok().filter(Value::is_object);
    let mut result = CallToolResult::success(vec![ContentBlock::text(text)]);
    result.structured_content = structured;
    result
}
{{ range $svcName, $methods := .Services }}
{{- range $methName, $info := $methods }}
const {{ $info.ConstName }}_SCHEMA_JSON: &str = r##"{{ index $.SchemaJSON (printf "%s_%s" $svcName $methName) }}"##;
const {{ $info.ConstName }}_OUTPUT_SCHEMA_JSON: &str = r##"{{ index $.OutputSchemaJSON (printf "%s_%s" $svcName $methName) }}"##;
{{- end }}

pub struct {{ $svcName }}McpHandler {
    #[allow(dead_code)]
    inner: cxx::UniquePtr<crate::ffi_{{ index $.SvcSnake $svcName }}::{{ $svcName }}McpImpl>,
}

unsafe impl Send for {{ $svcName }}McpHandler {}
unsafe impl Sync for {{ $svcName }}McpHandler {}

impl {{ $svcName }}McpHandler {
    pub fn new() -> Self {
        Self { inner: crate::ffi_{{ index $.SvcSnake $svcName }}::new_{{ index $.SvcSnake $svcName }}_mcp() }
    }

    fn tools() -> Vec<Tool> {
        vec![
        {{- range $methName, $info := $methods }}
            make_tool("{{ $info.ToolName }}", "{{ $info.Description | rsEscape }}", {{ $info.ConstName }}_SCHEMA_JSON, {{ $info.ConstName }}_OUTPUT_SCHEMA_JSON, {{ template "rsToolAnnotations" (index $.ToolMeta (printf "%s_%s" $svcName $methName)).Hints }}, "{{ (index $.ToolMeta (printf "%s_%s" $svcName $methName)).Title | rsEscape }}", {{ template "rsIcons" (index $.ToolMeta (printf "%s_%s" $svcName $methName)).Icons }}),
        {{- end }}
        ]
    }
}

impl Clone for {{ $svcName }}McpHandler {
    fn clone(&self) -> Self { Self::new() }
}

impl ServerHandler for {{ $svcName }}McpHandler {
    fn get_info(&self) -> ServerConfig {
        ServerConfig::new(ServerCapabilities::builder().enable_tools().build())
            .with_server_info(Implementation::new("{{ $svcName }}", "0.1.0"))
    }

    async fn list_tools(&self, _: Option<PaginatedRequestParams>, _: RequestContext<RoleServer>) -> std::result::Result<ListToolsResult, McpError> {
        Ok(ListToolsResult::with_all_items(Self::tools()))
    }

    async fn call_tool(&self, request: CallToolRequestParams, _: RequestContext<RoleServer>) -> std::result::Result<CallToolResponse, McpError> {
        let args = request.arguments.map_or_else(|| Value::Object(Default::default()), Value::Object);
        let _args_json = serde_json::to_string(&args)
            .map_err(|e| McpError::internal_error(format!("serialize args: {e}"), None))?;
        match request.name.as_ref() {
        {{- range $methName, $info := $methods }}
            "{{ $info.ToolName }}" => {
                Ok(tool_result(self.inner.{{ $info.CppMethodName }}(&_args_json)).into())
            }
        {{- end }}
            _ => Err(McpError::internal_error(format!("unknown tool: {}", request.name), None)),
        }
    }
}

pub const {{ index $.SvcScreaming $svcName }}_MCP_DEFAULT_BASE_PATH: &str = "{{ index $.ServiceBasePaths $svcName }}";

pub async fn serve_{{ index $.SvcSnake $svcName }}_mcp_stdio() -> std::result::Result<(), Box<dyn std::error::Error>> {
    let handler = {{ $svcName }}McpHandler::new();
    handler.serve(rmcp::transport::stdio()).await?.waiting().await?;
    Ok(())
}

pub async fn serve_{{ index $.SvcSnake $svcName }}_mcp(
    host: &str, port: u16, base_path: &str,
) -> std::result::Result<(), Box<dyn std::error::Error>> {
    let handler = {{ $svcName }}McpHandler::new();
    use rmcp::transport::streamable_http_server::{
        StreamableHttpServerConfig, StreamableHttpService, session::local::LocalSessionManager,
    };
    let config = StreamableHttpServerConfig::default();
    let h = handler.clone();
    let service = StreamableHttpService::new(
        move || Ok(h.clone()), Arc::new(LocalSessionManager::default()), config,
    );
    let app = axum::Router::new().nest_service(base_path, service);
    let addr = format!("{host}:{port}");
    let listener = tokio::net::TcpListener::bind(&addr).await?;
    eprintln!("MCP server listening on {addr}{base_path}");
    axum::serve(listener, app).await?;
    Ok(())
}
{{ end }}

{{- define "rsToolAnnotations" }}
{{- if . }}json!({
{{- $first := true }}
{{- with .ReadOnly }}"readOnlyHint": {{ . }}{{ $first = false }}{{ end }}
{{- with .Destructive }}{{ if not $first }}, {{ end }}"destructiveHint": {{ . }}{{ $first = false }}{{ end }}
{{- with .Idempotent }}{{ if not $first }}, {{ end }}"idempotentHint": {{ . }}{{ $first = false }}{{ end }}
{{- with .OpenWorld }}{{ if not $first }}, {{ end }}"openWorldHint": {{ . }}{{ end }}
})
{{- else }}Value::Null
{{- end }}
{{- end }}

{{- define "rsIcons" }}
{{- if . }}json!([
{{- range $i, $ic := . }}{{ if $i }}, {{ end }}{"src": "{{ $ic.Src | rsEscape }}"{{ if $ic.MimeType }}, "mimeType": "{{ $ic.MimeType | rsEscape }}"{{ end }}{{ if $ic.Sizes }}, "sizes": [{{ range $j, $sz := $ic.Sizes }}{{ if $j }}, {{ end }}"{{ $sz | rsEscape }}"{{ end }}]{{ end }}{{ if $ic.Theme }}, "theme": "{{ $ic.Theme | rsEscape }}"{{ end }}}{{ end }}
])
{{- else }}Value::Null
{{- end }}
{{- end }}
