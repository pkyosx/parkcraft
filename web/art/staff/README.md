# 樂園員工的章魚、裝扮與聖誕帽

| 檔案 | 等級 | 樣子 | 大小 |
|---|---|---|---|
| `junior.png` | 初級 | 藍色章魚，橘色棒球帽 | 97×119 |
| `middle.png` | 中級 | 綠色章魚，草帽 | 97×118 |
| `senior.png` | 高級 | 粉紅章魚，耳機 | 121×116 |
| `santa-hat.svg` | 大家都能戴 | 紅色聖誕帽 | 104×84 |

## 各職位的裝扮

都是疊在章魚上面的 SVG，`viewBox="0 0 130 125"`，左上角對齊章魚圖的左上角，單位是章魚圖的像素，所以可以比章魚寬。哪個職位疊哪幾張寫在 `show/src/world/staff.ts` 的 `DUTIES`，後面的疊在上面。

| 檔案 | 職位 | 疊在 | 大約位置（含外框，左上到右下） |
|---|---|---|---|
| `badge.svg` 徽章 | 警察 | `junior.png` | (27, 76) – (67, 121) |
| `briefcase.svg` 公事包 | 檢察官 | `middle.png` | (58, 91) – (98, 122) |
| `gavel.svg` 木槌 | 法官 | `middle.png` | (67, 50) – (124, 108) |
| `robe.svg` 法袍 | 目前沒有職位用到 | `senior.png` | (22, 79) – (102, 122) |
| `flag.svg` 小旗 | 碼頭接待 | `junior.png` | (71, 36) – (130, 113) |
| `lantern.svg` 提燈 | 夜間管家 | `junior.png` | (77, 74) – (107, 124)，光暈 (63, 67) – (121, 125) |

## 來源

- 三隻章魚：<https://github.com/pkyosx/OffiCraft> 版本 `1d808fc8a7e0ca5abad8debf9513b121d957dddd`，檔案 `themes/officraft-illustrated-noon.theme.json` 的 `avatars.outsource`、`avatars.staff`、`avatars.assistant`。程式庫是 MIT 授權（Copyright (c) 2026 Seth Wang）；圖怎麼畫出來的，檔案裡沒有寫。只做了去背與裁邊，原圖 128×128，放大會糊。
- 聖誕帽與各職位的裝扮：為樂園自己畫的，沒有用外部素材。

## 聖誕帽戴在哪裡

帽子的定位點是帽緣中央，在圖裡的 `(50, 68)`，旋轉也以這一點為中心。

| 戴的人 | 帽寬 | 定位點 | 順時針轉 |
|---|---|---|---|
| `junior.png` | 圖高 × 0.40 | 圖寬 × 0.36，圖高 × 0.10 | -8° |
| `middle.png` | 圖高 × 0.38 | 圖寬 × 0.41，圖高 × 0.09 | 0° |
| `senior.png` | 圖高 × 0.40 | 圖寬 × 0.66，圖高 × 0.09 | 14° |
| 格子世界的居民（圓點、方塊，半徑 r） | r × 1.9 | 中心往上 r × 0.7 | 0° |

## 向量章魚與職業裝扮

`junior.svg`、`middle.svg`、`senior.svg` 是照同名 PNG 描成的向量圖，viewBox 與 PNG 尺寸相同，可直接替換；上面聖誕帽的比例照舊適用。

裝扮檔的 viewBox 一律是 `0 0 160 150`（草圖是 `0 0 130 125`）。原點與比例沒有改：在底圖座標的 `(0, 0)` 畫成 160×150（乘上同一個縮放比）就對齊，只是右邊和下面多了留白。

| 職業 | 疊法（由下往上） |
|---|---|
| 警察 | `junior` + `badge` |
| 檢察官 | `middle` + `briefcase` |
| 法官 | `middle` + `gavel` |
| 碼頭接待 | `junior` + `flag` |
| 夜間管家 | `junior` + `lantern` |

所有裝扮檔相對底圖左上角的平移量都是 `(0, 0)`。`lantern` 是會發光的，夜晚的調暗色要在它之前上。

接圖時底圖改讀 `junior.svg`、`middle.svg`、`senior.svg`。`robe.svg` 和照粉紅章魚擺的木槌 `gavel-senior.svg` 目前沒有職位用到。
