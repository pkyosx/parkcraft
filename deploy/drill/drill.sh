#!/bin/bash
# Install, operate, update, go back, restore and remove a park on a fresh Ubuntu 24.04 that
# is thrown away afterwards. Run as root: ./drill.sh <folder of releases.sh>
set -euo pipefail
releases=$(realpath "$1")
units=/etc/systemd/system
step() { printf '\n== %s %s\n' "$(date +%T)" "$*"; }
wrong() {
	echo "WRONG $*" >&2
	journalctl -u octopark.service --no-pager 2>/dev/null | tail -20 >&2 || true
	exit 1
}
ends() { # <code> <command...>
	local want=$1 got=0
	shift
	"$@" </dev/null >/tmp/said 2>&1 || got=$?
	sed 's/^/    /' /tmp/said
	[ "$got" = "$want" ] || wrong "$* ended with $got, not $want"
}
value() { octopark status --json | python3 -I -c 'import json, sys; print(json.load(sys.stdin)[sys.argv[1]])' "$1"; }
runs() { # <version>
	[ "$(value version)" = "$1" ] || wrong "$(value version) is in place, not $1"
	[ "$(value running)" = True ] || wrong 'the park is off'
	local _
	for _ in $(seq 20); do
		curl -fs --max-time 5 http://127.0.0.1:18742/api/live 2>/dev/null | grep -qF "\"$1\"" && break
		sleep 1
	done
	curl -fs --max-time 5 http://127.0.0.1:18742/api/live | grep -qF "\"$1\"" || wrong "the page does not say $1"
	[ "$(value page)" = True ] || wrong 'the first page is not there'
	/opt/octopark/current/deploy/linux/check-server.sh >/tmp/said || { cat /tmp/said; wrong 'the server is not isolated'; }
	/opt/octopark/current/deploy/linux/check-scripts.sh >/tmp/said || { cat /tmp/said; wrong 'the scripts are not isolated'; }
	[ ! -e /opt/octopark/switching ] && [ ! -e /opt/octopark/data.aside ] || wrong 'a change has left something behind'
}
others() { nft -s list tables | grep -v ' octopark' | while read -r table; do nft -s list $table </dev/null; done; }
same() { others | diff /tmp/others - || wrong 'the firewall rules of somebody else have changed'; }
# What an update that fails must leave as it was, a line for each part.
ours() {
	echo "program   $(basename "$(readlink /opt/octopark/current)") $(sha256sum </opt/octopark/current/resort | cut -c1-16)"
	echo "settings  $(cat $units/octopark*.{service,socket,slice} $units/octopark*/*.conf /etc/octopark/{server,site}.env | sha256sum | cut -c1-16)"
	echo "firewall  $(nft -s list table inet octopark | sha256sum | cut -c1-16)"
	echo "data      $(cat /opt/octopark/data/drill.txt), first match $(sha256sum </opt/octopark/data/live/logs/s1.json | cut -c1-16)"
}
gone() {
	local left
	left=$(find /opt /etc/octopark $units /usr/local/bin /var/lib -maxdepth 2 -name '*octopark*' 2>/dev/null || true)
	[ -z "$left" ] || wrong "still there: $left"
	! nft list table inet octopark >/dev/null 2>&1 || wrong 'our firewall rules are still there'
	! getent passwd | grep '^octopark' || wrong 'an account is still there'
}
install() { bash "$releases/first/install.sh" --from "$releases/$1" --name '海邊的樂園' --admin keeper "${@:2}"; }
as_park() { setpriv --reuid octopark --regid octopark --clear-groups "$@"; }
mark() { as_park bash -c "echo '$1' >/opt/octopark/data/drill.txt"; }
marked() { [ "$(cat /opt/octopark/data/drill.txt)" = "$1" ] || wrong 'the data is not what it was'; }
version_of() { basename "$releases/$1"/parkcraft-*-linux-amd64.tar.gz | sed 's/^parkcraft-//; s/-linux-.*//'; }

[ ! -e /opt/octopark ] || wrong 'there is a park already; use a fresh machine'
nft 'table ip other { chain input { type filter hook input priority 5; policy accept; tcp dport 9 drop; }; }'
others >/tmp/others

step 'packages that are not right: nothing is installed'
for bad in damaged link outside; do
	ends 1 install $bad
	gone
done
[ ! -e /tmp/escaped.drill ] || wrong 'a package wrote outside of its folder'
step 'our own name is refused'
ends 1 bash "$releases/first/install.sh" --from "$releases/first" --name 'Ｏｃｔｏ Park'
gone
step 'a machine without the isolation: everything is taken off again'
ends 1 install weak
gone
same

