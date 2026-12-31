#!/bin/sh
# Builds the programs of this folder: 01-build.sh OUT
# They have a module of their own in OUT, because Marginalia does not contain goja.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
top=$(git -C "$here" rev-parse --show-toplevel)
mkdir -p "$1"
out=$(cd "$1" && pwd)
export GOWORK=off CGO_ENABLED=0
cp -r "$here/spike" "$here/live" "$here/facts" "$top/go.mod" "$top/go.sum" "$out/"
cd "$out"
go mod edit -module=spike -require=github.com/go-go-golems/marginalia@v0.0.0 \
  -replace=github.com/go-go-golems/marginalia="$top"
go get github.com/go-go-golems/go-go-goja/pkg/engine@v0.10.8-0.20261108231830-9d7ede7027c7 \
  github.com/go-go-golems/go-go-goja/pkg/tsscript@v0.10.8-0.20261108231830-9d7ede7027c7 2>&1 | tail -1
for p in spike live facts; do go build -o "run-$p" "$p/main.go"; done
ls run-*
