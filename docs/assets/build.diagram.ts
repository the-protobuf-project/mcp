import { AGENTS, DATA, MESSAGING, SOURCE, INK, box, boxWidth, line, loop, step, svg, text, zone } from "./kit/diagram.ts";
type C = [string, string];
const bw = (c: C) => boxWidth(c[0], c[1]);
const bx = (x: number, cy: number, w: number, hue: typeof INK, c: C) => box(x, cy - 28, w, hue, c[0], c[1]);
// make runs cargo for the Rust bridge, compiles the C++, links, and hands back the server binary.
const names = ["User", "Make", "Cargo", "CXX"];
const cx = [70, 300, 600, 1000];
const rows: [number, number, string][] = [[1, 0, "make"], [1, 2, "cd rust && cargo build --release"]];
const m = (n: number) => 120 + n * 60;
export default svg(1100, 520,
  "The user runs make; make has cargo build the Rust bridge, compiles the C++ sources with the C++ compiler, links them and returns the server binary.",
  names.map((n, i) => box(cx[i] - 50, 20, 100, INK, n)).join("") +
  step(14, m(0), 1) + line(cx[0], m(0), cx[1] - 2, m(0), "make") +
  step(14, m(1), 2) + line(cx[1], m(1), cx[2] - 2, m(1), "cd rust && cargo build --release") +
  step(14, m(2), 3) + text(cx[2] + 10, m(2) + 4, "Cargo: build.rs compiles C++ bridge + proto stubs", "label", "start") +
  step(14, m(3), 4) + text(cx[2] + 10, m(3) + 4, "Cargo: exports cxx headers to rust/target/cxx_include", "label", "start") +
  step(14, m(4), 5) + line(cx[1], m(4), cx[3] - 2, m(4), "Compile main.cc, grpc_server.cc, *.mcp.cc, *.pb.cc") +
  step(14, m(5), 6) + line(cx[1], m(5), cx[3] - 2, m(5), "Link with libtodo_v1_mcp_cpp.a + gRPC + protobuf") +
  step(14, m(6), 7) + line(cx[1] - 2, m(6), cx[0] + 2, m(6), "server binary"));
