package mcppb_test

// Regression tests for store#87: the option stubs must be registered with
// protobuf-go once, by the Buf-generated package, however a binary imports them.

import (
	"os"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/descriptorpb"

	mcpv1 "buf.build/gen/go/the-protobuf-project/mcp/protocolbuffers/go/mcp/v1"

	"github.com/the-protobuf-project/mcp/v2/protobuf/mcppb"
)

// TestOneRegistration holds the GitHub import path and the Buf SDK path in one
// binary. Before the fix, init panicked with "file ... is already registered"
// before any test could run.
func TestOneRegistration(t *testing.T) {
	if mcppb.E_Elicitation != mcpv1.E_Elicitation {
		t.Errorf("mcppb.E_Elicitation and mcpv1.E_Elicitation are different extensions")
	}
	if mcppb.E_Enum != mcpv1.E_Enum {
		t.Errorf("mcppb.E_Enum and mcpv1.E_Enum are different extensions")
	}
	if mcppb.E_EnumValue != mcpv1.E_EnumValue {
		t.Errorf("mcppb.E_EnumValue and mcpv1.E_EnumValue are different extensions")
	}
	if mcppb.E_Field != mcpv1.E_Field {
		t.Errorf("mcppb.E_Field and mcpv1.E_Field are different extensions")
	}
	if mcppb.E_Prompt != mcpv1.E_Prompt {
		t.Errorf("mcppb.E_Prompt and mcpv1.E_Prompt are different extensions")
	}
	if mcppb.E_Service != mcpv1.E_Service {
		t.Errorf("mcppb.E_Service and mcpv1.E_Service are different extensions")
	}
	if mcppb.E_Tool != mcpv1.E_Tool {
		t.Errorf("mcppb.E_Tool and mcpv1.E_Tool are different extensions")
	}
}

// normalize drops go_package, the one option the BSR rewrites when it
// generates the SDK (to its own buf.build/gen/go path).
func normalize(f *descriptorpb.FileDescriptorProto) *descriptorpb.FileDescriptorProto {
	f = proto.Clone(f).(*descriptorpb.FileDescriptorProto)
	if f.Options != nil {
		f.Options.GoPackage = nil
		if proto.Size(f.Options) == 0 {
			f.Options = nil
		}
	}
	return f
}

// placeholderNumber is the FeatureSet extension number that
// mcp/v1/features.proto uses until the number is registered in
// google/protobuf/descriptor.proto. A file that declares it cannot be on the
// BSR yet, so it cannot be in the pinned SDK either.
const placeholderNumber = 9995

// placeholder reports whether f is mcp/v1/features.proto still declaring
// (mcp.v1.codegen) with the placeholder number. Once the number changes,
// the file must be pushed and pinned like every other.
func placeholder(f *descriptorpb.FileDescriptorProto) bool {
	if f.GetName() != "mcp/v1/features.proto" {
		return false
	}
	for _, x := range f.GetExtension() {
		if x.GetName() == "codegen" && x.GetExtendee() == ".google.protobuf.FeatureSet" && x.GetNumber() == placeholderNumber {
			return true
		}
	}
	return false
}

// TestPinnedSDKMatchesProtos checks that the Buf SDK version pinned in go.mod
// was generated from the protos in this repository. CI sets STUBS_IMAGE to the
// output of `buf build protobuf --exclude-source-info -o image.binpb`.
func TestPinnedSDKMatchesProtos(t *testing.T) {
	path := os.Getenv("STUBS_IMAGE")
	if path == "" {
		t.Skip("STUBS_IMAGE not set")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var image descriptorpb.FileDescriptorSet
	if err := proto.Unmarshal(raw, &image); err != nil {
		t.Fatal(err)
	}
	want := map[string]*descriptorpb.FileDescriptorProto{}
	for _, f := range image.GetFile() {
		f.ProtoReflect().SetUnknown(nil) // buf's own image metadata
		want[f.GetName()] = f
	}
	prefixes := []string{"mcp/v1/"}
	seen := 0
	protoregistry.GlobalFiles.RangeFiles(func(fd protoreflect.FileDescriptor) bool {
		ours := false
		for _, p := range prefixes {
			ours = ours || strings.HasPrefix(fd.Path(), p)
		}
		if !ours {
			return true
		}
		seen++
		w, ok := want[fd.Path()]
		if !ok {
			t.Errorf("%s is in the pinned SDK but not in protobuf/", fd.Path())
		} else if got := protodesc.ToFileDescriptorProto(fd); !proto.Equal(normalize(got), normalize(w)) {
			t.Errorf("%s differs from protobuf/. Push the protos (buf push), then: go get buf.build/gen/go/the-protobuf-project/mcp/protocolbuffers/go@<commit> && go generate ./protobuf/mcppb", fd.Path())
		}
		delete(want, fd.Path())
		return true
	})
	for name, f := range want {
		if placeholder(f) {
			t.Logf("%s is not in the pinned SDK: it declares (mcp.v1.codegen) with the placeholder number %d, and is pushed to the BSR only once a registered number replaces it (the release workflow refuses to run before that)", name, placeholderNumber)
			continue
		}
		for _, p := range prefixes {
			if strings.HasPrefix(name, p) {
				t.Errorf("%s is in protobuf/ but not in the pinned SDK; push it and update go.mod", name)
			}
		}
	}
	if seen == 0 {
		t.Fatal("no forwarded files are registered")
	}
}
