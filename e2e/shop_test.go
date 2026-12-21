package shop_test

import (
	"testing"

	"github.com/the-protobuf-project/mcp/v2/protobuf/mcppbv1"
	"google.golang.org/protobuf/proto"

	shopv1 "example.com/shop/v1"
)

// TestOptions reads (mcp.v1.tool) back from a proto of this module.
func TestOptions(t *testing.T) {
	m := shopv1.File_shop_v1_shop_proto.Services().ByName("ShopService").Methods().ByName("GetItem").Options()
	if !proto.HasExtension(m, mcppbv1.E_Tool) {
		t.Fatal("GetItem has no (mcp.v1.tool)")
	}
}
