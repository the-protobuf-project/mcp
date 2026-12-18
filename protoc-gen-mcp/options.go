package main

import (
	"strings"

	"google.golang.org/protobuf/encoding/protowire"

	"github.com/the-protobuf-project/mcp/v2/protobuf/mcppbv1"
)

// serviceOptions reads (mcp.v1.service) of a service, or nil.
func serviceOptions(s *serviceNode) *MCPServiceOpts {
	ext := &mcppbv1.McpServiceOptions{}
	if !option(s.Node, "mcp.v1.service", ext) {
		return nil
	}
	result := &MCPServiceOpts{}
	if app := ext.GetApp(); app != nil {
		result.App = &MCPAppOpts{
			Name:        app.GetDisplayName(),
			Title:       app.GetTitle(),
			Version:     app.GetVersion(),
			Description: app.GetDescription(),
			WebsiteURL:  app.GetWebsiteUrl(),
			Icons:       convertIcons(app.GetIcons()),
		}
	}
	result.Cache = cacheHint(ext.GetCache())
	for _, res := range ext.GetResources() {
		result.Resources = append(result.Resources, convertResource(res))
	}
	return result
}

// convertResource maps a declared McpResource onto the template view. The
// uri/pattern oneof decides between a resource and a resource template.
func convertResource(res *mcppbv1.McpResource) MCPResourceOpts {
	out := MCPResourceOpts{
		URI:         res.GetUri(),
		URITemplate: res.GetPattern(),
		Name:        res.GetId(),
		Title:       res.GetTitle(),
		Description: res.GetDescription(),
		MimeType:    res.GetMimeType(),
	}
	if res.Size != nil {
		out.Size = res.GetSize()
		out.HasSize = true
	}
	if ann := res.GetAnnotations(); ann != nil {
		converted := &MCPAnnotationsOpts{LastModified: ann.GetLastModified()}
		for _, role := range ann.GetAudience() {
			converted.Audience = append(converted.Audience, roleName(role))
		}
		if ann.Priority != nil {
			converted.Priority = ann.GetPriority()
			converted.HasPriority = true
		}
		out.Annotations = converted
	}
	out.Icons = convertIcons(res.GetIcons())
	out.Cache = cacheHint(res.GetCache())
	return out
}

// methodOptions reads (mcp.v1.tool), (mcp.v1.prompt) and
// (mcp.v1.elicitation) of a method into one MCPMethodOpts, or nil. The
// schema messages of a prompt and an elicitation are resolved here.
func (a *api) methodOptions(m *methodNode) *MCPMethodOpts {
	result := &MCPMethodOpts{}
	hasAnything := false
	tool := &mcppbv1.McpToolOptions{}
	if option(m.Node, "mcp.v1.tool", tool) {
		result.ToolName = tool.GetId()
		result.ToolTitle = tool.GetTitle()
		result.ToolDescription = tool.GetDescription()
		result.ToolIcons = convertIcons(tool.GetIcons())
		result.Progress = tool.GetProgress()
		result.Hints = toolHints(tool)
		hasAnything = true
	}
	prompt := &mcppbv1.McpPrompt{}
	if option(m.Node, "mcp.v1.prompt", prompt) {
		result.Prompt = &MCPPromptOpts{
			Name:        prompt.GetId(),
			Title:       prompt.GetTitle(),
			Description: prompt.GetDescription(),
			Icons:       convertIcons(prompt.GetIcons()),
			Schema:      prompt.GetSchema(),
			Role:        roleName(prompt.GetRole()),
		}
		for _, sf := range a.schemaFields(prompt.GetSchema()) {
			result.Prompt.Arguments = append(result.Prompt.Arguments, MCPPromptArgOpts(sf))
		}
		hasAnything = true
	}
	elicit := &mcppbv1.McpElicitation{}
	if option(m.Node, "mcp.v1.elicitation", elicit) {
		result.Elicitation = &MCPElicitationOpts{
			Message:        elicit.GetMessage(),
			Schema:         elicit.GetSchema(),
			Mode:           elicitationMode(elicit.GetMode(), elicit.GetUrl()),
			URL:            elicit.GetUrl(),
			ElicitationID:  elicit.GetElicitationId(),
			AskMissingOnly: elicit.GetAskMissingOnly(),
			Required:       elicit.GetRequired(),
		}
		for _, sf := range a.schemaFields(elicit.GetSchema()) {
			result.Elicitation.Fields = append(result.Elicitation.Fields, MCPElicitFieldOpts(sf))
		}
		hasAnything = true
	}
	if !hasAnything {
		return nil
	}
	return result
}

