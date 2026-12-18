package main

import (
	"fmt"
	"go/token"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// The languages the plugin writes.
const (
	langGo   = "go"
	langRust = "rust"
	langCpp  = "cpp"
	langAll  = "all"
)

// languages are the languages of lang=all, in the order they are written.
var languages = []string{langGo, langRust, langCpp}

// params are the plugin's parameters. paths, module and M... are
// protoc-gen-go's, and only the Go output reads them.
type params struct {
	langs         []string
	packageSuffix string
	// maxEnumValues bounds the enums written out in full; 0 writes all. It is
	// the threshold of enum_listing UNSPECIFIED.
	maxEnumValues int
	// shortDescriptions is the fallback of description_style.
	shortDescriptions bool
	// outputSchema is the fallback of output_schema.
	outputSchema bool
	// annotated is the fallback of tool_selection: tools=annotated.
	annotated   bool
	rustLicense string
}

// parseParams reads the parameter string. A key it does not know is an
// error, as it was for the protogen flag set before.
func parseParams(all map[string]string) (params, error) {
	p := params{langs: []string{langGo}, outputSchema: true}
	keys := make([]string, 0, len(all))
	for k := range all {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		v := all[k]
		switch {
		case k == "lang":
			switch v {
			case langAll:
				p.langs = languages
			case langGo, langRust, langCpp:
				p.langs = []string{v}
			default:
				return p, fmt.Errorf("unsupported language %q (supported: %s, %s)", v, strings.Join(languages, ", "), langAll)
			}
		case k == "package_suffix":
			if v != "" && !token.IsIdentifier(v) {
				return p, fmt.Errorf("package_suffix %q is not a valid Go identifier", v)
			}
			p.packageSuffix = v
		case k == "max_enum_values":
			n, err := strconv.Atoi(v)
			if err != nil {
				return p, fmt.Errorf("max_enum_values=%q: want a number: %w", v, err)
			}
			p.maxEnumValues = n
		case k == "short_descriptions":
			b, err := parseBool(k, v)
			if err != nil {
				return p, err
			}
			p.shortDescriptions = b
		case k == "output_schema":
			b, err := parseBool(k, v)
			if err != nil {
				return p, err
			}
			p.outputSchema = b
		case k == "tools":
			switch v {
			case "", "all":
				p.annotated = false
			case "annotated":
				p.annotated = true
			default:
				return p, fmt.Errorf("unsupported tools=%q (supported: all, annotated)", v)
			}
		case k == "rust_license":
			l, err := parseRustLicense(v)
			if err != nil {
				return p, err
			}
			p.rustLicense = l
		case k == "paths" || k == "module" || k == "annotate_code" || strings.HasPrefix(k, "M"):
			// protoc-gen-go's; read by protogen for the Go output.
		default:
			return p, fmt.Errorf("unknown parameter %q", k)
		}
	}
	return p, nil
}

// parseBool reads a boolean parameter. A bare key ("short_descriptions")
// is true, as it was with the flag set.
func parseBool(k, v string) (bool, error) {
	if v == "" {
		return true, nil
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return false, fmt.Errorf("%s=%q: want true or false", k, v)
	}
	return b, nil
}

// parseRustLicense reads rust_license, an SPDX license expression such as
// "Apache-2.0". It is not checked against the SPDX list; it only must not
// break the TOML string it is written into.
func parseRustLicense(s string) (string, error) {
	if strings.TrimSpace(s) == "" {
		return "", fmt.Errorf("rust_license=%q: want an SPDX license expression, e.g. Apache-2.0", s)
	}
	for _, r := range s {
		if r == '"' || r == '\'' || r == '\\' || unicode.IsControl(r) {
			return "", fmt.Errorf("rust_license=%q: must not contain quotes, backslashes or control characters", s)
		}
	}
	return s, nil
}
