#!/bin/sh
# How much larger does the program become? 03-size.sh OUT
# It builds a release without goja, with goja, and with the engine of go-go-goja.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
top=$(git -C "$here" rev-parse --show-toplevel)
mkdir -p "$1"
out=$(cd "$1" && pwd)
export GOWORK=off CGO_ENABLED=0
[ -d "$out/clone" ] || git clone -q "$top" "$out/clone"
cd "$out/clone"
mkdir -p internal/web/embed/public
echo '<!doctype html>' > internal/web/embed/public/index.html
build() {
  nice go build -tags embed -trimpath -ldflags "-s -w" -o "$out/size-$1" ./cmd/marginalia
  stat -c "$1 %s bytes" "$out/size-$1"
}
use() { printf 'package main\n\nimport (\n%s)\n' "$1" > cmd/marginalia/extra.go; }
rm -f cmd/marginalia/extra.go
build without
go get github.com/go-go-golems/go-go-goja/pkg/engine@v0.10.8-0.20261108231830-9d7ede7027c7 2>&1 | tail -1
use '	_ "github.com/dop251/goja"
	_ "github.com/dop251/goja_nodejs/require"
'
build goja
use '	_ "github.com/go-go-golems/go-go-goja/pkg/engine"
'
build engine
