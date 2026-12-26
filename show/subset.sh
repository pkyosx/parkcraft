cd "$(dirname "$0")"
cat src/*.ts src/*.tsx src/kinds/*.ts src/world/*.ts src/world/*.tsx src/court/*.ts src/court/*.tsx ../court_hearing.go ../web/court.html src/paper/*.ts src/paper/*.tsx src/holiday/feed.ts src/lounge/main.tsx ../web/chat.html src/board/main.tsx ../web/board.html ../web/paper.html ../web/photo.html ../web/index.html ../web/name.js src/kit/scenes.tsx ../web/armies-field.js ../football_table.go ../web/pitch.js ../avatars/football/*.star > font/text.txt
# Photos are signed with the place, also on islands that are not open yet.
node -p 'JSON.parse(fs.readFileSync("../internal/world/world.json", "utf8")).islands.map(({name, cells}) => name + cells.map((cell) => cell.name).join("")).join("")' >> font/text.txt
# Signs in the drawings, for place-pictures.mjs.
grep -rhoE '<text[^>]*>[^<]*' ../web/art --include='*.svg' | sed 's/.*>//' >> font/text.txt
printf '%s' '傷心小棧燈塔占點推算派情報派限制派角落派搶分派布局派記牌派推演派謹慎派隨機組九九算牌派存糧派推崖派守旗隊衝鋒隊遠打隊，。！？：；、·…「」（）％＋－／０１２３４５６７８９一二三四五六七八九十號' >> font/text.txt
uv run --no-project --with fonttools --with brotli pyftsubset font/NotoSansTC.ttf --text-file=font/text.txt --unicodes=U+0020-007E --flavor=woff2 --layout-features='kern,palt,tnum' --output-file=../web/octo-sans.woff2
ls -la ../web/octo-sans.woff2
