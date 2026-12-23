#!/bin/bash
# Install or update ParkCraft on a systemd machine. Run as root, from this folder,
# with the Linux build of the server next to it:
#   ./install.sh <folder with resort and identities.json> [--scripts-only]
# --scripts-only sets up the isolated script service without starting the server.
set -euo pipefail
from=$(realpath "$1")
cd "$(dirname "$(realpath "$0")")"

command -v nft >/dev/null || { apt-get update -q && apt-get install -y -q nftables; }
for account in octopark octopark-script; do
	id "$account" >/dev/null 2>&1 || useradd --system --no-create-home --shell /usr/sbin/nologin "$account"
done
install -d -m 755 /opt/octopark /etc/octopark
install -d -m 700 -o octopark -g octopark /opt/octopark/data
systemctl stop octopark.service 2>/dev/null || true
install -m 755 "$from/resort" /opt/octopark/resort
[ -e /etc/octopark/identities.json ] || install -m 600 -o octopark -g octopark "$from/identities.json" /etc/octopark/identities.json
[ -e /etc/octopark/server.env ] || echo 'LISTEN=127.0.0.1:18742' >/etc/octopark/server.env
install -m 644 nftables.conf /etc/nftables.conf
install -m 644 octopark.slice octopark.service octopark-script.socket octopark-script@.service /etc/systemd/system/
install -D -m 644 zzzz-isolation.conf /etc/systemd/system/octopark-script@.service.d/zzzz-isolation.conf
install -D -m 644 zzzz-server-isolation.conf /etc/systemd/system/octopark.service.d/zzzz-server-isolation.conf
systemctl daemon-reload
systemctl enable --quiet nftables.service octopark-script.socket
systemctl restart nftables.service octopark-script.socket
if [ "${2:-}" != --scripts-only ]; then
	systemctl enable --quiet octopark.service
	systemctl restart octopark.service
fi
