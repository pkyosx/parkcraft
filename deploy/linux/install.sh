#!/bin/bash
# Put a version of the park in place, for the first time or as an update. Run as root,
# from this folder:
#   ./install.sh <folder with resort> [--scripts-only]
# --scripts-only sets up the isolated script service without starting the server.
# The version goes into a folder of its own, and switch.sh changes to it as a whole.
# Whoever installs a park uses deploy/install.sh, and `octopark update` from then on.
# It ends with 3 if the version before is in place again, and with 4 if the park is off.
set -euo pipefail
from=$(realpath "$1")
cd "$(dirname "$(realpath "$0")")"

# The park offers a small program for download. A build without it would answer 404.
[ "${2:-}" = --scripts-only ] || "$from/resort" -check-receiver

command -v nft >/dev/null || { apt-get update -q && DEBIAN_FRONTEND=noninteractive apt-get install -y -q nftables; }
for account in octopark octopark-script; do
	id "$account" >/dev/null 2>&1 || useradd --system --no-create-home --shell /usr/sbin/nologin "$account"
done
if [ -d "$from/staff" ]; then
	for role in police reviewer; do
		id "octopark-$role" >/dev/null 2>&1 || useradd --system --no-create-home --shell /usr/sbin/nologin "octopark-$role"
	done
fi
install -d -m 755 /opt/octopark /opt/octopark/versions /opt/octopark/tools /etc/octopark
install -d -m 700 -o octopark -g octopark /opt/octopark/data
# While the old version still runs: rules that do not load must not take it down.
nft -c -f nftables.conf
# The name tells the content, so the same build does not get a second folder and
# another one never writes into it.
parts=(.)
for part in updater staff; do
	[ ! -d "$from/$part" ] || parts+=("$from/$part")
done
content=$({ sha256sum <"$from/resort"; find "${parts[@]}" -type f -print0 | LC_ALL=C sort -z | xargs -0 sha256sum | sed "s| $from/| |"; } | sha256sum | cut -c1-8)
name=$(basename "$from")
[ ! -e "$from/park.json" ] || name=$(python3 -I -c 'import json, sys; print(json.load(open(sys.argv[1]))["version"])' "$from/park.json")
version=$(tr -c 'A-Za-z0-9._\n' - <<<"$name")-$content
if [ ! -e "/opt/octopark/versions/$version" ]; then
	part=$(mktemp -d /opt/octopark/versions/.part-XXXXXX)
	install -m 755 "$from/resort" "$part/resort"
	for file in park.json licences updater staff; do
		[ ! -e "$from/$file" ] || cp -R "$from/$file" "$part/$file"
	done
	install -d "$part/deploy"
	cp -R . "$part/deploy/linux"
	chown -R root:root "$part"
	chmod -R u=rwX,go=rX "$part"
	sync
	mv -T "$part" "/opt/octopark/versions/$version"
fi
[ -e /etc/octopark/identities.json ] || install -m 600 "$from/identities.json" /etc/octopark/identities.json
for file in identities.json admin.json admin-helper.json; do
	[ ! -e "/etc/octopark/$file" ] || chown octopark:octopark "/etc/octopark/$file"
done
# Who runs the park may change these lines; an update only adds what is missing.
settings=/etc/octopark/server.env
[ -e "$settings" ] || install -m 644 /dev/null "$settings"
default() { grep -q "^$1=" "$settings" || printf '%s=%s\n' "$1" "$2" >>"$settings"; }
default LISTEN 127.0.0.1:18742
default CONSOLE '-admin 127.0.0.1:18743 -admin-password /etc/octopark/admin.json -backup-note /etc/octopark/last-backup.json -admin-people admin -admin-helper operator -admin-helper-full'
default KEEPERS '-keepers 127.0.0.1:18745'
default PUBLIC '-public 127.0.0.1:18744'
# The entrance for AIs answers only to these names: -public-urls https://park.example
default ADDRESSES ''
# With questions at the door, AIs from outside can get in: -quiz /etc/octopark/quiz.json
default QUIZ ''
default EXTRA ''

# From here on /etc only leads to the current version.
link() { # <target> <place>
	[ "$(readlink "$2")" = "$1" ] && return
	ln -sfnT "$1" "$2.new" && mv -T "$2.new" "$2"
}
here=/opt/octopark/current/deploy/linux
units=/etc/systemd/system
install -d "$units/octopark.service.d" "$units/octopark-script@.service.d"
link current/resort /opt/octopark/resort
link $here/nftables.conf /etc/octopark/firewall.nft
for unit in octopark.slice octopark.service octopark-firewall.service octopark-script.socket octopark-script@.service; do
	link "$here/$unit" "$units/$unit"
done
link $here/zzzz-server-isolation.conf $units/octopark.service.d/zzzz-server-isolation.conf
link $here/zzzz-isolation.conf $units/octopark-script@.service.d/zzzz-isolation.conf

[ ! -d "$from/staff" ] || install -d -m 700 /etc/octopark/staff
# The tools are those of the last version that passed, unless there are none yet.
tools() {
	local tool
	for tool in switch.sh backup.sh unpack.py octopark; do
		install -m 755 $tool /opt/octopark/tools/$tool.new
		mv -T /opt/octopark/tools/$tool.new /opt/octopark/tools/$tool
	done
	link /opt/octopark/tools/octopark /usr/local/bin/octopark
	install -m 644 octopark-recover.service $units/octopark-recover.service
	# Whether these run is up to whoever runs the park, so they are only put in place.
	for unit in updater/octopark-auto-update.service updater/octopark-auto-update.timer staff/octopark-staff@.service; do
		[ ! -e "$from/$unit" ] || install -m 644 "$from/$unit" "$units/$(basename $unit)"
	done
	systemctl daemon-reload
	systemctl enable --quiet octopark-recover.service
}
[ -x /opt/octopark/tools/switch.sh ] || tools
/opt/octopark/tools/switch.sh recover
/opt/octopark/tools/switch.sh to "$version" ${2:+"$2"}
tools
systemctl enable --quiet octopark-firewall.service octopark-script.socket
[ "${2:-}" = --scripts-only ] || systemctl enable --quiet octopark.service
