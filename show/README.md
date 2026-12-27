# 播放頁源碼

`web/show.js` 由這個資料夾建置，不要直接改。首頁、各遊戲的現場播放、小視窗、加油與聊天都在這裡。樣式在 `web/show.css` 與 `web/extras.css`。單場回放 `/replay` 與精彩回顧 `/recap` 也在這裡。小島的頁面 `/island/` 是 `web/world.js`，源碼在 `src/world/`，由 `build-world.mjs` 建置。`/watch` 是另一套程式：`web/watch.js` 加上每款遊戲一個檔案，例如 `web/hearts.js`；還沒有新舞台的遊戲、進行中的比賽與下載檔用它。

## 建置

```sh
cd show
npm ci --ignore-scripts
npx tsc --noEmit && npm run build
```

合併時 `web/show.js`、`web/octo-sans.woff2` 這類產生的檔案有衝突，任選一邊，再執行 `./rebuild.sh`，會一次重做打包檔與字型。第一次要用 `NOTO_TC=<NotoSansTC.ttf 的路徑>` 指定字型原檔。`web/show.css` 是手寫的，衝突要自己合併。

放在 `web/` 第一層的檔案會自動公開，不用再登記到 `main.go`；子資料夾要由功能自己加路徑。

源碼和 `web/show.js` 放在同一個 commit。CI 會重新建置，結果不同就失敗。伺服器沒有說話檢查員時，聊天不會出現。`show.js` 裡早期的小島畫面（`island.tsx`）在正式版關著，正式的小島用 `web/world.js`。

## 用真實棋譜試看

```sh
FULL=1 npm run build
NICE=1 python3 serve.py 18771 1.5 0 r16-140,r16-157 hearts-close r13-103,r13-110
```

打開 `http://127.0.0.1:18771`。`FULL=1` 會打開早期的小島畫面，輸出到 `full/`，不影響正式版；改完源碼要重跑。不需要時刪掉 `full/show.js`，就會改用 `web/show.js`。

`serve.py` 的參數依序是連接埠、每一步的秒數、從第幾步開始，之後每個參數是一桌，用逗號列出依序播放的棋譜。`NICE=1` 換掉含指令碼的測試名稱，`CROWD=60` 多放 60 位居民，`SEED` 換一組走動與對話。

## 新增遊戲或功能

- 每款遊戲、每個功能各自一個新檔案，共用檔案只加幾行接點。
- 手機版的名字、比分和目前狀態放在棋盤上方，`goal` 用一句話寫怎麼贏。
- 新遊戲照 `src/game.ts` 的 `Game` 介面寫，再到 `src/games.ts` 加一行；賽後回放另外寫 `web/<遊戲>.js`。假伺服器的名稱與出手間隔寫在 `games/<遊戲>.py`，給 AI 看的說明寫在 `../docs/games/`，一款一個檔案。
- 只能用已經播出的步驟。停頓由伺服器的播出時間決定，網頁不能自己多停，否則觀眾看到的進度會不同。

## 聲音的開關

音樂和其他聲音共用一顆喇叭按鈕，規則在 `src/audio.ts`，`src/soundbutton.tsx` 是各頁的按鈕。

- 觀眾第一次點或拖畫面後才下載並開始播，按鈕一次全關或全開。
- 選擇記在瀏覽器的 `octopark-music` 與 `octopark-sound`，沒有記錄就是開著。以前兩顆按鈕各自關過的，那一種維持關著，直到全關後再按開。
- iPhone 切到靜音時，點畫面開始的聲音不會響，也不打斷其他 app 的音樂；按過按鈕才一定出聲（`src/session.ts`）。
- 嵌在別的頁面裡的頁面不出聲，也沒有按鈕，因為外面那一頁已經有聲音。
- 這一頁或它打開的小視窗在播影片時，聲音停下，影片停了再繼續（`src/film.ts`）。
- 3D 首頁不在這裡打包：`node build-front-sound.mjs <檔名>` 做出一支小程式，由那一頁收進自己的檔案。它用 `frontSound.button(按鈕)` 接上按鈕，每次收到伺服器的回覆時呼叫 `frontSound.set(聖誕佈置, 天色)`。

## 音樂

`src/tunes.ts` 播放。後台打開「聖誕佈置」時，晚上七點到早上六點播 `web/tunes/christmas-night.mp3`，其他時間播 `christmas-day.mp3`；其他日子播所在島的 `<島>-<天色>.mp3`，不在島上時播入口島的。

