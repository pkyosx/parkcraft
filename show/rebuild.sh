#!/bin/bash
# Makes every generated file in web/ again. After a merge, keep either side of those
# files and run this; it also stages them. show.css is written by hand, so merge that one.
# The font source is not in the repository: NOTO_TC=/path/to/NotoSansTC.ttf the first time.
set -euo pipefail
cd "$(dirname "$0")"
mkdir -p font
[ -e font/NotoSansTC.ttf ] || ln -s "${NOTO_TC:?set it to the path of NotoSansTC.ttf}" font/NotoSansTC.ttf
[ node_modules/.package-lock.json -nt package-lock.json ] || npm ci --ignore-scripts
npx tsc --noEmit
bash -e subset.sh
npm run build
for file in show.js show.js.LEGAL.txt octo-sans.woff2 world.js world.js.LEGAL.txt; do
  [ ! -e "../web/$file" ] || git add "../web/$file"
done
