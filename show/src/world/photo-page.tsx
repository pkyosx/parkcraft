import React, {useEffect, useState} from "react";
import {createRoot} from "react-dom/client";
import {frontOf} from "./address";
import {drawPhoto} from "./photo";
import type {Photo} from "./photo-layout";
import {develop, download, touch} from "./save-photo";
import type {Developed} from "./save-photo";

class Refused extends Error { constructor(readonly status: number) { super(String(status)); } }
async function json(url: string) {
  const answer = await fetch(url);
  if (!answer.ok) throw new Refused(answer.status);
  return answer.json();
}
class Missing extends Error {}
type Shown = Developed & {photo: Photo};

async function open(): Promise<Shown> {
  const photo: Photo = await json(`/api/photos/${location.pathname.split("/")[2] ?? ""}`).catch((error) => { throw error instanceof Refused && error.status === 404 ? new Missing() : error; });
  return {photo, ...await develop(await drawPhoto(photo, await json(`/api/islands/${encodeURIComponent(photo.island)}`)), photo)};
}

async function save(shown: Shown) {
  if (touch && navigator.canShare?.({files: [shown.file]})) {
    try { return await navigator.share({files: [shown.file]}); } catch (error) { if ((error as Error).name === "AbortError") return; }
  }
  download(shown);
}

function Page() {
  const [shown, setShown] = useState<Shown | null>(null), [problem, setProblem] = useState<"gone" | "failed" | null>(null);
  useEffect(() => { open().then((one) => { document.title = `${one.photo.place} · 八爪樂園`; setShown(one); }, (error) => { console.error(error); setProblem(error instanceof Missing ? "gone" : "failed"); }); }, []);
  if (problem) return <div className="note" role="status">
    <h1>{problem === "gone" ? "找不到這張照片" : "照片沒有洗出來"}</h1>
    <p>{problem === "gone" ? "照片過了三十天就會消失，也可能已經被收起來了。" : "等一下再打開一次看看。"}</p>
    <p className="buttons">{problem === "failed" && <button type="button" onClick={() => location.reload()}>再試一次</button>}<a href="/">去樂園看看</a></p>
  </div>;
  if (!shown) return <div className="card empty" role="status"><span>照片沖洗中…</span></div>;
  const {photo, url} = shown;
  return <>
    <img className="card" src={url} width={1600} height={1200} alt={photo.text} />
    <h1>{photo.place}</h1>
    <p>{photo.text}</p>
    <p className="buttons"><button type="button" onClick={() => void save(shown)}>下載照片</button><a href={frontOf(photo)}>去樂園看看</a></p>
    {touch && <p className="hint">也可以長按照片儲存</p>}
  </>;
}
createRoot(document.getElementById("photo")!).render(<Page />);
