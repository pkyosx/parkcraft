#!/bin/bash
# Change the installed version of ParkCraft as a whole: the program together with the
# settings of its services, its isolation and its firewall. Run as root:
#   ./switch.sh to <name> [--scripts-only]   change to /opt/octopark/versions/<name>
#   ./switch.sh back                         change to the version before
#   ./switch.sh recover                      undo a change that was cut off
# /etc holds links that lead through /opt/octopark/current, so moving that one link
# changes everything. If the new version does not pass its checks, the old one returns.
# Run the copy in /opt/octopark/tools: it belongs to no version, so it still works when
# a new version is broken. It ends with 3 if a new version did not pass and the old one is
# in place again, with 4 if the park is off, and with 5 if another change is going on.
set -euo pipefail
park=/opt/octopark
units=/etc/systemd/system
# Names the version to return to, from before a change until its checks have passed.
journal=$park/switching
plain=(octopark.slice octopark.service octopark-firewall.service octopark-script.socket octopark-script@.service)
dropins=(octopark.service.d/zzzz-server-isolation.conf octopark-script@.service.d/zzzz-isolation.conf)

complain() { echo "$1" >&2; return 1; }

now() { [ ! -L "$park/current" ] || basename "$(readlink "$park/current")"; }

whole() { # <name>: is everything there that a version needs?
	[[ $1 =~ ^[A-Za-z0-9][A-Za-z0-9._-]*$ ]] && [ -x "$park/versions/$1/resort" ] || return 1
	local file
	for file in "${plain[@]}" "${dropins[@]##*/}" nftables.conf check-server.sh check-scripts.sh; do
		[ -f "$park/versions/$1/deploy/linux/$file" ] || return 1
	done
}

point() { # <name>: one rename, so there is no moment without a version
	ln -sfnT "versions/$1" "$park/current.new" && mv -T "$park/current.new" "$park/current" && sync
}

# The data as it was when the version before stopped. It is there until the new version has
# passed, and only counts once the second file is there as well.
aside=$park/data.aside
whole_aside=$park/data.aside.whole

set_aside() {
	rm -rf /opt/octopark/data.aside /opt/octopark/data.aside.whole &&
		install -d -m 700 -o octopark -g octopark "$aside" &&
		# By the account of the server, so that a link among the files leads to nothing more.
		setpriv --reuid octopark --regid octopark --clear-groups --no-new-privs cp -a --reflink=auto "$park/data/." "$aside/" &&
		sync && : >"$whole_aside" && sync
}

# A version that does not pass may have written already, so its data goes with it.
data_back() {
	[ -e "$whole_aside" ] || return 0
	if [ -d "$aside" ]; then
		rm -rf /opt/octopark/data &&
			mv -T "$aside" "$park/data" || return 1
	fi
	sync && rm -f /opt/octopark/data.aside.whole && sync
}

stop_all() {
	# The server first: if it lost its scripts, it would record their matches as failed
	# and not play them again.
	systemctl stop octopark.service 2>/dev/null || true
	systemctl stop octopark-script.socket 2>/dev/null || true
	systemctl stop 'octopark-script@*.service' 2>/dev/null || true
	# A program that ends at once uses up how often systemd starts it, and then the start of
	# the version that is put back would be refused.
	systemctl reset-failed octopark.service octopark-script.socket octopark-firewall.service 2>/dev/null || true
	local _
	for _ in $(seq 50); do
		pgrep -u octopark-script >/dev/null || return 0
		sleep 0.2
	done
	complain 'a script process does not end'
}

# systemd has to use the files of this version; links that lead to them are not proof.
in_use() {
	local file unit
	for file in "${plain[@]}"; do
		unit=${file/@./@check.}
		[ "$(realpath "$(systemctl show "$unit" -p FragmentPath --value)")" = "$(realpath "$park/current/deploy/linux/$file")" ] || complain "$file is not the one of this version" || return 1
		[ "$(systemctl show "$unit" -p NeedDaemonReload --value)" = no ] || complain "$file has not been read again" || return 1
	done
	for file in "${dropins[@]}"; do
		unit=${file%%.d/*}
		unit=${unit/@./@check.}
		[[ " $(systemctl show "$unit" -p DropInPaths --value) " == *" $units/$file "* ]] || complain "$file is not in use" || return 1
		[ "$(realpath "$units/$file")" = "$(realpath "$park/current/deploy/linux/${file##*/}")" ] || complain "$file is not the one of this version" || return 1
	done
}

