#!/bin/sh
# Builds the receiver, compares it with dist/SHA256SUMS and packs it for the server.
# Nothing of an earlier run is left when it fails.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
rm -f "$here"/dist/parkcraft-wait-*
work=$(mktemp -d)
trap 'rm -r "$work"' EXIT
"$here/build.sh" "$work" >"$work/SHA256SUMS"
if ! diff "$here/dist/SHA256SUMS" "$work/SHA256SUMS"; then
	echo 'The receiver is not what dist/SHA256SUMS says. Nothing was packed.' >&2
	exit 1
fi
for file in "$work"/parkcraft-wait-*; do
	gzip -9 -n -c "$file" >"$here/dist/$(basename "$file").gz"
done
