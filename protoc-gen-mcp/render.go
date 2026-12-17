package main

import (
	"embed"
	"io"
	"strconv"
	"strings"
	"text/template"
)

//go:embed templates
var templateFiles embed.FS

// files holds the templates, parsed once. They hold layout only; names are
// worked out in Go. The functions they get write string literals: Go's,
// Rust's and C++'s escape syntax is the same for every sequence they emit.
var files = template.Must(template.New("").Funcs(template.FuncMap{
	"escapeQuotes":  escapeQuotes,
	"safeRawString": safeRawString,
	"rsEscape":      literalEscape,
	"cppEscape":     literalEscape,
}).ParseFS(templateFiles, "templates/*.tpl", "templates/cpp/*.tpl"))

// render runs the template called name, the base name of its file.
func render(w io.Writer, name string, data any) error {
	return files.ExecuteTemplate(w, name, data)
}

// escapeQuotes escapes s for the inside of a "..." literal: strconv.Quote
// without its quotes, so a backslash or a control character in an option
// cannot end the literal or change its meaning.
func escapeQuotes(s string) string {
	quoted := strconv.Quote(s)
	return quoted[1 : len(quoted)-1]
}

// safeRawString is s as a Go raw string literal. A backtick in s (from a
// Markdown code span in a comment) splits it into a concatenation.
func safeRawString(s string) string {
	if !strings.Contains(s, "`") {
		return "`" + s + "`"
	}
	var segments []string
	for i, p := range strings.Split(s, "`") {
		if i > 0 {
			segments = append(segments, `"`+"`"+`"`)
		}
		if p != "" {
			segments = append(segments, "`"+p+"`")
		}
	}
	return strings.Join(segments, " + ")
}

// literalEscape escapes s for the inside of a Rust or C++ "..." literal.
// The backslash goes first, so the escapes added after it stay single.
func literalEscape(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `"`, `\"`)
	s = strings.ReplaceAll(s, "\n", `\n`)
	s = strings.ReplaceAll(s, "\r", `\r`)
	s = strings.ReplaceAll(s, "\t", `\t`)
	return s
}
