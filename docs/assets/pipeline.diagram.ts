// The hero: a .proto with mcp.v1 options goes through kiln or protoc into
// protoc-gen-mcp, which writes MCP servers in Go, Rust and C++ for MCP clients.

import { AGENTS, box, boxWidth, INK, line, SOURCE, svg } from "./kit/diagram.ts";

const proto: [string, string] = [".proto", "mcp.v1 options, features"];
const runners: Array<[name: string, note: string]> = [
  ["kiln --emit=mcp", "sends IR and facts"],
  ["protoc, buf", "the plugin runs kiln"],
];
const plugin: [string, string] = ["protoc-gen-mcp", "reads IR and facts"];
const servers: Array<[name: string, note: string]> = [
  ["*.pb.mcp.go", "Go MCP server"],
  ["*.mcp.rs", "Rust MCP server"],
  ["*.mcp.h, *.mcp.cc", "C++, via a Rust bridge"],
];
const clients: [string, string] = ["MCP clients", "agents, Inspector"];

const gap = 30;
const w1 = boxWidth(...proto);
const w2 = Math.max(...runners.map(([n, o]) => boxWidth(n, o)));
const w3 = boxWidth(...plugin);
const w4 = Math.max(...servers.map(([n, o]) => boxWidth(n, o)));
const w5 = boxWidth(...clients);
const x1 = 20;
const x2 = x1 + w1 + gap;
const x3 = x2 + w2 + gap;
const x4 = x3 + w3 + gap;
const x5 = x4 + w4 + gap;
const width = x5 + w5 + 20;

// Shared centre line, and the rows above and below it.
const mid = 148;
const runnerY = [mid - 40, mid + 40];
const serverY = [mid - 80, mid, mid + 80];

export default svg(
  width,
  296,
  "A .proto with mcp.v1 options goes through kiln or protoc into protoc-gen-mcp, which writes Go, Rust and C++ MCP servers for MCP clients.",
  box(x1, mid - 28, w1, SOURCE, ...proto) +
    runners
      .map(
        ([name, note], i) =>
          line(x1 + w1, mid, x2 - 2, runnerY[i]) +
          box(x2, runnerY[i] - 28, w2, INK, name, note) +
          line(x2 + w2, runnerY[i], x3 - 2, mid),
      )
      .join("") +
    box(x3, mid - 28, w3, INK, ...plugin) +
    servers
      .map(
        ([name, note], i) =>
          line(x3 + w3, mid, x4 - 2, serverY[i]) +
          box(x4, serverY[i] - 28, w4, AGENTS, name, note) +
          line(x4 + w4, serverY[i], x5 - 2, mid),
      )
      .join("") +
    box(x5, mid - 28, w5, INK, ...clients),
);
