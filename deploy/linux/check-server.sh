#!/bin/bash
# Check that the running server is isolated, from inside its own view of the
# machine: what systemd reports is not proof. Run as root.
set -euo pipefail
pid=$(systemctl show octopark.service -p MainPID --value)
[ "$pid" != 0 ] || { echo 'the server is not running' >&2; exit 1; }
problems=0
expect() { # <what must hold> <command...>
	local what=$1
	shift
	if "$@" >/dev/null 2>&1; then echo "ok    $what"; else echo "WRONG $what"; problems=1; fi
}
inside() { nsenter -t "$pid" -m setpriv --reuid octopark --regid octopark --clear-groups --no-new-privs "$@"; }
refused() { ! inside "$@"; }
mark=$(mktemp /tmp/octopark-mark.XXXXXX)
chmod 644 "$mark"
trap 'rm -f -- "$mark"' EXIT

expect 'control: without isolation the account sees /tmp' setpriv --reuid octopark --regid octopark --clear-groups cat "$mark"
expect 'control: without isolation it sees other programs' setpriv --reuid octopark --regid octopark --clear-groups cat /proc/1/cmdline
expect 'the data can be written' inside test -w /opt/octopark/data
expect 'the credentials can be read' inside test -r /etc/octopark/identities.json
expect '/tmp is its own' refused cat "$mark"
expect 'other programs are hidden' refused cat /proc/1/cmdline
expect 'the second list of programs is hidden' refused cat /dev/.lxc/proc/1/cmdline
expect 'the system is read-only' grep -qE '^[0-9]+ [0-9]+ [^ ]+ [^ ]+ / ro[, ]' "/proc/$pid/mountinfo"
expect 'no more rights can be gained' grep -q '^NoNewPrivs:[[:space:]]*1$' "/proc/$pid/status"
expect 'it has no rights of root' grep -q '^CapBnd:[[:space:]]*0*$' "/proc/$pid/status"
kept_in() { nft list chain inet octopark output | grep 'skuid.*reject' | grep -qw "$(id -u "$1")"; }
for account in octopark octopark-script; do
	expect "the firewall keeps $account from connecting out" kept_in "$account"
done
exit $problems
