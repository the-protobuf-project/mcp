/**
 * The Protobuf Project diagram kit. TypeScript, no dependencies; Node 22.18 or
 * newer runs it directly.
 *
 * A diagram is a source file next to the SVG it makes,
 * docs/assets/<name>.diagram.ts, whose default export is the SVG text:
 *
 *   import { AGENTS, box, INK, line, SOURCE, svg } from "./kit/diagram.ts";
 *
 *   export default svg(
 *     720,
 *     140,
 *     "A schema is compiled into MCP tools.",
 *     box(20, 40, 200, SOURCE, "library.proto", "the schema you author") +
 *       line(220, 68, 258, 68, "compile") +
 *       box(260, 40, 200, INK, "protoc-gen-mcp") +
 *       line(460, 68, 498, 68) +
 *       box(500, 40, 200, AGENTS, "MCP tools"),
 *   );
 *
 * render.ts writes <name>.svg from it, and with --check fails when the SVG
 * in the repository is not what the source makes.
 *
 * The look follows the website's design guideline: square corners, mono type
 * for anything that is a name from the project, sans for us talking about it,
 * and a hue only where it names a pillar. Every diagram carries its own light
 * and dark colours.
 */

import { mkdirSync, writeFileSync } from "node:fs";
import { dirname } from "node:path";

/** Yellow: the schema you author, and the Embedded pillar. */
export const SOURCE = "#fcc005";
/** Red: the Agents pillar. */
export const AGENTS = "#db4236";
/** Green: the Databases pillar (store, cache). */
export const DATA = "#0f9c58";
/** Blue: the Messaging pillar (service, http, streams). */
export const MESSAGING = "#4186f5";
/** No hue: foundations, tooling, and anything that is not a pillar. */
export const INK = "ink";

/** One of the four hues, or INK. */
export type Hue = typeof SOURCE | typeof AGENTS | typeof DATA | typeof MESSAGING | typeof INK;

const SANS = "Geist,ui-sans-serif,system-ui,-apple-system,'Segoe UI',sans-serif";
const MONO = "'Geist Mono',ui-monospace,SFMono-Regular,Menlo,monospace";

/** The site's neutrals, light first, then dark. */
const CSS = `<style>
.t{font:500 13px ${MONO};fill:#222121}.s{font:400 12px ${SANS};fill:#5c5c5c}
.l{font:400 12px ${MONO};fill:#5c5c5c}.z{font:500 12px ${MONO};letter-spacing:.05em;fill:#5c5c5c}
.node{fill:#fff;stroke-width:2}.ink{stroke:#222121}.inkf{fill:#222121}
.zone{fill:#f4f5f5;stroke:#d0d2d2;stroke-width:1.2;stroke-dasharray:5 5}
.ln{stroke:#222121;stroke-width:1.6;fill:none}.dash{stroke-dasharray:5 5}.ah{fill:#222121}
.st{fill:#222121}.stn{font:600 12px ${MONO};fill:#fff}
@media (prefers-color-scheme:dark){.t{fill:#f4f5f5}.s,.l,.z{fill:#a0a0a0}.node{fill:#151515}
.ink{stroke:#f4f5f5}.inkf{fill:#f4f5f5}.zone{fill:#0a0a0a;stroke:#3a3a3a}
.ln{stroke:#f4f5f5}.ah{fill:#f4f5f5}.st{fill:#f4f5f5}.stn{fill:#0a0a0a}}
</style>`;

const esc = (value: string | number): string =>
  String(value).replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;");

/**
 * Wraps a body in a themed canvas.
 *
 * The label is the one claim the picture makes. It becomes the title and the
 * accessible name, and should be reused as the alt text where it is embedded.
 */
export function svg(width: number, height: number, label: string, body: string): string {
  const open = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${width} ${height}" width="${width}" role="img" aria-label="${esc(label)}">`;
  const marker =
    '<defs><marker id="a" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="7" markerHeight="7" orient="auto-start-reverse"><path class="ah" d="M0 0L10 5L0 10z"/></marker></defs>';
  return `${open}<title>${esc(label)}</title>${CSS}${marker}${body}</svg>\n`;
}

