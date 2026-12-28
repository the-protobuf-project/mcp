import { AGENTS, DATA, MESSAGING, SOURCE, INK, box, boxWidth, line, loop, step, svg, text, zone } from "./kit/diagram.ts";
type C = [string, string];
const bw = (c: C) => boxWidth(c[0], c[1]);
const bx = (x: number, cy: number, w: number, hue: typeof INK, c: C) => box(x, cy - 28, w, hue, c[0], c[1]);
// The project layout: templates to copy, your src/, the Makefile, and the generated tree.
const cell = (name: string, note = ""): C => [name, note];
const tplKids = [cell("grpc_server.h/cc"), cell("todo_store.h")];
const srcKids = [cell("grpc_server.h/cc", "your gRPC service"), cell("todo_store.h", "your data store"), cell("main.cc", "optional override")];
const genKids = [cell("Makefile", "delegates to cpp/"), cell("main.cc", "entry point"), cell("todo/v1/*.pb.h/cc · *.grpc.pb.h/cc"), cell("todo/v1/todo_service.mcp.h/cc"),
  cell("rust/", "Cargo.toml, build.rs, lib.rs, mcp_handler.rs, mcp_include.h")];
const cw = Math.max(...[...tplKids, ...srcKids, ...genKids].map(bw));
const CPP = cell("cpp/", "C++ project"), GEN = cell("proto/generated/cpp/", "generated sources only");
const TPL = cell("template/", "C++ reference templates"), SRC = cell("src/", "USER CODE (copy from template/)"), MF = cell("Makefile", "build root, binary outputs here");
const aw = Math.max(bw(CPP), bw(GEN)), bwid = Math.max(bw(TPL), bw(SRC), bw(MF));
const xa = 36, xb = 20 + aw + 32 + 70 + 16, xc = xb + bwid + 16 + 90 + 16;
let y = 20; const zones: string[] = []; const kids: number[][] = [];
const lay = (label: string, list: C[]) => { const y0 = y, ys = list.map((_, i) => y0 + 44 + i * 70 + 28); y = y0 + 44 + list.length * 70 + 8; zones.push(zone(xc - 16, y0, cw + 32, y - y0 - 8, label)); list.forEach((c, i) => zones.push(bx(xc, ys[i], cw, INK, c))); kids.push(ys); y += 20; };
lay("template/ — C++ only", tplKids); lay("src/ — pure C++", srcKids); lay("proto/generated/cpp/", genKids);
const avg = (a: number[]) => a.reduce((s, v) => s + v, 0) / a.length;
const yT = avg(kids[0]), yS = avg(kids[1].slice(0, 2)), yM = yS + 100, yG = avg(kids[2]), yC = yT;
const out = [
  zone(20, yC - 66, aw + 32, yG - yC + 110, "examples/"), bx(xa, yC, aw, INK, CPP), bx(xa, yG, aw, INK, GEN),
  zone(xb - 16, yT - 66, bwid + 32, yM - yT + 110, "cpp/"), bx(xb, yT, bwid, INK, TPL), bx(xb, yS, bwid, INK, SRC), bx(xb, yM, bwid, INK, MF),
  ...kids[0].map((k) => line(xb + bwid, yT, xc - 18, k)), ...kids[1].slice(0, 2).map((k) => line(xb + bwid, yS, xc - 18, k)),
  ...kids[2].map((k) => line(xa + aw, yG, xc - 18, k)), ...zones];
export default svg(xc + cw + 36, y + 10,
  "template/ holds reference C++ to copy into src/, src/ holds your gRPC service and store, and proto/generated/cpp/ holds only generated sources, next to a Makefile that delegates to cpp/.",
  out.join(""));