// hasToolAnnotation reports whether the RPC carries (mcp.v1.tool). Only the
// tool option opts an RPC in, and an empty one counts.
func hasToolAnnotation(m *methodNode) bool {
	for _, o := range m.Options {
		if o.Name == "mcp.v1.tool" {
			return true
		}
	}
	return false
}

// toolHints collects the behavioural hints an RPC declares, or nil when it
// declares none.
func toolHints(ext *mcppbv1.McpToolOptions) *MCPToolHints {
	hints := &MCPToolHints{
		ReadOnly:    ext.ReadOnly,
		Destructive: ext.Destructive,
		Idempotent:  ext.Idempotent,
		OpenWorld:   ext.OpenWorld,
	}
	if hints.ReadOnly == nil && hints.Destructive == nil && hints.Idempotent == nil && hints.OpenWorld == nil {
		return nil
	}
	return hints
}

// convertIcons maps declared icons onto the template view.
func convertIcons(icons []*mcppbv1.McpIcon) []MCPIconOpts {
	if len(icons) == 0 {
		return nil
	}
	out := make([]MCPIconOpts, 0, len(icons))
	for _, icon := range icons {
		out = append(out, MCPIconOpts{
			Src:      icon.GetSrc(),
			MimeType: icon.GetMimeType(),
			Sizes:    icon.GetSizes(),
			Theme:    iconTheme(icon.GetTheme()),
		})
	}
	return out
}

// SchemaField is a field of a prompt's or an elicitation's schema message.
type SchemaField struct {
	Name           string
	Title          string
	Description    string
	Required       bool
	Type           string
	EnumValues     []string // friendly lowercased names shown in the elicitation form
	EnumProtoNames []string // proto enum names, parallel to EnumValues
}

// schemaFields are the fields of the message called name (a full name):
// name, title, description, whether required, JSON type and enum values.
func (a *api) schemaFields(name string) []SchemaField {
	m := a.message(name)
	if name == "" || m == nil {
		return nil
	}
	var fields []SchemaField
	for _, f := range m.fields {
		sf := SchemaField{
			Name:        f.name(),
			Title:       mcpField(f).GetTitle(),
			Description: fieldDescription(f, a.comment(m.file, f.Node)),
			Required:    a.isRequired(f),
			Type:        jsonType(f.Type),
		}
		if e := a.enum(f.TypeName); f.Type == "enum" && e != nil {
			for _, v := range valueNames(e) {
				if strings.HasSuffix(v, "_UNSPECIFIED") {
					continue
				}
				sf.EnumValues = append(sf.EnumValues, enumValueFriendlyName(v, shortName(e.Name)))
				sf.EnumProtoNames = append(sf.EnumProtoNames, v)
			}
			sf.Type = "string"
		}
		fields = append(fields, sf)
	}
	return fields
}

// jsonType maps a field type to the JSON type of a form field. Unlike
// kindToType, 64-bit integers are integers here.
func jsonType(kind string) string {
	switch kind {
	case "bool":
		return "boolean"
	case "int32", "sint32", "uint32", "int64", "sint64", "uint64",
		"fixed32", "fixed64", "sfixed32", "sfixed64":
		return "integer"
	case "float", "double":
		return "number"
	default:
		return "string"
	}
}

