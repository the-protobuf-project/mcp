{{- /* Copyright 2026 The Protobuf Project authors.
       SPDX-License-Identifier: Apache-2.0 */ -}}
{{ .Header }}

[package]
name = "{{ .CrateName }}"
version = "0.1.0"
edition = "2024"
rust-version = "1.93.0"
{{- if .CrateLicense }}
license = "{{ .CrateLicense }}"
{{- end }}

[lib]
name = "{{ .CrateName }}"
crate-type = ["staticlib"]
path = "lib.rs"

[dependencies]
axum = "0.8"
cxx = "1"
rmcp = { version = "3.1", features = ["server", "transport-io", "transport-streamable-http-server"] }
serde_json = "1"
tokio = { version = "1", features = ["full"] }

[build-dependencies]
cxx-build = "1"
pkg-config = "0.3"
