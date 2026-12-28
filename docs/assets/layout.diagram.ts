import { AGENTS, DATA, MESSAGING, SOURCE, INK, box, boxWidth, line, loop, step, svg, text, zone } from "./kit/diagram.ts";
type C = [string, string];
const bw = (c: C) => boxWidth(c[0], c[1]);
const bx = (x: number, cy: number, w: number, hue: typeof INK, c: C) => box(x, cy - 28, w, hue, c[0], c[1]);
// What the developer writes in src/ and what protoc-gen-mcp and protoc generate.
const A: C = ["grpc_server.h / grpc_server.cc", ""];
const B: C = ["todo_store.h", ""];
const E: C = ["rust/*", "protoc-gen-mcp — Cargo.toml, build.rs, lib.rs, mcp_handler.rs"];
const D: C = ["todo/v1/todo_service.mcp.h/cc", "protoc-gen-mcp — C++ gRPC client"];
const Cp: C = ["todo/v1/*.pb.h/cc · *.grpc.pb.h/cc", "protoc + grpc_cpp_plugin"];
const G: C = ["main.cc · Makefile", "protoc-gen-mcp — entry point + build"];
const F: C = ["rust/mcp_include.h", "protoc-gen-mcp — C++ include for MCP FFI"];
const rw = bw(E), lw = bw(A), xl = 36, xr = 20 + lw + 32 + 150 + 16;
const ry = [88, 168, 248, 328, 408];
export default svg(xr + rw + 36, 500,
  "Your code in src/ is a gRPC service and its store; everything in proto/generated/cpp/ is generated, and the generated MCP adapter calls your service over gRPC.",
  zone(20, 20, lw + 32, 440, "src/ — your code") + zone(xr - 16, 20, rw + 32, 440, "proto/generated/cpp/ — all generated") +
  bx(xl, ry[2], lw, INK, A) + bx(xl, ry[4], lw, INK, B) + line(xl + 40, ry[2] + 28, xl + 40, ry[4] - 30, "uses", { labelX: xl + 70 }) +
  bx(xr, ry[0], rw, INK, E) + bx(xr, ry[1], rw, INK, D) + bx(xr, ry[2], rw, INK, Cp) + bx(xr, ry[3], rw, INK, G) + bx(xr, ry[4], rw, INK, F) +
  line(xr + 60, ry[0] + 28, xr + 60, ry[1] - 30, "cxx FFI", { labelX: xr + 100 }) +
  line(xr, ry[1], xl + lw + 2, ry[2] - 10, "gRPC call", { labelX: xl + lw + 80, labelY: ry[1] + 14 }) +
  line(xr, ry[3], xl + lw + 2, ry[2] + 10, "includes", { labelX: xl + lw + 80, labelY: ry[3] - 4 }) +
  line(xr + 60, ry[3] + 28, xr + 60, ry[4] - 30, "includes", { labelX: xr + 118 }));