step 'the first install'
first=$(version_of first)
began=$(date +%s)
# Without the updates by themselves, which would look at the releases on GitHub meanwhile.
ends 0 install first --no-auto-update
echo "    $(($(date +%s) - began)) s with the first match"
runs "$first"
same
find /opt/octopark/data/live/logs -name '*.json' | grep -q . || wrong 'no match was played'
for file in identities.json operator.key admin-helper.json; do
	[ "$(stat -c %a /etc/octopark/$file)" = 600 ] || wrong "others can read $file"
done
for path in /admin/ /keeper/check /events; do
	[ "$(curl -s -o /dev/null -w '%{http_code}' "http://127.0.0.1:18744$path")" != 200 ] || wrong "$path is on the public port"
done
[ "$(ss -Hltn | awk '{print $4}' | grep -E ':1874[0-9]$' | grep -cv '^127\.0\.0\.1:')" = 0 ] || wrong 'a port is open to others'
ends 1 install first

step 'the password of the owner'
ends 1 setsid octopark password
printf 'a long password\na long password\n' | script -qec 'octopark password' /dev/null >/dev/null
login() { curl -s -o /dev/null -w '%{http_code}' -H 'Host: 127.0.0.1:18753' -H 'Origin: http://127.0.0.1:18753' -H 'Content-Type: application/json' -d "{\"name\":\"$1\",\"password\":\"$2\"}" http://127.0.0.1:18743/admin/api/login; }
[ "$(login keeper 'a long password')" = 200 ] || wrong 'the owner cannot log in'
[ "$(login keeper 'another password')" != 200 ] || wrong 'any password will do'

step 'operating it'
is_open() { octopark switches --json | python3 -I -c 'import json, sys; print(next(s["open"] for s in json.load(sys.stdin) if s["id"] == sys.argv[1]))' "$1"; }
ends 0 octopark switches
ends 0 octopark open cheer
[ "$(is_open cheer)" = True ] || wrong 'it is not open'
ends 0 octopark open cheer
ends 1 octopark open nothing
ends 1 octopark open talk
ends 1 octopark open guest-talk
ends 0 octopark open guest-sign-up
[ "$(is_open guest-sign-up)" = True ] || wrong 'an AI cannot do what an owner can'
ends 0 octopark console summary
ends 0 octopark console sign-ups/pause '{}'
ends 0 octopark console sign-ups/resume '{}'
ends 1 octopark console nothing
ends 1 octopark console entrants/nobody/unblock '{}'
ends 1 octopark console ../x
ends 1 octopark console sign-ups/pause '[]'
ends 2 octopark console
ends 0 octopark settings
ends 0 octopark set at_once 3
ends 1 octopark set at_once 999
ends 2 octopark set at_once
ends 0 octopark notice '今晚八點有大賽' --hours 3
ends 0 octopark notice --withdraw
ends 0 octopark fireworks
ends 0 octopark tool list_entrants '{}'
ends 1 octopark tool list_entrants nonsense
"$(command -v octopark)" tool issue_keeper '{"role":"scan"}' | python3 -I -c 'import json, sys; assert len(json.load(sys.stdin)["token"]) > 20' || wrong 'no credential for the staff'
for switch in public-entrance guests; do ends 0 octopark open $switch; done
ends 0 octopark emergency
for switch in cheer public-entrance guests guest-sign-up; do
	[ "$(is_open $switch)" = False ] || wrong "$switch is still open"
done
ends 0 octopark emergency
if [ -d /opt/octopark/current/staff ]; then
	ends 0 octopark staff list
	ends 1 octopark staff ready police
	ends 1 octopark staff start police
	[ "$(stat -c '%a %U' /etc/octopark/staff)" = '700 root' ] || wrong 'others can read the credentials of the staff'
	for role in police reviewer; do
		[ "$(id -Gn octopark-$role)" = "octopark-$role" ] || wrong "octopark-$role is in other groups"
	done
	! systemctl is-enabled --quiet octopark-staff@police.service || wrong 'the staff start by themselves'
	reviews() { octopark console reviews | python3 -I -c 'import json, sys; print(json.load(sys.stdin)["on"])'; }
	ends 1 octopark open guest-uploads
	[ "$(reviews) $(is_open guest-uploads)" = 'False False' ] || wrong 'reviews or uploads are open without a reviewer'
	# A reviewer at work needs an account at Claude, so this one only says that it is there.
	staff=/opt/octopark/current/staff/octopark-staff
	mv $staff $staff.real
	printf '#!/bin/sh\n[ "$*" = "ready reviewer" ]\n' >$staff
	chmod 755 $staff
	ends 1 octopark open guest-talk
	ends 0 octopark open guest-uploads
	grep -q 不能再關掉 /tmp/said || wrong 'it does not say that reviews stay on'
	[ "$(reviews) $(is_open guest-uploads)" = 'True True' ] || wrong 'reviews or uploads are not open'
	ends 0 octopark close guest-uploads
	ends 0 octopark open guest-uploads
	! grep -q 程式審核 /tmp/said || wrong 'it opens the reviews twice'
	ends 0 octopark emergency
	[ "$(reviews) $(is_open guest-uploads)" = 'True False' ] || wrong 'uploads are open after an emergency'
	mv $staff.real $staff
else
	ends 1 octopark staff list
fi
looks() { octopark auto-update status --json | python3 -I -c 'import json, sys; print(json.load(sys.stdin)[sys.argv[1]])' "$1"; }
[ "$(looks on)" = False ] || wrong 'it updates by itself although the installer was told not to'
ends 0 octopark auto-update on
[ "$(looks on)" = True ] || wrong 'the updates are not on'
ends 0 octopark auto-update off
[ "$(looks on)" = False ] || wrong 'the updates are not off'
ends 0 octopark auto-update status
ends 2 octopark auto-update nonsense
ends 2 octopark nonsense

step 'name, operator and care line'
setting() { sed -n "s/^$1=//p" "/etc/octopark/$2"; }
ends 0 octopark site --name '山上的樂園' --operator '王小明' --contact 'park@example.com' --care-line 0800-123 --care-emergency 112
[ "$(setting SITE_NAME site.env)" = '"山上的樂園"' ] || wrong 'the name has not changed'
[ "$(setting EXTRA server.env)" = '-care-line 0800-123 -care-emergency 112' ] || wrong 'the care line has not changed'
ends 0 octopark site --care-line 1925
[ "$(setting EXTRA server.env)" = '-care-line 1925 -care-emergency 112' ] || wrong 'another setting has changed as well'
ends 0 octopark site --care-line 1925
ends 0 octopark site
grep -q 王小明 /tmp/said || wrong 'it does not show the operator'
for name in 'Ｏｃｔｏ Park' ' 山' '山"上' "$(printf '山%.0s' $(seq 21))"; do
	ends 1 octopark site --name "$name"
done
ends 1 octopark site --care-line '1 2'
ends 2 octopark site --name
runs "$first"

step 'the questions at the door'
bank() { # <change to the list q>
	python3 -I - "$1" <<-'PY' >/tmp/quiz.json
		import json, sys
		q = [{"id": f"q{n}", "kind": f"k{n % 3}", "ask": "?", "right": "a", "wrong": ["b", "c", "d"], "hint": "h"} for n in range(15)]
		exec(sys.argv[1])
		print(json.dumps(q))
	PY
}
bank ''
ends 0 octopark quiz /tmp/quiz.json
[ "$(stat -c '%a %U %G' /etc/octopark/quiz.json)" = '640 root octopark' ] || wrong 'others can read the questions'
[ "$(setting QUIZ server.env)" = '-quiz /etc/octopark/quiz.json' ] || wrong 'the server does not read them'
cp /etc/octopark/quiz.json /tmp/good.json
for bad in 'q.pop()' 'q[3]["id"] = "q2"' 'q[3]["wrong"].pop()' 'q[3]["wrong"][0] = "a"' 'q[3]["hint"] = ""' '[one.update(kind="k") for one in q]' 'q = {}'; do
	bank "$bad"
	ends 1 octopark quiz /tmp/quiz.json
	cmp /tmp/good.json /etc/octopark/quiz.json || wrong 'the questions are not those of before'
done
echo '[' >/tmp/quiz.json
ends 1 octopark quiz /tmp/quiz.json
ends 1 octopark quiz /tmp/nothing-here
runs "$first"

step 'public, once the proxy does everything right'
openssl req -x509 -newkey rsa:2048 -nodes -days 2 -subj /CN=park.example.com -addext subjectAltName=DNS:park.example.com -keyout /tmp/proxy.key -out /tmp/proxy.crt 2>/dev/null
cp /tmp/proxy.crt /usr/local/share/ca-certificates/drill.crt
update-ca-certificates >/dev/null 2>&1
echo '127.0.0.1 park.example.com' >>/etc/hosts
: >/tmp/how
ends 1 octopark publish https://park.example.com
grep -q 連不上 /tmp/said || wrong 'it does not say that nothing answers'
systemd-run --quiet --unit drill-proxy python3 -I "$(dirname "$(realpath "$0")")/proxy.py" /tmp/proxy.crt /tmp/proxy.key /tmp/how
for _ in $(seq 20); do [ -z "$(ss -Hltn 'sport = :443')" ] || break; sleep 0.5; done
while read -r bad said; do
	echo "$bad" >/tmp/how
	ends 1 octopark publish https://park.example.com
	grep -q "$said" /tmp/said || wrong "it does not name what is wrong: $bad"
	[ -z "$(setting ADDRESSES server.env)" ] || wrong 'it is public all the same'
done <<-'LIST'
	believes 冒充
	nobody X-Forwarded-For
	twice X-Forwarded-Proto
	plain X-Forwarded-Proto
	host 沒有保留
	inside 18744
LIST
: >/tmp/how
ends 1 octopark publish http://park.example.com
ends 1 octopark publish https://park.example.com/park
ends 2 octopark publish
ends 0 octopark publish https://park.example.com
grep -q 192.0.2.10 /tmp/said || wrong 'it does not say who the caller was'
[ "$(setting ADDRESSES server.env)" = '-public-urls https://park.example.com' ] || wrong 'the address is not set'
ends 0 octopark publish https://park.example.com
runs "$first"

step 'settings that do not start: those of before return'
cp /etc/octopark/server.env /tmp/server.env
sed -i 's/^EXTRA=.*/EXTRA=/' /etc/octopark/server.env
sed 's/^EXTRA=.*/EXTRA=-nothing/' /tmp/server.env >/tmp/broken.env
python3 -I - <<-'PY'
	source = open("/opt/octopark/current/deploy/linux/configure.py").read().rpartition("try:\n    main(")[0]
	exec(source)
	before = read(SERVER)
	try:
	    apply({SERVER: (open("/tmp/broken.env", "rb").read(), 0o644, 0)})
	except Trouble as problem:
	    assert "照常在跑" in str(problem), problem
	else:
	    raise SystemExit("it says that it went well")
	assert read(SERVER) == before
PY
cp /tmp/server.env /etc/octopark/server.env
systemctl restart octopark.service
runs "$first"
ends 0 octopark publish --off
[ -z "$(setting ADDRESSES server.env)" ] || wrong 'the address is still set'
systemctl stop octopark.service
ends 0 octopark site --care-line 1926
! systemctl is-active --quiet octopark.service || wrong 'a park that was stopped is running'
ends 1 octopark publish https://park.example.com
systemctl start octopark.service
runs "$first"

step 'what cannot be installed as an update'
mark one
for bad in damaged link outside; do
	ends 21 octopark update --from "$releases/$bad"
done
[ ! -e /tmp/escaped.drill ] || wrong 'a package wrote outside of its folder'
ends 22 octopark update --from "$releases/beyond"
ends 20 octopark update --from /tmp
ends 20 octopark update --from http://127.0.0.1
ends 2 octopark update --now
runs "$first"

step 'an update'
ends 10 octopark update --check --from "$releases/second"
ends 10 octopark update --check --json --from "$releases/second"
python3 -I -c 'import json; a = json.load(open("/tmp/said")); assert a["available"] and a["latest"] == "v99.1", a' || wrong 'the answer in JSON'
exec 7>/run/octopark-manage.lock
flock 7
ends 25 octopark update --from "$releases/second"
exec 7>&-
ends 0 octopark update --from "$releases/second"
runs v99.1
marked one
same
ends 0 octopark update --check --from "$releases/second"
ends 0 octopark update --from "$releases/second"
ends 26 octopark update --from "$releases/first"

step 'versions that do not pass: programs, settings, firewall and data are those of before'
ours >/tmp/ours
ends 1 octopark update --from "$releases/rules"
runs v99.1
for bad in settings dead late weak; do
	case $bad in
	settings) echo '  -- broken: the settings of a service, so the change of the settings fails' ;;
	dead) echo '  -- broken: the program, which spoils the data and ends, so the start fails' ;;
	late) echo '  -- broken: the program, which passes the checks and ends 4 seconds after its start' ;;
	weak) echo '  -- broken: the isolation, so the check after the start fails' ;;
	esac
	ends 23 octopark update --from "$releases/$bad"
	runs v99.1
	marked one
	find /opt/octopark/data/live/logs -name '*.json' | grep -q . || wrong 'matches are lost'
	ours >/tmp/now
	sed 's/^/    before  /' /tmp/ours
	sed 's/^/    after   /' /tmp/now
	diff /tmp/ours /tmp/now || wrong 'something is not as it was'
	same
	echo '    the firewall rules of somebody else are the same as well'
