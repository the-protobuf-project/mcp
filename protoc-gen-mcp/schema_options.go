package main

// schema_options.go is what a deployment may trade of a tool's schema for
// its size. Each is off by default; a feature of protobuf/mcp/v1/features.proto
// sets it per element, and the parameter of the same meaning is the
// fallback:
//
//	enum_listing        max_enum_values=64      an enum with more values is a
//	                                            pattern with examples
//	description_style   short_descriptions=true below the request and the
//	                                            messages it holds, a field's
//	                                            description is its first sentence
//	output_schema       output_schema=false     tools declare no outputSchema
//
// The server validates every request whatever its schema says.

import (
	"regexp"
	"strconv"
	"strings"
)

// enumExamples is how many values a pattern for a large enum shows.
const enumExamples = 5

// shortDepth is the message depth from which first-sentence descriptions
// apply: the request's own fields (0) and those of the messages it holds
// (1) keep theirs.
const shortDepth = 2

// largeEnumSchema is the schema of an enum too large to list: a string
// matching the values' common prefix, with a few of them as examples.
func largeEnumSchema(fullName string, vals []string) map[string]any {
	prefix := commonPrefix(vals)
	var examples []any
	for _, v := range vals {
		if len(examples) == enumExamples {
			break
		}
		if !strings.HasSuffix(v, "_UNSPECIFIED") {
			examples = append(examples, v)
		}
	}
	return map[string]any{
		"type":     "string",
		"pattern":  "^" + regexp.QuoteMeta(prefix) + "[A-Za-z0-9_]+$",
		"examples": examples,
		"description": "One of the " + strconv.Itoa(len(vals)) + " values of " + fullName +
			" (too many to list here); the server refuses any other.",
	}
}

// commonPrefix is the values' longest common prefix, cut back to its last
// underscore, so it names the enum rather than part of a value.
func commonPrefix(vals []string) string {
	if len(vals) == 0 {
		return ""
	}
	p := vals[0]
	for _, v := range vals[1:] {
		for !strings.HasPrefix(v, p) {
			p = p[:len(p)-1]
		}
	}
	return p[:strings.LastIndex(p, "_")+1]
}

// sentenceEnd is a full stop ending a sentence: followed by a space and a
// capital, and not one of "e.g.", "i.e.", "etc." or an initial.
var sentenceEnd = regexp.MustCompile(`[^.]\.\s+[A-Z(]`)

// firstSentence is d up to and including its first full stop.
func firstSentence(d string) string {
	for _, loc := range sentenceEnd.FindAllStringIndex(d, -1) {
		end := loc[0] + 2 // through the full stop
		before := strings.ToLower(d[max(0, end-5):end])
		if strings.HasSuffix(before, "e.g.") || strings.HasSuffix(before, "i.e.") ||
			strings.HasSuffix(before, "etc.") || (end >= 3 && d[end-3] == ' ') {
			continue
		}
		return d[:end]
	}
	return d
}