// enumValueFriendlyName strips the enum's prefix and lowercases the rest:
// "CONFIRM_ACTION_YES" of enum ConfirmAction is "yes".
func enumValueFriendlyName(valueName, enumName string) string {
	prefix := camelToUpperSnake(enumName) + "_"
	if strings.HasPrefix(valueName, prefix) {
		return strings.ToLower(valueName[len(prefix):])
	}
	return strings.ToLower(valueName)
}

// camelToUpperSnake puts an underscore before every capital but the first
// and upper-cases the rest: "ConfirmAction" is "CONFIRM_ACTION". It differs
// from naming.UpperSnake on runs of capitals ("HTTPMode" is "H_T_T_P_MODE"),
// which the generated forms have always matched against.
func camelToUpperSnake(s string) string {
	var result strings.Builder
	for i, r := range s {
		if i > 0 && r >= 'A' && r <= 'Z' {
			result.WriteByte('_')
		}
		if r >= 'a' && r <= 'z' {
			result.WriteByte(byte(r - 32))
		} else {
			result.WriteRune(r)
		}
	}
	return result.String()
}

// Elicitation modes as they appear in MCPElicitationOpts.Mode.
const (
	elicitModeForm = "form"
	elicitModeURL  = "url"
)

var fieldFormatKeywords = map[mcppbv1.MCPFieldFormat]string{
	mcppbv1.MCPFieldFormat_MCP_FIELD_FORMAT_DATE_TIME: "date-time",
	mcppbv1.MCPFieldFormat_MCP_FIELD_FORMAT_DATE:      "date",
	mcppbv1.MCPFieldFormat_MCP_FIELD_FORMAT_TIME:      "time",
	mcppbv1.MCPFieldFormat_MCP_FIELD_FORMAT_URI:       "uri",
	mcppbv1.MCPFieldFormat_MCP_FIELD_FORMAT_UUID:      "uuid",
	mcppbv1.MCPFieldFormat_MCP_FIELD_FORMAT_EMAIL:     "email",
	mcppbv1.MCPFieldFormat_MCP_FIELD_FORMAT_BYTE:      "byte",
}

var fieldTypeKeywords = map[mcppbv1.MCPFieldType]string{
	mcppbv1.MCPFieldType_MCP_FIELD_TYPE_STRING:  "string",
	mcppbv1.MCPFieldType_MCP_FIELD_TYPE_NUMBER:  "number",
	mcppbv1.MCPFieldType_MCP_FIELD_TYPE_BOOLEAN: "boolean",
	mcppbv1.MCPFieldType_MCP_FIELD_TYPE_INTEGER: "integer",
}

var iconThemeNames = map[mcppbv1.MCPIconTheme]string{
	mcppbv1.MCPIconTheme_MCP_ICON_THEME_LIGHT: "light",
	mcppbv1.MCPIconTheme_MCP_ICON_THEME_DARK:  "dark",
}

func fieldFormatKeyword(f mcppbv1.MCPFieldFormat) string { return fieldFormatKeywords[f] }
func fieldTypeKeyword(t mcppbv1.MCPFieldType) string     { return fieldTypeKeywords[t] }
func iconTheme(t mcppbv1.MCPIconTheme) string            { return iconThemeNames[t] }

// roleName maps MCPRole to the MCP message role; UNSPECIFIED is "user".
func roleName(r mcppbv1.MCPRole) string {
	if r == mcppbv1.MCPRole_MCP_ROLE_ASSISTANT {
		return "assistant"
	}
	return "user"
}

// elicitationMode resolves the mode to "form" or "url"; unspecified is URL
// when a url is set, else form.
func elicitationMode(m mcppbv1.MCPElicitationMode, url string) string {
	switch m {
	case mcppbv1.MCPElicitationMode_MCP_ELICITATION_MODE_URL:
		return elicitModeURL
	case mcppbv1.MCPElicitationMode_MCP_ELICITATION_MODE_FORM:
		return elicitModeForm
	}
	if url != "" {
		return elicitModeURL
	}
	return elicitModeForm
}

var cacheScopeNames = map[mcppbv1.MCPCacheScope]string{
	mcppbv1.MCPCacheScope_MCP_CACHE_SCOPE_PUBLIC:  "public",
	mcppbv1.MCPCacheScope_MCP_CACHE_SCOPE_PRIVATE: "private",
}

