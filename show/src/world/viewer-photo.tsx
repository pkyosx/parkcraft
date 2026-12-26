import React, {useEffect, useRef, useState} from "react";
import {roundLook} from "../soundbutton";
import {fontFor, framePhoto} from "./photo-frame";
import {captionOf} from "./photo-layout";
import {develop, download, touch} from "./save-photo";
import type {Developed} from "./save-photo";
import type {Scene} from "./paint";
import {pictureOf} from "./viewer-picture";

/** `opener` gets the focus back. */
export type Shot = Developed & {opener: HTMLElement};

/** Takes a picture of what can be seen of the map now. With a mouse it is saved at once, for a finger it is shown first. */
export function useViewerPhoto(map: React.RefObject<HTMLCanvasElement | null>, {scene, people, now, place, onShot}: {scene: () => Scene; people: () => {x: number; y: number; size: number}[]; now: () => number; /** The names of the island and the cell. */ place: (string | undefined)[]; onShot: (shot: Shot) => void}) {
  const [said, setSaid] = useState(""), busy = useRef(false);
  useEffect(() => {
    if (!said) return;
    const timer = setTimeout(() => setSaid(""), 6000);
    return () => clearTimeout(timer);
  }, [said]);
  const take = async (opener: HTMLElement) => {
    if (busy.current) return;
    busy.current = true;
    setSaid("");
    try {
      const caption = captionOf(now(), scene().overview.park, ...place), panels = [...map.current!.parentElement!.querySelectorAll(":scope > aside, .heard ul, .follow")].map((one) => one.getBoundingClientRect()).map(({x, y, width: w, height: h}) => ({x, y, w, h}));
      const {canvas, ...taken} = await pictureOf(scene(), panels, people());
      Object.assign(window, {taken});
      await fontFor(caption);
      const photo = await develop(framePhoto(canvas, caption), caption);
      if (touch) onShot({...photo, opener});
      else { download(photo); setTimeout(() => URL.revokeObjectURL(photo.url), 60000); setSaid("照片存好了，在下載資料夾"); }
    } catch (error) { console.error(error); setSaid("這次沒拍成，再按一次看看"); }
    busy.current = false;
  };
  return {take, said};
}

export const CameraButton = ({onTake}: {onTake: (opener: HTMLElement) => void}) => (
  <button type="button" className="camera" aria-label="把眼前的畫面拍成照片" title="拍照" style={roundLook(false)} onClick={(event) => onTake(event.currentTarget)}>
    <svg viewBox="0 0 24 24" width="24" height="24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true"><path d="M3 8.5a2 2 0 0 1 2-2h2.5L9 4h6l1.5 2.5H19a2 2 0 0 1 2 2V17a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z" /><circle cx="12" cy="12.5" r="3.5" /></svg>
  </button>
);

/** The photo in the small window. */
export function ViewerPhoto({shot, onClose}: {shot: Shot; onClose: () => void}) {
  const main = useRef<HTMLButtonElement>(null), {file, url, opener} = shot;
  useEffect(() => { main.current!.focus(); return () => { URL.revokeObjectURL(url); opener.focus(); }; }, [shot]);
  return (
    <section className="shot">
      <img src={url} width={1600} height={1200} alt="剛剛拍的照片" />
      <p>也可以長按照片來存</p>
      <div>
        <button ref={main} type="button" onClick={() => download(shot)}>存圖</button>
        {navigator.canShare?.({files: [file]}) && <button type="button" onClick={() => { navigator.share({files: [file]}).catch(() => {}); }}>分享</button>}
        <button type="button" onClick={onClose}>關閉</button>
      </div>
    </section>
  );
}
