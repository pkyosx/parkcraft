import {CARD, PICTURE, dateOf, signature} from "./photo-layout.ts";
import type {Photo} from "./photo-layout";

export const FONT = `"Octo Sans", "Noto Sans TC", "PingFang TC", "Microsoft JhengHei", sans-serif`;
/** What is written on the border. */
export type Caption = Pick<Photo, "place" | "day" | "when">;

/** To wait for before `framePhoto`: a canvas does not wait for the font of the page. */
export const fontFor = (caption: Caption) => Promise.all([400, 700].map((weight) => document.fonts.load(`${weight} 40px "Octo Sans"`, `${caption.place}${dateOf(caption)}`).catch(() => {})));

/** Puts a ready picture into the border of an instant photo, 1600 x 1200. The picture is best `PICTURE.w` x `PICTURE.h`; of any other shape the middle is shown. */
export function framePhoto(picture: HTMLCanvasElement | HTMLImageElement | ImageBitmap, caption: Caption): HTMLCanvasElement {
  const card = Object.assign(document.createElement("canvas"), {width: CARD.w, height: CARD.h}), c = card.getContext("2d")!, {x, y, w, h} = PICTURE;
  const [wide, tall] = "naturalWidth" in picture ? [picture.naturalWidth, picture.naturalHeight] : [picture.width, picture.height], k = Math.max(w / wide, h / tall);
  c.fillStyle = "#fffaf0"; c.fillRect(0, 0, CARD.w, CARD.h);
  c.save(); c.beginPath(); c.roundRect(x, y, w, h, 10); c.clip(); c.imageSmoothingQuality = "high";
  c.drawImage(picture, x + (w - wide * k) / 2, y + (h - tall * k) / 2, wide * k, tall * k);
  c.restore();
  c.strokeStyle = "rgb(35 27 63 / .16)"; c.lineWidth = 2; c.beginPath(); c.roundRect(x, y, w, h, 10); c.stroke();
  const date = dateOf(caption);
  c.textBaseline = "alphabetic";
  c.textAlign = "right"; c.font = `400 42px ${FONT}`; c.fillStyle = "#5a4d78"; c.fillText(date, x + w - 8, y + h + 78);
  const room = w - c.measureText(date).width - 70;
  c.textAlign = "left"; c.font = `700 56px ${FONT}`; c.fillStyle = "#231b3f"; c.fillText(caption.place, x + 8, y + h + 80, room);
  c.font = `400 28px ${FONT}`; c.fillStyle = "#8a7ba8"; c.fillText(signature(location.host), x + 10, y + h + 128);
  return card;
}