// cacheHint converts a declared hint, or nil. MCP puts milliseconds on the
// wire; rounding is toward zero.
func cacheHint(h *mcppbv1.McpCacheHint) *MCPCacheOpts {
	if h == nil {
		return nil
	}
	return &MCPCacheOpts{
		TTLMs: h.GetTtl().AsDuration().Milliseconds(),
		Scope: cacheScopeNames[h.GetScope()],
	}
}

// legacyFormatFieldNumber is McpFieldOptions.format, which held a free-form
// string before it became the MCPFieldFormat enum.
const legacyFormatFieldNumber = 4

// legacyFieldFormat recovers a format written against the pre-enum schema:
// its bytes value lands in the unknown fields.
func legacyFieldFormat(opts *mcppbv1.McpFieldOptions) string {
	if opts == nil {
		return ""
	}
	unknown := opts.ProtoReflect().GetUnknown()
	for len(unknown) > 0 {
		num, typ, n := protowire.ConsumeTag(unknown)
		if n < 0 {
			return ""
		}
		unknown = unknown[n:]
		if num == legacyFormatFieldNumber && typ == protowire.BytesType {
			value, n := protowire.ConsumeBytes(unknown)
			if n < 0 {
				return ""
			}
			return string(value)
		}
		n = protowire.ConsumeFieldValue(num, typ, unknown)
		if n < 0 {
			return ""
		}
		unknown = unknown[n:]
	}
	return ""
}

// googleAPIResources are the MCP resource templates of the
// google.api.resource of the responses of a service's unary tools. Only
// RPCs that are tools are scanned.
func (a *api) googleAPIResources(s *serviceNode) []MCPResourceOpts {
	seen := map[string]bool{}
	var resources []MCPResourceOpts
	for _, m := range s.methods {
		if !a.includeMethod(s, m) || m.ClientStreaming || m.ServerStreaming {
			continue
		}
		out := a.message(m.Output)
		if out == nil || out.Resource == nil {
			continue
		}
		rd := out.Resource
		scheme := rd.Singular
		if scheme == "" {
			if parts := strings.SplitN(rd.Name, "/", 2); len(parts) == 2 {
				scheme = strings.ToLower(parts[1])
			} else {
				scheme = "resource"
			}
		}
		displayName := scheme
		if parts := strings.SplitN(rd.Name, "/", 2); len(parts) == 2 {
			displayName = parts[1]
		}
		for _, pattern := range rd.Patterns {
			uriTemplate := scheme + "://" + pattern
			if seen[uriTemplate] {
				continue
			}
			seen[uriTemplate] = true
			resources = append(resources, MCPResourceOpts{
				URITemplate: uriTemplate,
				Name:        displayName,
				Description: displayName + " resource (" + pattern + ")",
				MimeType:    "application/json",
			})
		}
	}
	return resources
}

// mergeResources appends detected resources to the declared ones, skipping
// any whose URI or template a declaration already covers.
func mergeResources(declared, detected []MCPResourceOpts) []MCPResourceOpts {
	claimed := map[string]bool{}
	for _, res := range declared {
		if res.URI != "" {
			claimed[res.URI] = true
		}
		if res.URITemplate != "" {
			claimed[res.URITemplate] = true
		}
	}
	out := declared
	for _, res := range detected {
		if (res.URI != "" && claimed[res.URI]) || (res.URITemplate != "" && claimed[res.URITemplate]) {
			continue
		}
		out = append(out, res)
	}
	return out
}

// allServiceOptions is (mcp.v1.service) with the detected resources merged.
func (a *api) allServiceOptions(s *serviceNode) *MCPServiceOpts {
	opts := serviceOptions(s)
	if detected := a.googleAPIResources(s); len(detected) > 0 {
		if opts == nil {
			opts = &MCPServiceOpts{}
		}
		opts.Resources = mergeResources(opts.Resources, detected)
	}
	return opts
}
