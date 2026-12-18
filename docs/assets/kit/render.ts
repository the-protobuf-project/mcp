/**
 * Renders every diagram source in a directory: for each <name>.diagram.ts,
 * writes <name>.svg beside it from the source's default export.
 *
 *   node render.ts docs/assets           write the SVGs
 *   node render.ts docs/assets --check   fail when an SVG is not what its
 *                                        source makes, or leaves its canvas
 *
 * Node 22.18 or newer runs it directly.
 */

import { readdirSync, readFileSync, writeFileSync } from "node:fs";
import { join, resolve } from "node:path";
import { pathToFileURL } from "node:url";
import { outside } from "./diagram.ts";

const [dir, flag] = process.argv.slice(2);
if (!dir || (flag && flag !== "--check")) {
  console.error("usage: node render.ts DIR [--check]");
  process.exit(2);
}
const check = flag === "--check";
const sources = readdirSync(dir).filter((f) => f.endsWith(".diagram.ts")).sort();
if (sources.length === 0) {
  console.error(`no *.diagram.ts in ${dir}`);
  process.exit(2);
}

let failed = false;
for (const source of sources) {
  const target = join(dir, source.replace(/\.diagram\.ts$/, ".svg"));
  let made: unknown;
  try {
    made = (await import(pathToFileURL(resolve(dir, source)).href)).default;
  } catch (error) {
    console.error(`${source}: ${(error as Error).message}`);
    failed = true;
    continue;
  }
  if (typeof made !== "string" || !made.startsWith("<svg")) {
    console.error(`${source}: the default export is not an SVG`);
    failed = true;
    continue;
  }
  for (const problem of outside(made)) {
    console.error(`${source}: ${problem}`);
    failed = true;
  }
  if (check) {
    let have = "";
    try {
      have = readFileSync(target, "utf8");
    } catch {}
    if (have !== made) {
      console.error(`${target} is not what ${source} makes; run: node render.ts ${dir}`);
      failed = true;
    }
  } else {
    writeFileSync(target, made);
    console.log("wrote", target);
  }
}
process.exit(failed ? 1 : 0);
