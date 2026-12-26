#!/bin/bash
# Pack the games, scripts, runs and finished matches into one dated file and keep
# the newest seven. Run as root: ./backup.sh <folder>
# The file holds match seeds, so only root can read it. Credentials, the addresses of callers,
# also of those who failed the questions at the door, the list of viewers, their guesses, the
# chat, the words kept for flagged reports, the trials of the court, the photos and the letters
# to those who run the park stay out: the page about privacy says how long they are kept.
# Every stored file is replaced in one step or only gets longer, so the server can keep
# running. tar answers 1 if a file changed or went away meanwhile, which is fine unless one
# shrank: tar fills that up with zeros.
set -euo pipefail
umask 077
mkdir -p "$1"
cd "$1"
name=octopark-$(date +%Y%m%d-%H%M%S).tar.gz
trap 'rm -f -- "$name.part" "$name.said"' EXIT
status=0
# The folder belongs to the account of the server, which could put a link in it. So that
# account reads it, and sees no more than it could see anyway.
LC_ALL=C setpriv --reuid octopark --regid octopark --clear-groups --no-new-privs --inh-caps=-all \
	tar cz -C /opt/octopark --exclude='.draft-*' --exclude='data/sources.json' --exclude='data/admin-sessions.json' --exclude='data/desk-codes.json' --exclude='data/live/viewers.json' --exclude='data/live/removed-names.json' --exclude='data/live/guesses.json' --exclude='data/live/chat' --exclude='data/talk' --exclude='data/flags.json' --exclude='data/letters.json' --exclude='data/quiz.json' --exclude='data/court.json' --exclude='data/paper/media' --exclude='data/photos/kept' --exclude='data/photos/day.jsonl' data >"$name.part" 2>"$name.said" || status=$?
if [ "$status" -gt 1 ] || grep -q shrank "$name.said"; then
	cat "$name.said" >&2
	exit 1
fi
tar tzf "$name.part" >/dev/null
mv "$name.part" "$name"
find . -maxdepth 1 -name 'octopark-*.tar.gz' -print | sort -r | tail -n +8 | while read -r old; do
	find "$old" -maxdepth 0 -type f -delete
done
umask 022
printf '{"time":"%s","copied_out":false}\n' "$(date -u +%Y-%m-%dT%H:%M:%SZ)" >/etc/octopark/last-backup.json
echo "$1/$name"