/** Units per character of a name (13px mono) and of a note (12px sans). */
const NAME_ADVANCE = 7.8;
const NOTE_ADVANCE = 6.2;
/** Where a box's text starts, and the space it keeps on the right. */
const TEXT_LEFT = 40;
const TEXT_RIGHT = 8;

/** The narrowest box that holds a name and a note without touching its edge. */
export function boxWidth(name: string, note = ""): number {
  return Math.ceil(TEXT_LEFT + Math.max(name.length * NAME_ADVANCE, note.length * NOTE_ADVANCE) + TEXT_RIGHT);
}

/**
 * Draws a node: a square box with a hue marker, a name, and an optional second
 * line.
 *
 * The name is set in mono, so it should be a name: a repository, a file, a
 * command, a stage. It throws when the text would touch the box's edge; size
 * the box with boxWidth.
 */
export function box(x: number, y: number, width: number, hue: Hue, name: string, note = "", height = 56): string {
  const need = boxWidth(name, note);
  if (need > width) {
    throw new Error(`box "${name}" is ${width} wide; its text needs ${need}`);
  }
  const cy = y + height / 2;
  const ink = hue === INK;
  const stroke = ink ? "" : ` stroke="${hue}"`;
  const fill = ink ? 'class="inkf"' : `fill="${hue}"`;
  return (
    `<rect class="node${ink ? " ink" : ""}" x="${x}" y="${y}" width="${width}" height="${height}"${stroke}/>` +
    `<rect ${fill} x="${x + 18}" y="${cy - 5}" width="10" height="10"/>` +
    `<text class="t" x="${x + 40}" y="${note ? cy - 3 : cy + 4.5}">${esc(name)}</text>` +
    (note ? `<text class="s" x="${x + 40}" y="${cy + 14}">${esc(note)}</text>` : "")
  );
}

/** Where a line's label sits, and whether the line is a secondary path. */
export interface LineOptions {
  /** Dashed, for a return or an optional path. */
  dash?: boolean;
  /** The label's centre, when the midpoint collides with something. */
  labelX?: number;
  /** The label's baseline. */
  labelY?: number;
}

/**
 * Draws an arrow from one point to another: straight when the two are aligned,
 * an S-curve otherwise.
 */
export function line(x1: number, y1: number, x2: number, y2: number, label = "", options: LineOptions = {}): string {
  const mid = (x1 + x2) / 2;
  const straight = y1 === y2 || x1 === x2;
  const d = straight ? `M${x1} ${y1}L${x2} ${y2}` : `M${x1} ${y1}C${mid} ${y1} ${mid} ${y2} ${x2} ${y2}`;
  const labelY = options.labelY ?? (y1 === y2 ? y1 - 8 : (y1 + y2) / 2);
  const path = `<path class="ln${options.dash ? " dash" : ""}" d="${d}" marker-end="url(#a)"/>`;
  if (!label) return path;
  return `${path}<text class="l" x="${options.labelX ?? mid}" y="${labelY}" text-anchor="middle">${esc(label)}</text>`;
}

/**
 * Draws a return path: from (x1, y) down by depth, back across, and up to
 * (x2, y), dashed. Use it under a row of boxes for "repeat".
 */
export function loop(x1: number, x2: number, y: number, depth: number, label = ""): string {
  const d = `M${x1} ${y}C${x1} ${y + depth} ${x2} ${y + depth} ${x2} ${y}`;
  const path = `<path class="ln dash" d="${d}" marker-end="url(#a)"/>`;
  if (!label) return path;
  return `${path}<text class="l" x="${(x1 + x2) / 2}" y="${y + depth * 0.75 + 16}" text-anchor="middle">${esc(label)}</text>`;
}

