// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"strings"
	"testing"

	"google.golang.org/protobuf/compiler/protogen"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/pluginpb"
)

func useRustLicense(t *testing.T, license string) {
	t.Helper()
	prev := RustLicense
	RustLicense = license
	t.Cleanup(func() { RustLicense = prev })
}

func TestParseRustLicense(t *testing.T) {
	for _, tt := range []struct {
		in      string
		wantErr bool
	}{
		{"Apache-2.0", false},
		{"MIT OR Apache-2.0", false},
		{"(MIT AND BSD-3-Clause) OR Apache-2.0 WITH LLVM-exception", false},
		{"", true},
		{"   ", true},
		{`Apache-2.0"`, true},
		{"Apache-2.0'", true},
		{`Apache\2.0`, true},
		{"Apache-2.0\nedition = \"2015\"", true},
		{"Apache-2.0\r", true},
		{"Apache-2.0\t", true},
	} {
		t.Run(tt.in, func(t *testing.T) {
			got, err := ParseRustLicense(tt.in)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if err == nil && got != tt.in {
				t.Errorf("got %q, want %q unchanged", got, tt.in)
			}
			if err != nil && !strings.Contains(err.Error(), "rust_license") {
				t.Errorf("error %q does not name the option", err)
			}
		})
	}
}

func TestDefaultRustLicenseIsUnset(t *testing.T) {
	if RustLicense != "" {
		t.Fatalf("default RustLicense = %q, want empty: generated crates must not carry a license nobody chose", RustLicense)
	}
}

// generatedCargoToml runs the C++ target's shared outputs for a one-RPC
// service and returns the rust/Cargo.toml it wrote.
func generatedCargoToml(t *testing.T) string {
	t.Helper()
	plugin, err := protogen.Options{}.New(&pluginpb.CodeGeneratorRequest{
		FileToGenerate: []string{"lic/v1/lic.proto"},
		ProtoFile: []*descriptorpb.FileDescriptorProto{{
			Name:    proto.String("lic/v1/lic.proto"),
			Package: proto.String("lic.v1"),
			Syntax:  proto.String("proto3"),
			MessageType: []*descriptorpb.DescriptorProto{
				{Name: proto.String("Req")},
				{Name: proto.String("Resp")},
			},
			Service: []*descriptorpb.ServiceDescriptorProto{{
				Name: proto.String("LicService"),
				Method: []*descriptorpb.MethodDescriptorProto{{
					Name:       proto.String("Do"),
					InputType:  proto.String(".lic.v1.Req"),
					OutputType: proto.String(".lic.v1.Resp"),
				}},
			}},
			Options: &descriptorpb.FileOptions{GoPackage: proto.String("example.com/gen/lic/v1;licpb")},
		}},
	})
	if err != nil {
		t.Fatalf("build plugin: %v", err)
	}

	NewCppFileGenerator(plugin.Files[0], plugin).Generate(true)
	resp := plugin.Response()
	if resp.Error != nil {
		t.Fatalf("generate: %s", resp.GetError())
	}
	for _, f := range resp.File {
		if f.GetName() == "rust/Cargo.toml" {
			return f.GetContent()
		}
	}
	t.Fatal("no rust/Cargo.toml generated")
	return ""
}

// packageTable is the [package] table of a Cargo.toml, up to the next table.
func packageTable(t *testing.T, toml string) string {
	t.Helper()
	_, rest, ok := strings.Cut(toml, "[package]\n")
	if !ok {
		t.Fatalf("no [package] table in:\n%s", toml)
	}
	table, _, _ := strings.Cut(rest, "\n[")
	return table
}

// Unset, the crate claims no license: it is the user's code, not ours.
func TestCargoTomlHasNoLicenseByDefault(t *testing.T) {
	useRustLicense(t, "")
	if toml := generatedCargoToml(t); strings.Contains(toml, "license") {
		t.Errorf("Cargo.toml mentions a license with rust_license unset:\n%s", toml)
	}
}

func TestCargoTomlCarriesRustLicense(t *testing.T) {
	useRustLicense(t, "MIT OR Apache-2.0")
	toml := generatedCargoToml(t)
	pkg := packageTable(t, toml)
	if !strings.Contains(pkg, "\nlicense = \"MIT OR Apache-2.0\"\n") {
		t.Errorf("[package] lacks license = \"MIT OR Apache-2.0\":\n%s", toml)
	}
	if n := strings.Count(toml, "license"); n != 1 {
		t.Errorf("license appears %d times, want once:\n%s", n, toml)
	}
}
