{{- /* Copyright 2026 The Protobuf Project authors.
       SPDX-License-Identifier: Apache-2.0 */ -}}
{{ .Header }}

fn main() {
    let manifest_dir = std::env::var("CARGO_MANIFEST_DIR").unwrap();
    let gen_root = format!("{manifest_dir}/{{ .GenRoot }}");

    let mut build = cxx_build::bridge("lib.rs");
    build.file(format!("{gen_root}/{{ .McpCcPath }}"));
    build.include(&gen_root).std("c++17");
    build.warnings(false);
    build.flag_if_supported("-Wno-deprecated-declarations");

    // The crate (and usually its target dir) lives inside gen_root, and
    // cxx-build leaves a symlink from each OUT_DIR back to the crate. A
    // symlink-following glob therefore recurses through every OUT_DIR in the
    // target dir, which grows exponentially once a restored cache holds more
    // than one. Walk without following symlinks and skip the crate itself.
    let mut pb_cc = Vec::new();
    let gen_root_dir = std::fs::canonicalize(&gen_root).expect("canonicalize gen_root");
    let crate_dir = std::fs::canonicalize(&manifest_dir).expect("canonicalize manifest dir");
    collect_pb_cc(&gen_root_dir, &crate_dir, &mut pb_cc);
    pb_cc.sort();
    for path in pb_cc {
        let path_str = path.to_string_lossy();
        let is_grpc = path_str.ends_with(".grpc.pb.cc");
        // Only compile gRPC implementation files for service protos.
        // Many support protos generate empty *.grpc.pb.cc units and trigger ranlib "no symbols" warnings.
        let keep = !is_grpc || path_str.ends_with("_service.grpc.pb.cc");
        if keep {
            build.file(&path);
        }
    }

    if let Ok(lib) = pkg_config::Config::new().probe("grpc++") {
        for p in &lib.include_paths {
            build.include(p);
        }
    }
    if let Ok(lib) = pkg_config::Config::new().probe("protobuf") {
        for p in &lib.include_paths {
            build.include(p);
        }
    }

    build.compile("{{ .CrateName }}_bridge");
    pkg_config::Config::new().probe("grpc++").ok();
    pkg_config::Config::new().probe("protobuf").ok();

    let out_dir = std::env::var("OUT_DIR").unwrap();
    let export_dir = std::path::Path::new(&manifest_dir).join("target/cxx_include");
    let cxx_include = std::path::Path::new(&out_dir).join("cxxbridge/include");
    if cxx_include.exists() {
        copy_dir_all(cxx_include.to_str().unwrap(), export_dir.to_str().unwrap()).ok();
        let cxx_h_src = cxx_include.join("rust/cxx.h");
        if cxx_h_src.exists() {
            if let Ok(content) = std::fs::read_to_string(&cxx_h_src) {
                let dst = export_dir.join("rust");
                let _ = std::fs::create_dir_all(&dst);
                let _ = std::fs::write(dst.join("cxx.h"), content);
            }
        }
    }

    println!("cargo:rerun-if-changed=lib.rs");
    println!("cargo:rerun-if-changed=mcp_handler.rs");
}

fn collect_pb_cc(dir: &std::path::Path, skip: &std::path::Path, out: &mut Vec<std::path::PathBuf>) {
    let Ok(entries) = std::fs::read_dir(dir) else {
        return;
    };
    for entry in entries.flatten() {
        let path = entry.path();
        // file_type() does not follow symlinks, so symlinked dirs are never entered.
        let Ok(ty) = entry.file_type() else {
            continue;
        };
        if ty.is_dir() {
            if path != skip {
                collect_pb_cc(&path, skip, out);
            }
        } else if ty.is_file() && path.to_string_lossy().ends_with(".pb.cc") {
            out.push(path);
        }
    }
}

fn copy_dir_all(src: &str, dst: &str) -> std::io::Result<()> {
    std::fs::create_dir_all(dst)?;
    for entry in std::fs::read_dir(src)? {
        let entry = entry?;
        let ty = entry.file_type()?;
        let dst_path = format!("{}/{}", dst, entry.file_name().to_str().unwrap());
        if ty.is_dir() {
            copy_dir_all(entry.path().to_str().unwrap(), &dst_path)?;
        } else {
            std::fs::copy(entry.path(), &dst_path)?;
        }
    }
    Ok(())
}
