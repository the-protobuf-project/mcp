"""Bazel rules for the tests of protoc-gen-mcp.

mcp_compile runs protoc-gen-mcp under protoc on a proto_library, as a build
action. golden_test compares a directory with a golden tree. testdata_links
puts the files of //protobuf/mcp/v1 where the test cases' mcp symlinks point,
since Bazel skips those symlinks (REPO.bazel).
"""

load("@protobuf//bazel/common:proto_info.bzl", "ProtoInfo")

def _mcp_compile_impl(ctx):
    info = ctx.attr.proto[ProtoInfo]
    out = ctx.actions.declare_directory(ctx.label.name)
    args = ctx.actions.args()
    args.add("--plugin=protoc-gen-mcp=" + ctx.executable.plugin.path)
    args.add("--mcp_out=" + out.path)
    for p in ctx.attr.params:
        args.add("--mcp_opt=" + p)
    args.add_all(info.transitive_proto_path, format_each = "-I%s")
    root = info.proto_source_root
    for f in info.direct_sources:
        path = f.path
        if root and root != "." and path.startswith(root + "/"):
            path = path[len(root) + 1:]
        args.add(path)
    ctx.actions.run(
        executable = ctx.executable.protoc,
        arguments = [args],
        inputs = info.transitive_sources,
        tools = [ctx.executable.plugin, ctx.file.kiln],
        outputs = [out],
        # Under protoc the plugin runs kiln for the API graph and the facts.
        env = {"KILN": ctx.file.kiln.path},
        mnemonic = "McpCompile",
        progress_message = "Running protoc-gen-mcp on %{label}",
    )
    return [DefaultInfo(files = depset([out]))]

mcp_compile = rule(
    implementation = _mcp_compile_impl,
    doc = "Runs protoc-gen-mcp under protoc on the direct sources of a proto_library.",
    attrs = {
        "proto": attr.label(mandatory = True, providers = [ProtoInfo]),
        "params": attr.string_list(doc = "The plugin's parameters, one --mcp_opt each."),
        "plugin": attr.label(default = "//protoc-gen-mcp", executable = True, cfg = "exec"),
        "protoc": attr.label(default = "@protobuf//:protoc", executable = True, cfg = "exec"),
        "kiln": attr.label(default = "//protoc-gen-mcp/bazel:kiln", allow_single_file = True, cfg = "exec"),
    },
)

def _golden_test_impl(ctx):
    got = ctx.file.generated
    script = ctx.actions.declare_file(ctx.label.name + ".sh")
    ctx.actions.write(
        output = script,
        is_executable = True,
        content = """#!/usr/bin/env bash
set -euo pipefail
cd "$TEST_SRCDIR/{ws}"
if ! diff -r "{got}" "{want}"; then
  echo "{got} differs from {want}; regenerate the golden files (see BUILD.bazel)" >&2
  exit 1
fi
echo "ok: {got} matches {want}"
""".format(ws = ctx.workspace_name, got = got.short_path, want = ctx.attr.golden_dir),
    )
    runfiles = ctx.runfiles(files = [got] + ctx.files.golden)
    return [DefaultInfo(executable = script, runfiles = runfiles)]

golden_test = rule(
    implementation = _golden_test_impl,
    doc = "Checks that a generated directory holds exactly the golden files.",
    test = True,
    attrs = {
        "generated": attr.label(mandatory = True, allow_single_file = True),
        "golden": attr.label_list(allow_files = True),
        "golden_dir": attr.string(mandatory = True, doc = "The golden tree, from the workspace root."),
    },
)

def _testdata_links_impl(ctx):
    pkg = ctx.label.package
    links = {}
    for d in ctx.attr.dirs:
        for f in ctx.files.mcp:
            links["{}/{}/mcp/v1/{}".format(pkg, d, f.basename)] = f
    for f, name in ctx.attr.tools.items():
        exe = f[DefaultInfo].files_to_run.executable or f.files.to_list()[0]
        links["{}/_tools/{}".format(pkg, name)] = exe
    runfiles = ctx.runfiles(symlinks = links)
    for f in ctx.attr.tools:
        runfiles = runfiles.merge(f[DefaultInfo].default_runfiles)
    return [DefaultInfo(runfiles = runfiles)]

testdata_links = rule(
    implementation = _testdata_links_impl,
    doc = "Runfiles: the mcp.v1 protos at DIR/mcp/v1 for each of dirs, and each tool at _tools/NAME.",
    attrs = {
        "dirs": attr.string_list(),
        "mcp": attr.label_list(allow_files = [".proto"]),
        "tools": attr.label_keyed_string_dict(allow_files = True, cfg = "target"),
    },
)