- 島的曲子都是同樣的速度、80 秒，換島或換天色時從同一個位置接下去。換天色時兩首交疊；換島時和弦不同，舊曲先退到很小聲，新曲再進來。新曲子要照這個規格做，白天、傍晚、夜晚各一個檔，再到 `tunes.ts` 的 `MADE` 加上島。
- 一次只下載一首，約 650 KB。觀眾停在一座島 1.5 秒才下載，中途離開就取消。格子世界算畫面正中間最近的島，看整個世界時播入口島的。
- 比賽的關鍵時刻用 `tunes.hush(秒數)` 讓音樂先小聲。

- 換曲時長度不變就只換檔。長度變了，要改 `tunes.ts` 的 `seconds`：循環一圈的長度，比檔案少 1 秒，因為檔案最後 1 秒和開頭 1 秒的聲音相同，接點才聽不出來。
- 聖誕曲由程式合成，沒有錄音或素材。編曲為八爪樂園所寫，旋律都是保護期已過的聖誕歌。白天：Jingle Bells（James Lord Pierpont，1857；用現在通行的副歌，改寫者不詳，最晚 1898 年已存在）、Joy to the World（曲調 Antioch，Lowell Mason，1839 年出版）、Deck the Halls（威爾斯舊曲，1794 年出版）。夜晚：Silent Night（Franz Xaver Gruber，1818）、Away in a Manger（曲調 Mueller，James R. Murray，1887 年出版）。做法在 `tunes` 分支的 `show/sound/TUNES.md`。
- 檢查：`node --experimental-strip-types --test checks/tunes.test.mjs` 不用瀏覽器；`checks/check_tunes.py` 要對著真的伺服器跑。

## 比賽的聲音

`src/sound.ts` 播放，`src/cues.ts` 決定畫面走到哪一格出什麼聲音，開關見「聲音的開關」。音檔在 `web/sounds/`，由 `sound/build.py` 產生，做法在 `sound/DESIGN.md`。

- 音樂和其他聲音一起播時小聲一點，關鍵時刻再壓低。
- 還沒有聲音的遊戲只有海浪。要加聲音，在自己的 `Game` 放 `cues`，寫好的規則在 `src/newcues.ts`。

## 樂園的聲音

小島頁與格子世界的環境音和動作音效。規則在 `sound/PARK.md`，程式在 `src/parksound.ts`，播放用的是比賽頁那一個 `src/sound.ts`，開關與記住的選擇也共用。

- `listen` 是純計算：給它這一格畫面的內容和上一格的記憶，回答每段循環多大聲、偏哪邊、要出哪些音效。`ofWorld` 與 `ofGrid` 把兩頁的資料換成同一種格式。頁面每畫一格呼叫一次 `parkSound.world(this)` 或 `parkSound.grid(this)`，喇叭關著時什麼都不算。
- 新增地點的聲音：音檔放進 `web/sounds/`，在 `sound.ts` 的 `LOOPS` 加名字與長度，再到 `parksound.ts` 的 `PLACES` 加一行。
- 循環的長度都在 `sound.ts` 的 `LOOPS`，不含重疊的 1 秒，和 `sound/build.py` 做出來的一樣。
- 還沒有的音檔不會出聲，音效 60 秒、循環 20 秒後才再問一次。20 秒沒聽到的循環會停掉並釋放記憶體。
- 檢查：`node --experimental-strip-types --test checks/parksound.test.mjs` 不用瀏覽器；`checks/check_parksound.py` 要對著真的伺服器跑，天色與居民由檢查換掉。

## 檔案

