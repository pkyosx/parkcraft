# 全景地圖的檢查

先在這個資料夾裝一次 `playwright-core`（不要提交）：`npm i --no-save playwright-core`。瀏覽器用本機 Playwright 快取裡的 Chromium 1260。先執行 `node ../build-world.mjs`。

- `./with.sh 700 day 75 node check.mjs`：操作檢查。`with.sh` 的參數是居民數、時段、秒數上限；要 700 人以上才有多個區。`check.mjs` 後面可以接訪客名稱（mouse、drag、keys、places、address、cells、reader、touch、zones、labels、full、calm）只跑一部分，分開跑會比較快。
- `./with.sh 1200 dusk 45 node look.mjs <名稱>`：桌面與手機的全景、島、格截圖，放在 `shots/`（先建立資料夾）。
- `node islands.mjs <名稱> <島...>`：整座島的大圖，一次看完每一格。`node way.mjs <名稱> <wide|phone> <島>`：從全景拉近到島的過程。用法同上，前面加 `with.sh`。
- 還沒開放的島要加 `OPEN=<島>` 才進得去，例如 `OPEN=snow`。
- 要測另一份編譯結果時設 `WEB=<資料夾>`；`build-world.mjs` 也用同一個變數決定輸出位置。
- `sh -c './with.sh 1200 dusk 70 node record.mjs <名稱> wide; ./with.sh 1200 night 70 node record.mjs <名稱> phone'`：錄影，放在 `rec/`。
- `node bench.mjs <輸出檔>`：50、100、300、1,200 位居民的每秒張數、下載量與等待時間。負載低於 10 才算數。
- `./go.sh 'Changes|Isl'`：小島的伺服器測試。
- 單元測試：在 `show/` 執行 `node --experimental-strip-types --test src/world/tests/*.test.ts`。

美術的源碼在 `art/islands/`。那裡缺少一些共用檔案，無法單獨匯出；成品在 `web/art/`。