# A server that ends after a few seconds is up while the checks look at it.
lasts() {
	local _ page
	page=http://$(sed -n 's/^LISTEN=//p' /etc/octopark/server.env)/
	for _ in $(seq 20); do
		! curl -fs -o /dev/null --max-time 5 "$page" || break
		sleep 1
	done
	sleep 5
	curl -fs -o /dev/null --max-time 5 "$page" && [ "$(systemctl show octopark.service -p NRestarts --value)" = 0 ] ||
		complain 'the server does not stay up'
}

good() {
	local _ check said
	for check in $([ "$server" = no ] || echo check-server.sh) check-scripts.sh; do
		for _ in $(seq 20); do
			said=$("$park/current/deploy/linux/$check" 2>&1) && continue 2
			sleep 1
		done
		complain "$said" || return 1
	done
	[ "$server" = no ] || lasts
}

# It is called in conditions, where bash goes on after a command that fails. So every
# step is tied to the one before.
change() { # <name> [what to do with the data while everything is off]
	stop_all &&
		${2:-true} &&
		point "$1" &&
		systemctl daemon-reload &&
		in_use &&
		systemctl reload-or-restart octopark-firewall.service &&
		systemctl start octopark-script.socket &&
		{ [ "$server" = no ] || systemctl start octopark.service; } &&
		good
}

# In this order: a copy that is half gone must never count.
finish() {
	rm -f /opt/octopark/data.aside.whole && sync
	rm -f /opt/octopark/switching && sync
	rm -rf /opt/octopark/data.aside
}

# A version that has not passed must not start with the machine either. Without this link
# systemd finds no service of the park, until something is installed again.
nothing() {
	rm -f /opt/octopark/current && sync
	systemctl daemon-reload
}

undo() {
	local old
	old=$(cat "$journal")
	data_back
	if [ -n "$old" ] && whole "$old"; then
		point "$old"
		systemctl daemon-reload
		echo "a change was cut off; $old is in place again"
	else
		nothing
		echo 'a change was cut off, and there is no version to return to; the park stays off until one is installed' >&2
	fi
	finish
}

server=yes
[ "${3:-}" != --scripts-only ] || server=no
exec 9>/run/octopark-switch.lock
flock -w 180 9 || { echo 'another change is going on' >&2; exit 5; }
case "${1:-}" in
to | back)
	# Also after a change that ended with 4: this one may be the way out.
	if [ -e "$journal" ]; then
		stop_all
		undo
	fi
	old=$(now)
	if [ "$1" = back ]; then new=$(basename "$(readlink "$park/previous")"); else new=${2:?name of the version}; fi
	whole "$new" || { echo "$new is not a whole version" >&2; exit 1; }
	nft -c -f "$park/versions/$new/deploy/linux/nftables.conf"
	# Before anything stops: is there room for the data twice?
	[ "$(du -sk "$park/data" | cut -f1)" -lt "$(df --output=avail -k "$park" | tail -1)" ] || { echo 'there is no room to set the data aside' >&2; exit 1; }
	rm -f /opt/octopark/data.aside.whole
	printf '%s\n' "$old" >"$journal"
	sync
	if change "$new" set_aside; then
		[ -z "$old" ] || [ "$old" = "$new" ] || ln -sfnT "versions/$old" "$park/previous"
		finish
		echo "$new is in place"
		exit 0
	fi
	if [ -z "$old" ] || [ "$old" = "$new" ] || ! whole "$old"; then
		stop_all || true
		data_back || true
		nothing
		finish
		echo "$new does not pass its checks, and there is no other version to return to; the park stays off until one is installed" >&2
		exit 4
	fi
	echo "$new does not pass its checks; going back to $old" >&2
	# Without the journal removed, the next start of the machine tries this once more.
	if ! change "$old" data_back; then
		stop_all || true
		echo "$old does not run either" >&2
		exit 4
	fi
	finish
	echo "$old is in place again" >&2
	exit 3
	;;
recover)
	# At boot this runs before anything of the park. Whether the server starts then is
	# up to systemd, so nothing is started here.
	[ ! -e "$journal" ] || undo
	;;
*)
	sed -n '2,12p' "$0"
	exit 2
	;;
esac
