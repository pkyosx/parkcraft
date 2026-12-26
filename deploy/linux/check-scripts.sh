#!/bin/bash
# Check that the script service isolates a real script process, from outside: what
# systemd reports is not proof. The process is started like the server does it, and
# plays nothing. Run as root while the service is installed.
set -euo pipefail
program=${1:-/opt/octopark/resort}
problems=0
expect() { # <what must hold> <command...>
	local what=$1
	shift
	if "$@" >/dev/null 2>&1; then echo "ok    $what"; else echo "WRONG $what"; problems=1; fi
}

# An open connection keeps the process waiting for its task. systemd names the process
# after the one that connected.
coproc caller { exec python3 -I -c '
import socket, sys
line = socket.socket(socket.AF_UNIX)
line.settimeout(20)
line.connect("/run/octopark/script.sock")
sys.stdin.readline()
try:
    line.sendall(b"[]")
    line.shutdown(socket.SHUT_WR)
except OSError:
    pass  # it has ended already, and what it said can still be read
while data := line.recv(4096):
    sys.stdout.write(data.decode(errors="replace"))
'; }
me=$caller_PID
exec {ask}>&"${caller[1]}" {answer}<&"${caller[0]}"
trap 'kill "$me" 2>/dev/null || true' EXIT
pid=0
for _ in $(seq 50); do
	unit=$(systemctl list-units --plain --no-legend "octopark-script@*-$me-*.service" | awk '{print $1}')
	[ -z "$unit" ] || pid=$(systemctl show "$unit" -p MainPID --value)
	# Until the program itself runs, this is still systemd, which prepares the isolation.
	[ "$pid" = 0 ] || [ "$(stat -Lc %i "/proc/$pid/exe" 2>/dev/null)" != "$(stat -Lc %i "$program")" ] || break
	pid=0
	sleep 0.1
done
if [ "$pid" = 0 ]; then
	# One that finds a way out itself says so and ends, often before anybody can look at it.
	echo >&"$ask"
	said=$(timeout 25 cat <&"$answer" || true)
	if [[ $said == *failed:* ]]; then echo "WRONG its own checks have stopped it: $said"; else echo 'WRONG no script process has started; are four matches being played?'; fi >&2
	exit 1
fi

status() { grep -qE "^$1:[[:space:]]*$2\$" "/proc/$pid/status"; }
only_the_program() { [ "$(find "/proc/$pid/root/" -type f -printf '/%P\n')" = "$program" ]; }
same_program() { [ "$(sha256sum <"/proc/$pid/exe")" = "$(sha256sum <"$program")" ]; }
# A command that fails says nothing, and nothing must not look like a good answer.
read_only() {
	local mounts
	mounts=$(awk '{print $6}' "/proc/$pid/mountinfo") && [ -n "$mounts" ] && ! grep -qvE '^ro(,|$)' <<<"$mounts"
}
own_network() {
	local its ours
	its=$(readlink "/proc/$pid/ns/net") && ours=$(readlink /proc/1/ns/net) && [ -n "$its" ] && [ -n "$ours" ] && [ "$its" != "$ours" ]
}
no_way_out() {
	local links
	links=$(nsenter -t "$pid" -n ip -o link show) && grep -q ' lo:' <<<"$links" && ! grep ' lo:' -v <<<"$links" | grep -q '[<,]UP[,>]'
}
# The number of a process that has ended can go to another one.
born() { cut -d')' -f2- "/proc/$1/stat" | awk '{print $20}'; }
began=$(born "$pid")
still_there() { [ -n "$began" ] && [ "$(born "$pid")" = "$began" ] && same_program; }

account=$(id -u octopark-script)
expect 'it runs under the account for scripts' status Uid "${account}[[:space:]]+${account}[[:space:]]+${account}[[:space:]]+${account}"
expect 'it runs the installed program' same_program
expect 'the program is the only file it sees' only_the_program
expect 'nothing it sees can be written' read_only
expect 'it has a network of its own' own_network
expect 'nothing is connected to that network' no_way_out
expect 'no more rights can be gained' status NoNewPrivs 1
expect 'it has no rights of root' status CapBnd '0+'
expect 'the calls to the system are filtered' status Seccomp 2
expect 'all this was the same process' still_there

# Now it gets something that is no task. Before it reads one, it tries itself whether it could write,
# connect or start a program, and refuses if it can. Any other answer shows that it could not.
echo >&"$ask"
said=$(timeout 25 cat <&"$answer" || true)
confined() { [[ $said == *failed:* || $said == *done* ]] && [[ $said != *'sandbox is not active'* ]]; }
expect 'its own checks find no way out' confined
[ $problems = 0 ] || printf 'it said: %s\n' "$said" >&2
exit $problems
