#!/bin/sh
set -eu

speakeasy-install-rust

test_dir=$(mktemp -d)
trap 'rm -rf "$test_dir"' EXIT
cd "$test_dir"
mkdir src
# Compile with the generated SDK's Rust requirements and HTTP client.
cat > Cargo.toml <<'TOML'
[package]
name = "sdk-runtime-test"
version = "0.1.0"
edition = "2024"
rust-version = "1.88"

[dependencies]
reqwest = { version = "=0.13.5", default-features = false, features = ["rustls"] }
TOML
echo 'pub fn client() -> reqwest::Client { reqwest::Client::new() }' > src/lib.rs
cargo fmt
cargo fmt --check
cargo check --all-targets
