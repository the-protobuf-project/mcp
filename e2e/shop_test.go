package shop_test

import (
	"testing"

	"github.com/the-protobuf-project/mcp/v2/protobuf/mcppbv1"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"

	shopv1 "example.com/shop/v1"
)

func TestFeatures(t *testing.T) {
	fd := shopv1.File_shop_v1_shop_proto
	opts := fd.Options().(*descriptorpb.FileOptions)
	f := proto.GetExtension(opts.GetFeatures(), mcppbv1.E_Codegen).(*mcppbv1.McpFeatures)
	if f.GetToolSelection() != mcppbv1.McpFeatures_TOOL_SELECTION_ANNOTATED {
		t.Fatalf("file tool_selection = %v", f.GetToolSelection())
	}
	svc := fd.Services().ByName("ShopService").Options().(*descriptorpb.ServiceOptions)
	s := proto.GetExtension(svc.GetFeatures(), mcppbv1.E_Codegen).(*mcppbv1.McpFeatures)
	if s.GetOutputSchema() != mcppbv1.McpFeatures_OUTPUT_SCHEMA_OMITTED {
		t.Fatalf("service output_schema = %v", s.GetOutputSchema())
	}
	m := fd.Services().ByName("ShopService").Methods().ByName("GetItem").Options()
	if !proto.HasExtension(m, mcppbv1.E_Tool) {
		t.Fatal("GetItem has no (mcp.v1.tool)")
	}
}
