#!/bin/sh
# Builds the receiver for every system. The same source and the same Go give the same
# files, byte for byte: compare them with SHA256SUMS.
# usage: ./build.sh [folder]   (dist next to this script unless given)
set -eu
here=$(cd "$(dirname "$0")" && pwd)
out=${1:-$here/dist}
mkdir -p "$out"
out=$(cd "$out" && pwd)
work=$(mktemp -d)
trap 'rm -r "$work"' EXIT
cp "$here/main.go" "$here/parents_unix.go" "$here/parents_windows.go" "$work"
cd "$work"
export GOTOOLCHAIN=go1.26.4 GOFLAGS= GOWORK=off GOENV=off GOEXPERIMENT= CGO_ENABLED=0 GOAMD64=v1 GOARM64=v8.0
printf 'module parkcraft-wait\n\ngo 1.26.4\n' > go.mod
for system in darwin linux windows; do
	for chip in arm64 amd64; do
		# Nobody has tried it on Windows for ARM.
		[ $system-$chip != windows-arm64 ] || continue
		name=parkcraft-wait-$system-$chip
		[ $system != windows ] || name=$name.exe
		GOOS=$system GOARCH=$chip go build -trimpath -buildvcs=false -ldflags='-s -w -buildid=' -o "$out/$name" .
	done
done
cd "$out"
if command -v sha256sum >/dev/null; then sum=sha256sum; else sum='shasum -a 256'; fi
$sum parkcraft-wait-*