done

step 'back, and forward again'
ends 0 octopark rollback
runs "$first"
marked one
ends 0 octopark rollback
runs v99.1

step 'updates by itself'
memory=/var/lib/octopark-auto-update/state.json
look() { # <folder> <code it is to remember>: what the timer does, as if an hour had passed
	python3 -I -c 'import json, pathlib, sys; f = pathlib.Path(sys.argv[1]); f.exists() and f.write_text(json.dumps(json.loads(f.read_text()) | {"next": 0}))' $memory
	ends 0 octopark auto-update run --from "$releases/$1"
	[ "$(looks code)" = "$2" ] || wrong "it remembers $(looks code), not $2"
}
forget() {
	echo '{}' >$memory
	echo '{}' >/var/lib/octopark-update/last.json
}
echo '  -- a version that the owner has gone back from is left alone'
ends 0 octopark rollback
ends 0 octopark update --from "$releases/second"
ends 0 octopark rollback
look second 10
runs "$first"
forget
look second 0
runs v99.1
marked one
echo '  -- a version that does not pass is tried once'
ours >/tmp/ours
look dead 23
runs v99.1
ours | diff /tmp/ours - || wrong 'something is not as it was'
look dead 10
! grep -q 沒有通過 /tmp/said || wrong 'it has tried the same version again'
same

