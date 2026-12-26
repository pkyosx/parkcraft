#!/bin/bash
# Makes every generated file in web/ and admin/ again. After a merge, keep either side of those
# files and run this; it also stages them. show.css is written by hand, so merge that one.
# The font source is not in the repository: NOTO_TC=/path/to/NotoSansTC.ttf the first time.
set -euo pipefail
cd "$(dirname "$0")"
mkdir -p font
[ -e font/NotoSansTC.ttf ] || ln -s "${NOTO_TC:?set it to the path of NotoSansTC.ttf}" font/NotoSansTC.ttf
if [ ! node_modules/.package-lock.json -nt package-lock.json ]; then
  # npm ci empties the folder that a link leads to, which others may be using.
  if [ -L node_modules ]; then
    echo "node_modules 需要重裝，但它是連結，指到 $(readlink node_modules)。重裝會清空那個資料夾，所以先停下來。請只刪掉 show/node_modules 這個連結，再跑一次，就會裝自己的一份。" >&2
    exit 1
  fi
  npm ci --ignore-scripts
fi
npx tsc --noEmit
bash -e subset.sh
npm run build
for file in show.js show.js.LEGAL.txt octo-sans.woff2 world.js world.js.LEGAL.txt postcards.js paper.js court.js photo.js photo.js.LEGAL.txt chat.js chat.js.LEGAL.txt board.js board.js.LEGAL.txt grid.js grid.js.LEGAL.txt; do
  [ ! -e "../web/$file" ] || git add "../web/$file"
done
git add ../admin/people-map.js ../admin/people-map.js.LEGAL.txt ../web/front-3d/index.html
