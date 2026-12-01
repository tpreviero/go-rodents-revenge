#!/usr/bin/env bash
set -euo pipefail

raylib_go_wasm_ref=ebb3be519e5346c09b3a6cca7500ab545f413a69

root=$(cd "$(dirname "$0")/.." && pwd)
out="${1:-$root/dist/web}"
mkdir -p "$out"
out=$(cd "$out" && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

git clone -q https://github.com/BrownNPC/Raylib-Go-Wasm.git "$work/raylib-go-wasm"
git -C "$work/raylib-go-wasm" checkout -q "$raylib_go_wasm_ref"

mkdir "$work/game"
cp -r "$root"/*.go "$root/go.mod" "$root/go.sum" "$root/assets" "$work/game/"
cd "$work/game"
go mod edit \
	-replace github.com/gen2brain/raylib-go/raylib="$work/raylib-go-wasm/raylib" \
	-replace github.com/BrownNPC/Raylib-Go-Wasm/wasm-runtime="$work/raylib-go-wasm/wasm-runtime"
GOOS=js GOARCH=wasm go mod tidy
GOOS=js GOARCH=wasm go build -o "$out/main.wasm" .

rm -rf "$out/rl" "$out/wasm_exec.js"
cp -r "$work/raylib-go-wasm/index/rl" "$work/raylib-go-wasm/index/index.js" "$work/raylib-go-wasm/index/runtime.js" "$out/"
rm -f "$out/rl/README.md"
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" "$root/web/index.html" "$out/"
