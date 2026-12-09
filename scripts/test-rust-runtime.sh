#!/bin/sh
set -eu

speakeasy-install-rust

test_dir=$(mktemp -d)
trap 'rm -rf "$test_dir"' EXIT
cd "$test_dir"
cargo init --lib --name sdk-runtime-test --edition 2024 --vcs none
# Compile the same HTTP client and rustls feature used by generated SDKs.
cat >> Cargo.toml <<'TOML'
reqwest = { version = "=0.13.5", default-features = false, features = ["rustls"] }
TOML
echo 'pub fn client() -> reqwest::Client { reqwest::Client::new() }' > src/lib.rs
cargo fmt
cargo fmt --check
cargo check --all-targets