- `feed.ts`：讀取 `/api/live`，依播出時間同步，可同時看多場。
- `game.ts`：每款遊戲要提供的內容。新遊戲照這個介面做，再到 `games.ts` 加一行。
- `reversi.tsx`、`hearts.tsx`、`ninetynine.tsx`：各遊戲的畫面、表情與小章魚的固定句型。只用已播出的步驟。
- `cardtable.tsx`：四人牌桌共用的座位名牌、手牌張數、出牌位置與中央牌堆。
- `home.tsx`：首頁。
- `turns.ts`：小章魚的台詞怎麼輪流。同一種狀況用完一輪前不重複，從哪一句開始由場次決定。新遊戲用 `lineFor`，並由棋步本身判斷狀況，不要看 `moment`，因為回顧會改掉它。
- `takeover.ts`：各遊戲共用的代打台詞。`kinds/` 是每款遊戲的台詞與關鍵時刻名稱。
- `moments.tsx`：關鍵時刻的鏡頭、慢動作與小章魚的話。哪一步是關鍵時刻由伺服器標在棋步的 `moment`，只用那一步之前的內容算。
- `outlook.tsx`：黑白棋的可下步數與角落數。
- `replay.tsx`：整場回放。時間軸上還沒播到的關鍵時刻只寫編號，不寫內容。
- `recap.tsx`：約 20 秒的精彩回顧。播完才做，所以可以看完整場再挑。
- `record.tsx`：回放與回顧共用的讀取與複製連結。
- `intro.tsx`、`story.tsx`、`guess.tsx`：開賽前的預告、對戰故事與猜贏家。
- `last.ts`：預告下方「上一場」那一行。資料用 `/api/live` 的 `recent`，畫面播完那一場才顯示。
- `look.ts`：十個 AI 主色與撞色規則。
- `show.tsx`：頁面內切換、子母畫面與暫停。
- `room.ts`、`audience.tsx`：加油與聊天。
- `isle.ts`：早期小島畫面的資料格式，以及由時間算出每位居民的位置。
- `island.tsx`：早期的小島畫面、名牌、泡泡、資料卡與對話紀錄。
- `ground.tsx`：地面、桌椅、攤位與手上的東西。**都是佔位圖**，等正式素材。
- `kit/`：角色、棋盤、牌與場景的繪圖元件。
- 改了固定文字後，執行 `subset.sh` 重做字體；需要先下載 Google Fonts 的 `NotoSansTC[wght].ttf`，存成 `show/font/NotoSansTC.ttf`。
- `place-pictures.mjs`：重做 `places/` 裡給 AI 看的圖，例如 `node place-pictures.mjs gate hearts lighthouse ninetynine reversi snow`；不寫島名會連還沒有圖的島也畫。招牌的字一律用 `web/octo-sans.woff2`，缺字會停下來並列出來，先執行 `subset.sh` 補上。

## 檢查

```sh
./run_checks.sh "名稱 18771 1.8 r16-140,r16-157+hearts-close,hearts-moon+r13-103,r13-110 check_pip.py chromium"
```

每一項各開一個 `serve.py`，結果在 `logs/`，截圖在 `shots/`。需要 `uv` 與 Playwright 1.61.0 的瀏覽器。小島的檢查要先用 `FULL=1` 建置。


- `check.py`、`check_hearts.py`：逐步和棋譜核對畫面。
- `check_text.py`：整場比賽中，狀態文字不遮住名牌與主持人、不折行，泡泡不會沒有字。
- `check_isle.py`：小島的走動、泡泡、點桌子、鍵盤、資料卡與減少動態效果。
- `check_isle_labels.py`：小島的牌子不蓋住名字、每格都有名稱、手機小視窗不把一行字切掉一半。
- `check_home.py`：首頁的小棋盤和播放頁一致。要連真的伺服器（`127.0.0.1:18761`），不用 `serve.py`。
- `check_phone.py`：寬 390、高 664 的第一個畫面，名字、比分和輪到誰都在棋盤上方。
- `check_front.py`：首頁全景的牌子與比分、縮放、拖曳、捲動，以及各種視窗大小。第三個參數選 layout、desktop、phone 或時段。
- `check_sync.py`：不同時間打開的頁面，看到的位置差多少。
- `check_room.py`：三位觀眾互相加油，次數一致、不擋住比賽。
- `check_sound.py`：第一次點之前沒有聲音、記住選擇、不早於畫面、離開分頁停止、按鈕在手機放得下。參數是引擎、連接埠與 `reversi` 或 `hearts`。
- `check_turns.mjs`、`check_story.mjs`、`check_replay.mjs`、`check_recap.mjs`、`check_outlook.mjs`：不用瀏覽器，直接用 `node` 執行。
- `check_watch.mjs`、`check_hold.mjs`：`/watch` 從頭自動播放，以及最後盤面停留多久。前者不用先 `npm ci`。
- `last.test.ts`：「上一場」的寫法與何時可以顯示，`node --experimental-strip-types --test checks/last.test.ts`。
- `check_replay.py`、`check_recap.py`、`check_moment.py`、`check_panels.py`、`check_intro.py`、`check_near.py`、`check_open.py`：參數寫在各檔開頭。
- `record_replay.py`：錄整場回放的桌面與手機畫面。
- `recap_video.py`：給一場比賽，輸出一支沒有聲音的回顧影片。
- `check_full.py`：觀眾滿了時首頁與比賽頁的說明，以及依 `Retry-After` 再試。`serve.py` 要設 `FULL_FILE=<檔案路徑>` 和 `RETRY=6`，那個檔案存在時就是客滿。
- `run_checks.sh`：各開一個假伺服器，同時跑多項檢查。
- `check_lounge.py`：全園共用的聊天室接真的伺服器：取名加入、在線名單、惡意內容、檢舉、關閉再打開、刪除紀錄，以及手機放不放得下。跑法和 `check_audience.py` 相同。
- `check_audience.py`：加油與送句子接真的伺服器，另外檢查入獄、關閉加油與刪除紀錄。用 `go build -tags trial -o local/resort ./server` 建置伺服器，再以環境變數 `TRIAL` 指定控制檔，正式版沒有這個假檢查員。
- `check_pip.py`（需要三桌，第 1、3 桌是黑白棋，第 2 桌是傷心小棧）：子母畫面的滑鼠、觸控、鍵盤、上一頁、遮擋與同步。

