#!/bin/sh
# How much larger does the program become? 03-size.sh OUT
# It builds a release without goja, with goja, with the engine of go-go-goja, and with import.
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
# The parts are called, behind a condition: what nobody calls, the linker leaves out.
use() {
  { echo 'package main'; echo 'import ('; echo '"os"'; echo "$1"; echo ')'
    echo 'func init() { if os.Getenv("NEVER") == "" { return }'; echo "$2"; echo '}'; } > cmd/marginalia/extra.go
}
v=v0.10.8-0.20261108231830-9d7ede7027c7
rm -f cmd/marginalia/extra.go
build without
go get github.com/go-go-golems/go-go-goja/pkg/engine@$v github.com/go-go-golems/go-go-goja/pkg/tsscript@$v 2>&1 | tail -1
use '"github.com/dop251/goja"
"github.com/dop251/goja_nodejs/require"' \
  'vm := goja.New(); new(require.Registry).Enable(vm); _, _ = vm.RunString("1")'
build goja
engine='r, _ := engine.NewRuntimeFactoryBuilder().Build(); x, _ := r.NewRuntime(); _, _ = x.Require.Require("a")'
use '"github.com/go-go-golems/go-go-goja/pkg/engine"' "$engine"
build engine
use '"github.com/go-go-golems/go-go-goja/pkg/engine"
"github.com/go-go-golems/go-go-goja/pkg/tsscript"' \
  "$engine; _, _ = tsscript.TransformSource(tsscript.Source{}, tsscript.Options{})"
build import
