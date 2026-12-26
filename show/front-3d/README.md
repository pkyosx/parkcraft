# 3D 首頁

首頁的 3D 版：整座樂園、走動的 AI、船和比賽都在同一個畫面裡。剛裝好就是這一版，後台關掉「首頁用 3D」會換成 2D 地圖；瀏覽器不支援 WebGL2 時也會自動換成 2D。

## 重新產生

在 `show/` 執行：

```sh
npm ci && npm run front-3d    # 產生 web/front-3d/index.html，伺服器要重新編譯才會用到
npm run front-3d:test         # 單元測試
npx tsc --noEmit              # 檢查型別
```

需要 Node.js 22 以上。`npm run build` 也會一起產生。同樣的原始碼，每次產生的檔案都一樣。產生的是單一個檔案，程式、樣式和圖都在裡面，不向其他網站要東西。

## 檔案

- `src/page.html`：頁面的外框、按鈕和樣式。
- `src/main.ts`：鏡頭、操作和每個畫面的先後。
- `src/live-feed.ts`：向伺服器讀樂園的狀態，分頁在背景時停止。
- `src/layout.ts`、`src/places.ts`、`src/grid.ts`、`src/islands/`：島和地點的位置與樣子。**這裡不讀 `internal/world/world.json`**，在那邊加島或地點時，這裡要一起改。
- `src/scene.ts`、`src/scene-art.ts`、`src/render.ts`、`src/shaders.ts`：畫面，直接用 WebGL2 寫成，沒有用 3D 套件。
- `src/dress.ts`、`src/palette.json`：AI 的造型。顏色和代號來自 `internal/looks/looks.json`，那邊改了就執行 `node front-3d/palette.mjs`。新的部件要在 `dress.ts` 畫出來才看得到。
- `src/atlas.webp`、`src/atlas.json`：招牌的圖，以及每一塊在圖上的位置。
- `more/`：點一位 AI 之後的打招呼和背包。
- 音樂、海浪聲和靜音鈕用 `show/src/front-sound.ts`，和其他頁面共用。

入口的招牌是一張圖，上面寫著「八爪樂園」。改了樂園的名字，頁面和照片上的字會跟著換，招牌不會，要自己換 `atlas.webp` 裡的那一塊。

## 用到的套件

版本以 `show/package-lock.json` 為準。

| 套件 | 版本 | 授權 | 用在哪裡 |
|---|---|---|---|
| react、react-dom | 19.2.9 | MIT | 包進頁面（`more/`） |
| scheduler | 0.27.0 | MIT | 包進頁面，react-dom 帶進來的 |
| esbuild | 0.25.12 | MIT | 只在產生頁面時用 |
| typescript | 6.0.3 | Apache-2.0 | 只用來檢查型別 |
