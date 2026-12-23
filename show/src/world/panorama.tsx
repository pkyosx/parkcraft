import React, {useEffect, useMemo, useRef, useState} from "react";
import {Art} from "./art";
import {limit, overlook, toPark, zoomAt} from "./camera";
import type {Camera, View} from "./camera";
import type {Overview} from "./feed";
import {panorama} from "./map";
import type {At, Sky} from "./map";
import {useGestures} from "./gestures";
import {islandMarks, placeMarks} from "./marks";
import {paintPark} from "./park";

const calm = matchMedia("(prefers-reduced-motion: reduce)");
export type Match = {island: string; table: number; /** What the sign says. */ text: string};
type Props = {
  /** The answer of /api/islands; without it only the picture is shown. */ overview: Overview | null;
  /** The time of day, where it is known before the overview. */ sky?: Sky;
  matches?: Match[]; onIsland: (id: string) => void; onTable?: (table: number) => void;
};
const NOBODY: Overview["islands"] = [];
const CLOSEST = 3.2;

/** The whole park, filling its container: the same picture that the island map starts from. It can be dragged and zoomed. */
export function Panorama({overview, sky = overview?.sky ?? "day", matches = [], onIsland, onTable}: Props) {
  const canvas = useRef<HTMLCanvasElement>(null);
  const labels = useRef<HTMLDivElement>(null);
  const [view, setView] = useState<View | null>(null);
  const [near, setNear] = useState(false);
  const camera = useRef<Camera | null>(null);
  const dirty = useRef(true);
  const art = useMemo(() => new Art(() => { dirty.current = true; }), []);
  const park = useMemo(() => view && panorama(overview?.islands ?? NOBODY, overview?.coming_soon ?? [], view.w / view.h), [overview, view]);
  const shape = park && `${park.w}/${view!.w}/${view!.h}`;
  const home = useMemo(() => park && view && overlook(park, view), [shape]);
  useEffect(() => { camera.current = home; setNear(false); dirty.current = true; }, [home]);
  useEffect(() => {
    const element = canvas.current!;
    const resize = new ResizeObserver(() => {
      const ratio = Math.min(2, devicePixelRatio);
      const {clientWidth: w, clientHeight: h} = element;
      if (!w || !h) return;
      [element.width, element.height] = [Math.round(w * ratio), Math.round(h * ratio)];
      setView({w, h});
    });
    resize.observe(element);
    return () => resize.disconnect();
  }, []);
  useEffect(() => {
    if (!park || !view) return;
    dirty.current = true;
    const c = canvas.current!.getContext("2d")!;
    let request = 0;
    const frame = (now: number) => {
      request = requestAnimationFrame(frame);
      if (!camera.current || calm.matches && !dirty.current) return;
      dirty.current = false;
      const ratio = Math.min(2, devicePixelRatio);
      art.frame();
      c.setTransform(ratio, 0, 0, ratio, 0, 0);
      c.globalAlpha = 1;
      paintPark(c, {camera: camera.current, view, park, overview: {sky, now: overview?.now, islands: overview?.islands ?? NOBODY}, time: now / 1000, still: calm.matches, art, ratio});
      placeMarks(labels.current!, camera.current, view);
    };
    request = requestAnimationFrame(frame);
    return () => cancelAnimationFrame(request);
  }, [park, view, overview, sky, art]);
  const move = (change: (camera: Camera) => Camera) => {
    if (!camera.current || !home || !park || !view) return false;
    const before = camera.current;
    const next = limit(change(before), {x: 0, y: 0, w: park.w, h: park.h}, view, home.k, home.k * CLOSEST);
    camera.current = next;
    dirty.current = true;
    if (next.k > home.k * 1.01 !== near) setNear(!near);
    return next.k !== before.k;
  };
  const zoom = (factor: number, at: At = [view!.w / 2, view!.h / 2]) => move((now) => zoomAt(now, view!, at, factor, home!.k, home!.k * CLOSEST));
  const whole = () => { camera.current = home; setNear(false); dirty.current = true; };
  const tap = (at: At) => {
    if (!park || !camera.current || !overview) return;
    const [x, y] = toPark(camera.current, view!, at);
    const site = [...park.sites].sort((a, b) => b.y - a.y).find(({box, pictured}) => pictured && x >= box.x && x <= box.x + box.w && y >= box.y && y <= box.y + box.h);
    if (site) onIsland(site.id);
  };
  const {key, pointers} = useGestures(canvas, {pan: (dx, dy) => void move((now) => ({...now, x: now.x - dx / now.k, y: now.y - dy / now.k})), zoom, tap, whole, out: whole, unzoomed: () => !camera.current || !home || camera.current.k <= home.k * 1.01});
  return (
    <div className={`panorama${near ? " near" : ""}`} onKeyDown={key}>
      <canvas ref={canvas} tabIndex={0} role="application" aria-label="八爪樂園全景。方向鍵移動，加號與減號縮放，0 回到全景。" {...pointers} />
      <div className="marks" ref={labels}>
        {park && overview && islandMarks(park, overview).map(({key, x, y, name, note, open}) => <button key={key} type="button" className={open ? undefined : "soon"} data-x={x} data-y={y} onClick={() => onIsland(key)}>{name}{note && <small>{note}</small>}</button>)}
        {park && overview && matches.map(({island, table, text}) => { const site = park.sites.find(({id}) => id === island); return site?.pictured && <button key={`table-${table}`} type="button" className="match" data-x={park.wide ? site.x : site.sign[0]} data-y={park.wide ? site.box.y : site.sign[1]} data-low={site.box.y + site.box.h} data-side={park.wide ? "over" : "under"} onClick={() => onTable?.(table)}>{text}</button>; })}
      </div>
      <div className="zoom"><button type="button" aria-label="拉近" onClick={() => zoom(1.6)}>＋</button><button type="button" aria-label="拉遠" disabled={!near} onClick={() => zoom(1 / 1.6)}>－</button></div>
    </div>
  );
}
