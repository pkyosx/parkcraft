#!/bin/bash
# Install a park on Ubuntu 24.04. It asks nothing:
#   curl -fsSL https://github.com/pkyosx/parkcraft/releases/latest/download/install.sh | sudo bash
# Options go after `sudo bash -s --`:
#   --name <name of the park>
#   --admin <name for the console>     admin, unless given
#   --no-auto-update
#   --from <folder or https address>   take the packages from there
#
# Everything is in functions and the last line calls the first, so a download that stops
# halfway does nothing.
set -euo pipefail

releases=https://github.com/pkyosx/parkcraft/releases

fail() {
	echo "✗ $*" >&2
	exit 1
}

look() {
	local id version_id port
	[ "$(id -u)" = 0 ] || fail '請用 sudo 執行。'
	id=$(sed -n 's/^ID=//p' /etc/os-release | tr -d '"')
	version_id=$(sed -n 's/^VERSION_ID=//p' /etc/os-release | tr -d '"')
	[ "$id $version_id" = 'ubuntu 24.04' ] || fail "只支援 Ubuntu 24.04，這台是 $id $version_id。請開一台 Ubuntu 24.04 的虛擬機再裝。"
	case $(uname -m) in
	x86_64) processor=amd64 ;;
	aarch64) processor=arm64 ;;
	*) fail '只支援 Intel／AMD 與 ARM 的 64 位元電腦。' ;;
	esac
	[ -d /run/systemd/system ] || fail '這台沒有用 systemd 開機，可能是容器或 WSL。請改用虛擬機。'
	[ ! -e /opt/octopark ] || fail '已經裝過了。要更新請執行 sudo octopark update；上次沒裝好的話，先執行 sudo octopark uninstall。'
	[ "$(df --output=avail -k /opt | tail -1)" -ge 1048576 ] || fail '/opt 的空間不到 1 GB。'
	for port in 18742 18743 18744 18745; do
		[ -z "$(ss -Hltn "sport = :$port")" ] || fail "連接埠 $port 已經被別的程式使用。用 ss -ltnp 看是哪一個。"
	done
}