/** Draws a dashed boundary around the nodes that belong to one system. */
export function zone(x: number, y: number, width: number, height: number, label = ""): string {
  const rect = `<rect class="zone" x="${x}" y="${y}" width="${width}" height="${height}"/>`;
  if (!label) return rect;
  return `${rect}<text class="z" x="${x + 16}" y="${y + 24}">${esc(label.toUpperCase())}</text>`;
}

/** Draws a numbered box. Use it only when the order is real. */
export function step(x: number, y: number, n: number): string {
  return (
    `<rect class="st" x="${x - 11}" y="${y - 11}" width="22" height="22"/>` +
    `<text class="stn" x="${x}" y="${y + 4}" text-anchor="middle">${n}</text>`
  );
}

/** Which of the kit's text styles a free label uses. */
export type TextStyle = "name" | "note" | "label";

/** Draws a free label: a name (mono), a note (sans) or an arrow label (mono, dim). */
export function text(
  x: number,
  y: number,
  value: string,
  style: TextStyle = "note",
  anchor: "start" | "middle" | "end" = "middle",
): string {
  const cls = { name: "t", note: "s", label: "l" }[style];
  return `<text class="${cls}" x="${x}" y="${y}" text-anchor="${anchor}">${esc(value)}</text>`;
}

/**
 * Draws one pill of a mark. Marks keep the rounded pill of the organisation's
 * logo; diagrams do not.
 *
 * The pill is horizontal unless rotated about (pivotX, pivotY). Only 0, 45 and
 * -45 degrees are in the kit.
 */
export function bar(
  x: number,
  y: number,
  width: number,
  height: number,
  hue: Hue,
  rotate: 0 | 45 | -45 = 0,
  pivotX = 128,
  pivotY = 128,
): string {
  const fill = hue === INK ? 'class="ir"' : `fill="${hue}"`;
  const turn = rotate ? ` transform="rotate(${rotate} ${pivotX} ${pivotY})"` : "";
  return `<rect ${fill} x="${x}" y="${y}" width="${width}" height="${height}" rx="${height / 2}"${turn}/>`;
}

/** Wraps pills in a 256 by 256 mark whose INK pills flip with the theme. */
export function logo(name: string, body: string): string {
  const style = "<style>.ir{fill:#222121}@media (prefers-color-scheme:dark){.ir{fill:#f4f5f5}}</style>";
  return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 256 256" role="img"><title>${esc(name)}</title>${style}${body}</svg>\n`;
}

/**
 * Checks that every shape and text of a diagram is inside its canvas. Returns
 * one line per problem; render.ts fails on any.
 */
export function outside(svgText: string): string[] {
  const view = svgText.match(/viewBox="0 0 (\d+(?:\.\d+)?) (\d+(?:\.\d+)?)"/);
  if (!view) return ["no viewBox"];
  const [w, h] = [Number(view[1]), Number(view[2])];
  const problems: string[] = [];
  for (const m of svgText.matchAll(/<rect [^>]*?x="(-?[\d.]+)" y="(-?[\d.]+)" width="([\d.]+)" height="([\d.]+)"(?![^>]*transform)/g)) {
    const [x, y, rw, rh] = m.slice(1, 5).map(Number);
    if (x < 0 || y < 0 || x + rw > w || y + rh > h) problems.push(`rect at ${x},${y} (${rw}x${rh}) leaves the ${w}x${h} canvas`);
  }
  for (const m of svgText.matchAll(/<text [^>]*?x="(-?[\d.]+)" y="(-?[\d.]+)"/g)) {
    const [x, y] = m.slice(1, 3).map(Number);
    if (x < 0 || y < 0 || x > w || y > h) problems.push(`text at ${x},${y} leaves the ${w}x${h} canvas`);
  }
  return problems;
}

/** Writes a file, creating its directory. */
export function save(path: string, content: string): void {
  mkdirSync(dirname(path), { recursive: true });
  writeFileSync(path, content);
  console.log("wrote", path);
}
