// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"fmt"
	"strings"
	"unicode"
)

// RustLicense is the license written into the [package] table of the Rust
// crates this run emits (today the C++ target's rust/Cargo.toml), set from the
// rust_license plugin parameter. Empty, the default, writes no license field:
// generated code belongs to whoever generated it, so the plugin does not claim
// a license for it.
var RustLicense string

// ParseRustLicense reads the value of the rust_license plugin parameter, an
// SPDX license expression such as "Apache-2.0" or "MIT OR Apache-2.0".
//
// The value is not checked against the SPDX list; cargo does that at publish
// time. It is only kept from breaking the TOML string it is written into: it
// must not be blank and must not hold quotes, backslashes or control
// characters such as newlines.
func ParseRustLicense(s string) (string, error) {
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
