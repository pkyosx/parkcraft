#!/bin/bash
# Make the releases that drill.sh installs: deploy/drill/releases.sh <commit> <new folder>
# first and second are the commit under two version numbers. The others are the second one
# with one thing wrong each, as v99.2, and only for the processor of this computer.
set -euo pipefail
cd "$(dirname "$(realpath "$0")")/../.."
commit=$(git rev-parse --verify "$1^{commit}")
mkdir "$2"
out=$(realpath "$2")
work=$(mktemp -d)
processor=$(go env GOARCH)
trap 'git worktree remove --force "$work/next" 2>/dev/null || true; rm -rf -- "$work"' EXIT
git worktree add -q --detach "$work/next" "$commit"
sed -i.old 's/^const parkVersion = ".*"/const parkVersion = "v99.1"/' "$work/next/server/version.go"
git -C "$work/next" -c user.name=drill -c user.email=drill@example.com commit -qam 'The version of a drill'
go run ./cmd/pack -commit "$commit" -out "$out/first" >/dev/null
go run ./cmd/pack -commit "$(git -C "$work/next" rev-parse HEAD)" -out "$out/second" >/dev/null

sums() { # <folder>
	(cd "$1" && sha256sum ./*.tar.gz install.sh | sed 's, \./, ,' >checksums.txt)
}

# changed runs what is on the input in the folder of each package of the second release.
changed() { # <name>
	local script tar title
	script=$(cat)
	mkdir "$out/$1"
	cp "$out/second/install.sh" "$out/$1/"
	for tar in "$out"/second/*-"$processor".tar.gz; do
		title=$(basename "$tar" .tar.gz)
		mkdir "$work/open"
		tar xzf "$tar" -C "$work/open"
		(cd "$work/open/$title" && sed -i s/v99.1/v99.2/ park.json && bash -ec "$script")
		mv "$work/open/$title" "$work/open/${title/v99.1/v99.2}"
		tar cf "$out/$1/${title/v99.1/v99.2}.tar.gz" -I "gzip -1" -C "$work/open" "${title/v99.1/v99.2}"
		rm -r "$work/open"
	done
	sums "$out/$1"
}

# Broken in four places: the settings of the services, the start, what comes after it, the isolation.
changed settings <<<'sed -i "s/^ListenStream=.*/ListenStream=nowhere/" deploy/linux/octopark-script.socket'
changed dead <<<'printf "#!/bin/sh\n[ \"\$1\" != -check-receiver ] || exit 0\nrm -rf /opt/octopark/data/live\necho spoilt >/opt/octopark/data/drill.txt\nexit 1\n" >resort'
cat >"$work/next/server/drill.go" <<-'GO'
	package main

	import (
		"os"
		"slices"
		"time"
	)

	func init() {
		if slices.Contains(os.Args, "-listen") {
			time.AfterFunc(4*time.Second, func() { os.Exit(1) })
		}
	}
GO
(cd "$work/next" && sh receiver/pack.sh && CGO_ENABLED=0 go build -trimpath -buildvcs=false -o "$work/short-lived" ./server)
export short_lived=$work/short-lived
changed late <<<'cp "$short_lived" resort'
changed weak <<<'sed -i "s/^PrivateNetwork=yes/PrivateNetwork=no/" deploy/linux/zzzz-isolation.conf'
changed rules <<<'echo broken >>deploy/linux/nftables.conf'
changed beyond <<<'sed -i "s/\"data_format\":[0-9]*/\"data_format\":99/" park.json'
changed link <<<'ln -s /etc/shadow deploy/linux/link'

cp -R "$out/second" "$out/damaged"
for tar in "$out"/damaged/*.tar.gz; do
	printf x | dd of="$tar" bs=1 seek=100000 conv=notrunc 2>/dev/null
done
# Packages whose names lead out of the folder.
mkdir "$out/outside"
cp "$out/second/install.sh" "$out/outside/"
title=parkcraft-v99.2-linux-$processor
mkdir -p "$work/open/$title" && echo '{"version":"v99.2"}' >"$work/open/$title/park.json" && echo out >"$work/escaped.drill"
tar czPf "$out/outside/$title.tar.gz" -C "$work/open" "$title" --transform "s,^$work/,$title/../../../../../../../../tmp/," "$work/escaped.drill"
rm -r "$work/open"
sums "$out/outside"
echo "$out"
