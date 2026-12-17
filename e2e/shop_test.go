package shop_test

import (
	"testing"

	"github.com/the-protobuf-project/mcp/v2/protobuf/mcppb"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"

	shopv1 "example.com/shop/v1"
)

func TestFeatures(t *testing.T) {
	fd := shopv1.File_shop_v1_shop_proto
	opts := fd.Options().(*descriptorpb.FileOptions)
	f := proto.GetExtension(opts.GetFeatures(), mcppb.E_Codegen).(*mcppb.McpFeatures)
	if f.GetToolSelection() != mcppb.McpFeatures_TOOL_SELECTION_ANNOTATED {
		t.Fatalf("file tool_selection = %v", f.GetToolSelection())
	}
	svc := fd.Services().ByName("ShopService").Options().(*descriptorpb.ServiceOptions)
	s := proto.GetExtension(svc.GetFeatures(), mcppb.E_Codegen).(*mcppb.McpFeatures)
	if s.GetOutputSchema() != mcppb.McpFeatures_OUTPUT_SCHEMA_OMITTED {
		t.Fatalf("service output_schema = %v", s.GetOutputSchema())
	}
	m := fd.Services().ByName("ShopService").Methods().ByName("GetItem").Options()
	if !proto.HasExtension(m, mcppb.E_Tool) {
		t.Fatal("GetItem has no (mcp.v1.tool)")
	}
}
