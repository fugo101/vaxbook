#!/bin/sh
# build-wasm.sh DIR: builds the engine for the browser into DIR (absolute, or
# relative to the repo root): engine.wasm, and the wasm_exec.js of the Go
# toolchain that built it, which must match it. The Taskfile (build:wasm) and
# the Dockerfile both run this.
#
# -buildvcs=false keeps the commit out of the file, so its content, and the
# hashed name the web build gives it, change only with the engine, the rule set
# code or Go.
set -eu

dir=$1
cd "$(dirname "$0")/.."
mkdir -p "$dir"
GOOS=js GOARCH=wasm go build -trimpath -buildvcs=false -ldflags="-s -w" -o "$dir/engine.wasm" ./engine/wasm
# install, not cp: the toolchain's file is read-only, and cp would keep that.
install -m 644 "$(go env GOROOT)/lib/wasm/wasm_exec.js" "$dir/wasm_exec.js"
