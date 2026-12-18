#!/usr/bin/env bash
# Run by bazel-contrib's release_ruleset workflow (release.yaml) at the
# release tag, from the repository root, after the Bazel tests pass.
# release_ruleset runs this exact path, so it stays a shell script.
#
# Writes the source archive of the Bazel module tpp_mcp,
# tpp_mcp-<version>.tar.gz, which that workflow attests
# (tpp_mcp-<version>.tar.gz.intoto.jsonl) and attaches to the release, and
# prints the release notes on stdout.
#
# Usage: .github/workflows/release_prep.sh v2.0.1

set -euo pipefail

TAG="$1"
VERSION="${TAG#v}"
if [[ "$TAG" != v* || ! "$VERSION" =~ ^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$ ]]; then
  echo "release tag must look like v1.2.3, got '$TAG'" >&2
  exit 1
fi
REPO="${GITHUB_REPOSITORY:-the-protobuf-project/mcp}"
PREFIX="tpp_mcp-$VERSION"
ARCHIVE="$PREFIX.tar.gz"

# The BCR rejects an archive whose MODULE.bazel names another version.
# (The verify job runs scripts/set-version.ts --check too.)
if ! grep -q "^    version = \"$VERSION\",$" MODULE.bazel; then
  echo "MODULE.bazel does not name version $VERSION; run scripts/set-version.ts first" >&2
  exit 1
fi

# What the module needs, as it is at the tag, and nothing else: go.mod and
# go.sum (go_deps reads them), the protos, the plugin and e2e. Not the
# examples. (protobuf/ includes protobuf/mcppbv1, the go tool's copy of the
# Go package; Bazel builds //protobuf/mcp/v1:mcppbv1_go_proto from the protos.)
# git archive leaves out what is not committed.
git archive --format=tar --prefix="$PREFIX/" HEAD -- \
  MODULE.bazel REPO.bazel BUILD.bazel .bazelignore .bazelversion \
  go.mod go.sum LICENSE NOTICE protobuf/mcp protoc-gen-mcp e2e \
  | gzip -n > "$ARCHIVE"
sha256sum "$ARCHIVE" > "$ARCHIVE.sha256"

cat <<EOF
## mcp $TAG

\`protoc-gen-mcp\` is a kiln plugin that generates MCP (Model Context Protocol)
servers in Go, Rust and C++ from gRPC services. It reads kiln's API graph;
under protoc and buf it runs kiln, so kiln must be installed or \`KILN\` must
name it.

### Install

Homebrew:

\`\`\`sh
brew install the-protobuf-project/tap/protoc-gen-mcp
\`\`\`

Go:

\`\`\`sh
go install github.com/the-protobuf-project/mcp/v2/protoc-gen-mcp@$TAG
\`\`\`

Or download a binary for your platform below.

### Proto options

The mcp.v1 options are on the Buf Schema Registry as
\`buf.build/the-protobuf-project/mcp:$TAG\`.

### Bazel

\`tpp_mcp\` on the Bazel Central Registry:

\`\`\`starlark
bazel_dep(name = "tpp_mcp", version = "$VERSION")
\`\`\`

| Target | What it is |
| - | - |
| \`@tpp_mcp//protoc-gen-mcp\` | the plugin |
| \`@tpp_mcp//protobuf/mcp/v1:mcppbv1_proto\` | the mcp.v1 options and the (mcp.v1.codegen) features |
| \`@tpp_mcp//protobuf/mcp/v1:mcppbv1_go_proto\` | their Go code |

The archive carries SLSA build provenance (\`$ARCHIVE.intoto.jsonl\`):

\`\`\`sh
gh attestation verify $ARCHIVE --repo $REPO --signer-repo bazel-contrib/.github
\`\`\`
EOF