needs() {
	local missing=()
	command -v curl >/dev/null || missing+=(curl ca-certificates)
	command -v python3 >/dev/null || missing+=(python3)
	command -v nft >/dev/null || missing+=(nftables)
	[ ${#missing[@]} = 0 ] && return
	echo "安裝需要的套件：${missing[*]}"
	apt-get update -q >/dev/null && DEBIAN_FRONTEND=noninteractive apt-get install -y -q "${missing[@]}" >/dev/null || fail '套件裝不起來，請先確認 apt-get 能用。'
}

# The same as in deploy/linux/octopark: what talks to the network has no rights, and the
# content goes straight into a folder that only root can enter.
fetch() { # <from> <name> <most bytes>
	case $1 in
	https://*)
		setpriv --reuid nobody --regid nogroup --clear-groups --no-new-privs --inh-caps=-all \
			curl -fsSL --proto '=https' --proto-redir '=https' --connect-timeout 20 --max-time 900 --retry 2 "$1/$2" | head -c "$(($3 + 1))" >"$work/$2"
		;;
	*) head -c "$(($3 + 1))" -- "$1/$2" >"$work/$2" ;;
	esac || fail "拿不到 $2，請確認網路，或這個版本是否已經發布。"
	[ "$(stat -c %s "$work/$2")" -le "$3" ] || fail "$2 太大，不是正確的檔案。"
}

undo() {
	local status=$?
	if [ "$placed" = yes ] && [ "$finished" = no ]; then
		echo '沒有裝成功，正在還原……' >&2
		"$work/new/deploy/linux/octopark" uninstall >&2 || true
	fi
	rm -rf -- "$work"
	exit $status
}

secret() { python3 -I -c 'import secrets; print(secrets.token_hex(24))'; }

main() {
	name='我的樂園' admin=admin from='' updates=yes placed=no finished=no
	local sum package version etc=/etc/octopark
	while [ $# -gt 0 ]; do
		case $1 in
		--name | --admin | --from)
			[ -n "${2:-}" ] || fail "$1 後面要有內容。"
			case $1 in
			--name) name=$2 ;;
			--admin) admin=$2 ;;
			--from) from=$2 ;;
			esac
			shift
			;;
		--no-auto-update) updates=no ;;
		*) fail "沒有 $1 這個參數。" ;;
		esac
		shift
	done
	echo '檢查這台電腦……'
	look
	needs
	[[ $admin =~ ^[A-Za-z0-9_-]{1,32}$ && $admin != operator ]] || fail '後台的名字只能用英文、數字、- 和 _，最多 32 個字，也不能是 operator。'
	[ -z "$from" ] || [[ $from == https://* ]] || from=$(realpath -e -- "$from") || fail '找不到 --from 的資料夾；網址只接受 https。'

	work=$(mktemp -d /var/tmp/octopark-install-XXXXXX)
	trap undo EXIT
	echo '下載並核對……'
	fetch "${from:-$releases/latest/download}" checksums.txt 65536
	read -r sum package < <(grep -xE "[0-9a-f]{64}  parkcraft-v[0-9]+(\.[0-9]+){1,3}-linux-$processor\.tar\.gz" "$work/checksums.txt") || fail "這個版本沒有 $processor 的安裝包。"
	version=${package#parkcraft-}
	version=${version%-linux-*}
	fetch "${from:-$releases/download/$version}" "$package" 209715200
	[ "$(sha256sum <"$work/$package" | cut -d' ' -f1)" = "$sum" ] || fail '下載的檔案和核對碼不同，沒有安裝。請再試一次；還是不行就先不要裝。'
	cat >"$work/unpack.py" <<'PY'
#include linux/unpack.py
PY
	python3 -I "$work/unpack.py" "$work/$package" "$work/new" || fail '安裝包的內容不對，沒有安裝。'
	python3 -I "$work/new/deploy/linux/configure.py" check-name "$name" || exit 1

	echo "安裝 $version，並測試隔離……"
	placed=yes
	install -d -m 755 "$etc"
	printf 'SITE_NAME="%s"\nOPERATOR=""\nCONTACT=""\n' "$name" >"$etc/site.env"
	echo "CONSOLE=-admin 127.0.0.1:18743 -admin-password $etc/admin.json -backup-note $etc/last-backup.json -admin-people $admin -admin-helper operator -admin-helper-full" >"$etc/server.env"
	# For `octopark tool`, and for the account that `octopark` uses at the console.
	install -m 600 /dev/null "$etc/identities.json"
	printf '[{"name":"owner","role":"author","token":"%s"}]\n' "$(secret)" >"$etc/identities.json"
	install -m 600 /dev/null "$etc/operator.key"
	secret >"$etc/operator.key"
	"$work/new/resort" -set-admin-password -admin-password "$etc/admin-helper.json" <"$etc/operator.key"
	"$work/new/deploy/linux/install.sh" "$work/new" || fail '樂園沒有通過檢查，原因在上面。這台電腦可能關掉了需要的隔離功能，請改用一般的虛擬機。'
	if [ $updates = yes ] && [ -x /opt/octopark/current/updater/octopark-auto-update ]; then
		octopark auto-update on || echo '自動更新沒有打開，之後可以執行 sudo octopark auto-update on。'
	fi
	finished=yes

	echo '等第一場比賽打完，最多 5 分鐘……'
	for _ in $(seq 150); do
		! played || break
		sleep 2
	done
	played || echo '還沒有比賽打完，請看 journalctl -u octopark。'
	cat <<-TEXT

		✅ 「$name」已啟動（$version）

		在自己的電腦執行這一行，保持開著：
		  ssh -L 18742:127.0.0.1:18742 -L 18753:127.0.0.1:18743 帳號@這台主機
		看樂園：http://127.0.0.1:18742/
		後台：  http://127.0.0.1:18753/admin/ ，名字是 $admin

		後台現在鎖著，請主人自己在終端機設密碼：sudo octopark password
		看所有指令：octopark
		備份和樂園在同一台電腦，請另外複製一份：sudo octopark backup
	TEXT
}

played() { [ -n "$(find /opt/octopark/data/live/logs -name '*.json' -print -quit 2>/dev/null)" ]; }

main "$@"