step 'neither version runs: the park is off and says so, and going back helps'
forget
program=$(realpath /opt/octopark/current/resort)
mv $program $program.real
printf '#!/bin/sh\nexit 1\n' >$program
chmod 755 $program
ends 24 octopark update --from "$releases/dead"
[ "$(value running)" = False ] || wrong 'it says that the park is running'
ends 0 octopark rollback
runs "$first"
marked one
mv $program.real $program
ends 0 octopark rollback
runs v99.1

step 'cut off in the middle of a change, before and after the data was set aside'
now=$(basename "$(readlink /opt/octopark/current)")
other=$(basename "$(readlink /opt/octopark/previous)")
for whole in no yes; do
	systemctl stop octopark.service
	echo "$now" >/opt/octopark/switching
	cp -a /opt/octopark/data /opt/octopark/data.aside
	if [ $whole = yes ]; then
		: >/opt/octopark/data.aside.whole
		mark spoilt
	else
		rm /opt/octopark/data.aside/drill.txt
	fi
	ln -sfnT "versions/$other" /opt/octopark/current
	systemctl start octopark-recover.service
	systemctl start octopark.service
	runs v99.1
	marked one
done

step 'backup and restore, with links that lead out of the folder'
as_park ln -s /etc/shadow /opt/octopark/data/link
file=$(octopark backup)
[ "$(stat -c '%a %U' "$file")" = '600 root' ] || wrong 'others can read the backup'
! tar xzOf "$file" data/link 2>/dev/null | grep -q . || wrong 'the backup followed the link'
mark two
ends 0 octopark restore "$file"
marked one
runs v99.1
mkdir -p /tmp/bad/data && echo bad >/tmp/bad/passwd && ln -s /etc /tmp/bad/data/out
tar cf /tmp/bad.tar -C /tmp/bad data
tar rf /tmp/bad.tar -C /tmp/bad --transform 's,^passwd,data/out/passwd.drill,' passwd
gzip -f /tmp/bad.tar
ends 1 octopark restore /tmp/bad.tar.gz
[ ! -e /etc/passwd.drill ] || wrong 'a backup wrote outside of the data'
echo nothing >/tmp/nothing.tar.gz
ends 1 octopark restore /tmp/nothing.tar.gz
marked one
runs v99.1

step 'taken off, with the data kept'
ends 0 octopark auto-update on
ends 0 octopark uninstall
gone
same
grep -qr '^one$' /var/backups/octopark/removed-*/data/drill.txt || wrong 'the data is lost'
step 'and installed once more'
ends 0 install first
runs "$first"
[ "$(looks on)" = True ] || wrong 'it does not look for new versions by itself'
printf '\nall as it should be\n'
