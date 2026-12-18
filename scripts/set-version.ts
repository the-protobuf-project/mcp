// Stamps a release version into the Bazel module tpp_mcp and protoc-gen-mcp,
// before the release is tagged. The Bazel Central Registry takes the version
// from MODULE.bazel at the tag, and the plugin writes its own version into
// the header of every file it generates (so the golden files of the test
// cases carry it too; run `kiln plugin test --update` in protoc-gen-mcp/
// after stamping). GoReleaser stamps the same version into its binaries
// with -X main.version; `go install` gets the one written here.
//
//   node scripts/set-version.ts 2.0.1           stamp it
//   node scripts/set-version.ts --check 2.0.1   fail unless it is stamped
//
// A release is then:
//
//   node scripts/set-version.ts 2.0.1
//   (cd protoc-gen-mcp && kiln plugin test --update) && just generate
//   git commit -am "release: v2.0.1"
//   git tag v2.0.1 && git push origin HEAD v2.0.1
//
// The tag is vX.Y.Z, the version of the Go module
// github.com/the-protobuf-project/mcp/v2; the release workflow
// (.github/workflows/release.yaml) runs on those tags and publishes every
// channel from it: binaries, the Homebrew cask, the BSR label and tpp_mcp.

import { readFileSync, writeFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const root = join(dirname(fileURLToPath(import.meta.url)), "..");

// Each place that holds the version: a file, a pattern whose first group is
// the text before the version, and how the version is written there.
const places: { file: string; pattern: RegExp; format: (v: string) => string }[] = [
  { file: "MODULE.bazel", pattern: /^(    version = )"[^"]*"/m, format: (v) => `"${v}"` },
  { file: "protoc-gen-mcp/main.go", pattern: /^(var version = )"[^"]*"/m, format: (v) => `"v${v}"` },
];

let args = process.argv.slice(2);
const check = args[0] === "--check";
if (check) args = args.slice(1);
const version = (args[0] ?? "").replace(/^v/, "");
if (!/^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$/.test(version)) {
  console.error(`usage: node scripts/set-version.ts [--check] X.Y.Z[-prerelease]   (got '${args[0] ?? ""}')`);
  process.exit(2);
}

let status = 0;
for (const { file, pattern, format } of places) {
  const path = join(root, file);
  const text = readFileSync(path, "utf8");
  const m = pattern.exec(text);
  if (!m) {
    console.error(`${file}: no line matches ${pattern}`);
    process.exit(1);
  }
  const want = m[1] + format(version);
  if (check) {
    if (m[0] !== want) {
      console.error(`${file} does not name version ${version}: ${m[0]}`);
      status = 1;
    }
  } else {
    writeFileSync(path, text.replace(pattern, () => want));
  }
}
if (!check) console.log(`set tpp_mcp and protoc-gen-mcp to ${version}`);
process.exit(status);