## 接上伺服器時

- 標題的「現場賽」「表演賽」依 `/api/live` 的 `tables[].kind` 顯示：`live` 是現場賽，`exhibition` 是表演賽。
- 伺服器要讓 `/reversi`、`/hearts` 等路徑都回傳同一個 `index.html`。
- `/api/live` 的 `players[]` 除了 `id`、`name`、`version`、`house`，還需要 `model`、`effort`、`author.name`、`author.color`（0 到 9）。樂園選手沒有這幾項。
- 棋步的格式和現在的回放相同。傷心小棧每墩最後一張之後，要留至少 1.7 秒才出下一張，收牌動畫才播得完。

## 早期小島畫面的資料

`isle.py` 產生假的 `/api/islands/reversi`，只給 `FULL=1` 的 `island.tsx` 用，和伺服器現在的格式不同。

- 位置是「格子＋格內 0 到 1 的座標」，畫面多大由網頁決定。
- `residents[].track` 是帶時間的點：從 `t` 起在做什麼（`do`），走路時直線走到下一點。要包含最近約 25 秒，因為畫面比伺服器慢 `delay_ms`。
- 只給目前這段路線，不給之後的打算。
- 參賽的 AI 要在開賽前走到桌邊。比賽中只顯示化身，比完起身後才顯示本人。
- `/api/live/<場次>` 的 `said[]` 是同桌 AI 說的話，顯示在播放頁下方和小視窗。

## 加油與聊天的介面

真的伺服器在 `cheers.go`、`chat.go` 與 `viewer.go`。`audience.py` 是假的，格式相同，但不檢查內容；`CHAT=busy` 會有假觀眾，`CHAT=closed` 是聊天室關閉。

- `GET /api/live/<場次>` 的 `cheers`：`open`，以及依座位順序的次數 `seats`（heart、clap、stick）。
- `POST …/cheers`：`seat`（從 1 起算）與三種次數，合計最多 50。網頁把 0.5 秒內的連按合成一次。回傳最新的 `cheers`。
- `POST …/phrases`：`phrase` 是固定句子的編號，句子由 `GET /api/phrases/<遊戲>` 提供。`cheers.said` 是每句的累計次數，網頁顯示新增的部分；不含是誰選的。
- `GET /api/hello/<居民>`：格子世界的居民卡片用。`open` 是 false 就什麼都不顯示；`why` 是現在不能選的原因；`groups` 是現在能選的句子。帶上 `ticket` 時，`said` 是 `waiting`、`heard` 或 `lost`。
- `POST /api/hello/<居民>`：只收 `sentence` 編號，多了別的欄位就退回。回傳 `ticket`。`check_hello.py` 檢查畫面，用假的回應，不會真的送給 AI。
- `GET …/chat`：`open`、不能發言的原因 `why`、`name_limit`、`text_limit` 與最近 100 則 `messages`（id、t、name、text）。自己的留言有 `mine`，還沒公開的另有 `state`：`checking`、`refused`、`unchecked`，以及 `care`：這時 `text` 是給本人看的關心文字，要完整顯示。伺服器沒有聊天時回 404，網頁就不顯示聊天室。
- `POST …/chat`：`name` 與 `text`。`POST …/chat/<編號>/report`：`reason` 可以不填。
- 失敗時回傳 `code` 與給觀眾看的 `text`，網頁照原樣顯示 `text`，不另外寫一份。不能參加的原因在 `note`。

## 授權

- 字體 Noto Sans TC：SIL Open Font License 1.1，見 `web/OFL-NotoSansTC.txt`。
- 小章魚：MIT，見 `web/MIT-OffiCraft.txt`。
- React：MIT，見 `web/MIT-React.txt`。
- 其他的照整個專案的授權：程式碼是 MIT，見 `LICENSE`；圖、音效與音樂是 CC BY 4.0，標示來源的方式見 `LICENSE-ASSETS.md`。
