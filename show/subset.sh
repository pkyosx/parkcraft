cd "$(dirname "$0")"
cat src/*.ts src/*.tsx src/world/*.ts src/world/*.tsx ../web/index.html src/kit/scenes.tsx > font/text.txt
printf '%s' '傷心小棧燈塔占點推算派情報派限制派角落派搶分派布局派記牌派推演派謹慎派隨機組，。！？：；、·…「」（）％＋－／０１２３４５６７８９一二三四五六七八九十號' >> font/text.txt
uv run --no-project --with fonttools --with brotli pyftsubset font/NotoSansTC.ttf --text-file=font/text.txt --unicodes=U+0020-007E --flavor=woff2 --layout-features='kern,palt,tnum' --output-file=../web/octo-sans.woff2
ls -la ../web/octo-sans.woff2
