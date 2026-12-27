import { AGENTS, DATA, MESSAGING, SOURCE, INK, box, boxWidth, line, loop, step, svg, text, zone } from "./kit/diagram.ts";
type C = [string, string];
const bw = (c: C) => boxWidth(c[0], c[1]);
const bx = (x: number, cy: number, w: number, hue: typeof INK, c: C) => box(x, cy - 28, w, hue, c[0], c[1]);
// The single binary: a gRPC client reaches your service on :50051, an MCP client reaches the generated rmcp handler on :8082, and the adapter calls your service over gRPC.
const GC: C = ["gRPC Client", "grpcurl, Go, Rust, …"];
const MC: C = ["MCP Client", "Claude, Cursor, …"];
const STORE: C = ["TodoStore", "todo_store.h"];
const GRPC: C = ["TodoServiceGrpcImpl", "grpc_server.cc"];
const MAIN: C = ["main.cc", "starts gRPC + MCP"];
const BR: C = ["cxx::bridge", "rust/lib.rs"];
const HD: C = ["rmcp ServerHandler", "rust/mcp_handler.rs"];
const AD: C = ["TodoServiceMcpImpl", "todo_service.mcp.cc"];
const x0 = 20, x1 = x0 + bw(GC) + 220, w1 = bw(GRPC), x2 = x1 + w1 + 150, w2 = bw(BR), x3 = x2 + w2 + 60, w3 = 270;
const Y = [70, 230, 350, 470];
const W = x3 + w3 + 60;
export default svg(W, 520,
  "A gRPC client reaches the user's TodoServiceGrpcImpl on :50051; an MCP client reaches the generated rmcp handler on :8082, which calls the same service through the C++ adapter over a gRPC channel.",
  zone(x1 - 16, 14, W - x1 - 4, 380, "Single binary — built with make") + zone(x1 - 8, 50, w1 + 16, 220, "User C++ (src/)") +
  bx(x1, Y[0] + 60, w1, INK, STORE) + bx(x1, Y[1], w1, INK, GRPC) + line(x1 + 40, Y[1] - 28, x1 + 40, Y[0] + 90) +
  bx(x0, Y[1], bw(GC), INK, GC) + line(x0 + bw(GC), Y[1], x1 - 2, Y[1], "protobuf / HTTP/2 :50051") +
  bx(x1, Y[2], w1, INK, MAIN) + line(x1 + 40, Y[2] - 28, x1 + 40, Y[1] + 30, "starts", { labelX: x1 + 72 }) +
  bx(x2, Y[2], w2, INK, BR) + line(x1 + w1, Y[2], x2 - 2, Y[2], "attaches MCP") +
  bx(x3, Y[2], w3, INK, HD) + line(x2 + w2, Y[2], x3 - 2, Y[2]) +
  bx(x3, Y[1], w3, INK, AD) + text(x3, Y[1] + 48, "C++ gRPC client — JSON ↔ protobuf", "note", "start") +
  line(x3 + w3 - 40, Y[2] - 28, x3 + w3 - 40, Y[1] + 30, "cxx FFI (JSON)", { labelX: x3 + w3 - 100, labelY: Y[2] - 40 }) +
  line(x3, Y[1] - 6, x1 + w1 + 2, Y[1] - 6, "gRPC channel localhost:50051", { labelX: x2 + 40, labelY: Y[1] - 14 }) +
  bx(x3, Y[3], w3, INK, MC) + line(x3 + 40, Y[3] - 28, x3 + 40, Y[2] + 30, "JSON-RPC / streamable-http :8082", { labelX: x3 + 180 }));
