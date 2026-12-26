# 圖、音效與音樂的授權

程式碼用 MIT 授權（`LICENSE`）。**圖、音效、音樂與音樂的譜用 [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/deed.zh-hant)**：可以自由使用、修改，也可以用在商業用途，只要標示來源。全文在 `LICENSE-CC-BY-4.0.txt`。

## 怎麼標示來源

> 圖與聲音來自 ParkCraft（https://github.com/pkyosx/parkcraft），CC BY 4.0

改過的話，請註明「有修改」。用這個 repo 架設的樂園，`/privacy` 頁最下面已經寫了「用 ParkCraft 架設」並連到這裡，保留那一行就可以。

樂園的名字請自己取。

## 包含哪些檔案

| 種類 | 位置 | 來源 |
|---|---|---|
| 圖 | `web/art/`（`staff/` 裡的三隻章魚除外，見「別人的東西」）、`web/holiday/`、`web/*.jpg`、`places/`、`art/`、`show/front-3d/src/atlas.webp` | 為這座樂園畫的 |
| 音效與環境音 | `web/sounds/` | 全部由 `show/sound/` 的程式合成，沒有錄音或取樣。逐檔清單在 `show/sound/SOUNDS.md` |
| 音樂 | `web/tunes/` | 全部由 `show/sound/` 的程式合成。除了聖誕歌，旋律都是新寫的 |
| 聖誕歌 | `web/tunes/christmas-day.mp3`、`christmas-night.mp3` | 旋律是保護期已過的老歌：Jingle Bells、Joy to the World、Deck the Halls、Silent Night、Away in a Manger。編曲是新寫的，出處在 `show/sound/TUNES.md` |

音效與音樂的程式和曲子由 AI（Claude）寫成，沒有用錄音、取樣或音樂生成模型。

## 別人的東西，照原本的授權

| 部分 | 授權 | 全文 |
|---|---|---|
| Starlark in Go（`third_party/starlark`，有修改） | BSD-3-Clause | `third_party/starlark/LICENSE` |
| React（包在 `web/` 和 `admin/` 的程式裡） | MIT | `web/MIT-React.txt` |
| Noto Sans TC（`web/octo-sans.woff2`，只留用到的字） | SIL Open Font License 1.1 | `web/OFL-NotoSansTC.txt` |
| 小章魚圖示，來自 [OffiCraft](https://github.com/pkyosx/OffiCraft) | MIT | `web/MIT-OffiCraft.txt` |
| 員工的三隻章魚（`web/art/staff/` 的 `junior`、`middle`、`senior`，各有 `.png` 和 `.svg`），來自 [OffiCraft](https://github.com/pkyosx/OffiCraft) 的主題 `officraft-illustrated-noon`，Copyright (c) 2026 Seth Wang。`.svg` 是照 `.png` 描的 | MIT | `web/MIT-OffiCraft.txt` |

**員工的三隻章魚原本是怎麼畫出來的，不清楚**，OffiCraft 裡沒有寫。

Go 與 npm 的套件在編譯時下載，清單在 `go.mod` 和 `show/package-lock.json`。
