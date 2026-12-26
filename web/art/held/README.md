# 手上拿的東西

檔名就是物品代號。魚、`boot`、`key`、`bottle`、`skewer`、`cookie`、`omelet`、`corn`、`mochi` 和 `internal/life/things.json` 一致；`rod`、`gift`、`shell` 不在那份清單裡。向量，沒有漸層、裁切或 id。由 `art/held/gen.py` 產生，要改請改程式。都是為樂園自己畫的，顏色和形狀照 `show/src/world/things.ts`。

## 放在哪裡

- 原點 `(0, 0)` 是手握住的位置，單位和 `show/src/kit/person.tsx` 的人物一樣（站著約 265 高）。
- 除了 `rod`，viewBox 都是 `-50 -80 100 160`，原點在圖的正中央。`rod` 是 `-20 -180 130 200`。
- `width`／`height` 等於 viewBox 的寬高，縮放比是 1 時：

```ts
const [x, y, w, h] = item === "rod" ? [-20, -180, 130, 200] : [-50, -80, 100, 160];
c.drawImage(picture, handX + x * s, handY + y * s, w * s, h * s);
```

## 疊放順序

先畫東西，再畫那隻手（`person.tsx` 的手是半徑約 13.6 的圓），手指才會蓋在握住的地方。`person.tsx` 裡手上的東西在左邊（靠近觀眾的那隻手）。

- `rod` 往 `+x`（人物面向的那一邊）傾斜。拿在左邊的手時要左右翻轉（`scale(-1 1)`），才不會橫過臉。
- 其他東西不用翻轉。

## 怎麼拿

- 魚多半抓著尾巴、頭朝下；`sunfish`、`boot`、`shell`、`cookie`、`omelet` 和 `mochi` 是托在手上。
- `gift` 提著緞帶圈；`bottle` 握瓶口；`key` 握鑰匙柄；`skewer`、`corn`、`rod` 握下端。
- 黃昏、夜晚沒有另外的檔案，照人物一樣調暗。`moonfish` 的光畫在圖裡。

## 小個子

`small` 身形的手離地約 55，垂下來的東西最多往下 75，會超過腳底一點。要避開的話，這個身形縮成 0.8。
