import React, {useEffect, useRef, useState} from "react";
import {BLURS} from "./blurs";
import {flight, limit, toScreen, zoomAt} from "./world/camera";
import type {Camera, View} from "./world/camera";
import {paintFireworks, showAt} from "./world/fireworks";
import type {Fireworks} from "./world/fireworks";
import type {At, Sky} from "./world/map";
import {pictureOf} from "./world/season";

/** `bottom` is where the first view ends; `sites` is where the sign of each island stands, and how far down it may slide to stay in view. All in pixels of the picture. */
type Site = [x: number, y: number, low: number];
const LAYOUTS = {
  desktop: {w: 1920, h: 1080, bottom: 1080, sites: {reversi: [352, 208, 640], hearts: [1615, 392, 640], snow: [1590, 800, 960], market: [286, 790, 960]} as Record<string, Site>},
  phone: {w: 1080, h: 1920, bottom: 1880, sites: {reversi: [320, 705, 1040], hearts: [800, 890, 1150], snow: [745, 1645, 1760], market: [216, 1672, 1760]} as Record<string, Site>},
};
const CLOSEST = 3;
const STEP = 1.5;
const FLIGHT = 260;
/** Wheel events closer together than this belong to one gesture. */
const PAUSE = 200;
/** Room for a sign, and for the page header where it lies on the picture. */
const ROOM = {below: 76, under: 134};
const wide = matchMedia("(min-width: 861px)");
const upright = matchMedia("(max-width: 860px) and (orientation: portrait)");
const calm = matchMedia("(prefers-reduced-motion: reduce)");

/** The time of day in the park, which is in Taiwan. */
export function skyAt(now: number): Sky {
  const hour = new Date(now + 8 * 3600000).getUTCHours();
  return hour < 6 || hour >= 19 ? "night" : hour >= 17 ? "dusk" : "day";
}

export type Sign = {key: string; site: string; body: React.ReactNode};

/** Fireworks between the picture and its signs. `clock` is the time of the server. */
function Show({fireworks, clock, view, top, sky}: {fireworks: Fireworks; clock: () => number; view: View; top: number; sky: Sky}) {
  const canvas = useRef<HTMLCanvasElement>(null);
  useEffect(() => {
    const ratio = Math.min(2, devicePixelRatio), c = canvas.current!.getContext("2d")!;
    [canvas.current!.width, canvas.current!.height] = [Math.round(view.w * ratio), Math.round(view.h * ratio)];
    c.setTransform(ratio, 0, 0, ratio, 0, 0);
    let request = 0, timer = 0;
    const draw = () => {
      const t = showAt({fireworks}, clock());
      c.clearRect(0, 0, view.w, view.h);
      if (t === null) {
        // The clock is an estimate, so it may be told of a show just before that begins.
        if (clock() < Date.parse(fireworks.since)) timer = window.setTimeout(draw, 100);
        return;
      }
      paintFireworks(c, view, top, sky, t, calm.matches);
      if (calm.matches) timer = window.setTimeout(draw, 1000);
      else request = requestAnimationFrame(draw);
    };
    draw();
    return () => { cancelAnimationFrame(request); clearTimeout(timer); };
  }, [fireworks.since, view.w, view.h, top, sky]);
  return <canvas ref={canvas} className="pano-show" aria-hidden="true" />;
}

export function Panorama({now, signs, fireworks, christmas, clock, sky = skyAt(now), children}: {now: number; /** Missing until the server has answered. */ sky?: Sky; signs: Sign[]; /** The park is decorated for Christmas. */ christmas?: boolean; fireworks?: Fireworks | null; clock: () => number; children?: React.ReactNode}) {
  const box = useRef<HTMLDivElement>(null);
  const [form, setForm] = useState<keyof typeof LAYOUTS>(upright.matches ? "phone" : "desktop");
  const [view, setView] = useState<View>({w: 0, h: 0});
  const [camera, setCamera] = useState<Camera | null>(null);
  const [loaded, setLoaded] = useState("");
  const {w, h, bottom, sites} = LAYOUTS[form];
  const least = Math.max(view.w / w, view.h / h);
  const near = !!camera && camera.k > least * 1.01;

  const keep = (next: Camera) => limit(next, {x: 0, y: 0, w, h}, view, least, least * CLOSEST);
  const pan = (dx: number, dy: number) => setCamera((now) => now && keep({...now, x: now.x - dx / now.k, y: now.y - dy / now.k}));
  const zoom = (factor: number, at: At = [view.w / 2, view.h / 2]) => setCamera((now) => now && keep(zoomAt(now, view, at, factor, least, least * CLOSEST)));
  const first = () => keep({x: w / 2, y: bottom - view.h / 2 / least, k: least});

  const flying = useRef(0);
  const stop = () => cancelAnimationFrame(flying.current);
  const fly = (to: Camera) => {
    stop();
    if (calm.matches || !camera) { setCamera(to); return; }
    const start = performance.now();
    const step = (at: number) => {
      const progress = Math.max(0, at - start) / FLIGHT;
      setCamera(flight(camera, to, progress));
      if (progress < 1) flying.current = requestAnimationFrame(step);
    };
    flying.current = requestAnimationFrame(step);
  };
  const closer = () => camera && fly(keep(zoomAt(camera, view, [view.w / 2, view.h / 2], STEP, least, least * CLOSEST)));
  const farther = () => camera && fly(camera.k / STEP <= least * 1.01 ? first() : keep(zoomAt(camera, view, [view.w / 2, view.h / 2], 1 / STEP)));

  useEffect(() => {
    const turn = () => setForm(upright.matches ? "phone" : "desktop");
    upright.addEventListener("change", turn);
    const watch = new ResizeObserver(([{contentRect: {width, height}}]) => setView({w: width, h: height}));
    watch.observe(box.current!);
    return () => { upright.removeEventListener("change", turn); watch.disconnect(); stop(); };
  }, []);
  useEffect(() => { stop(); if (view.w && view.h) setCamera(first()); }, [view.w, view.h, form]);

  const act = useRef({zoom, near, stop});
  act.current = {zoom, near, stop};
  // React listens passively, and then the page would scroll as well.
  useEffect(() => {
    let last = 0;
    let ours = false;
    const wheel = (event: WheelEvent) => {
      const {zoom, near, stop} = act.current;
      // One gesture either zooms or scrolls the page; it never turns from one into the other halfway.
      if (event.timeStamp - last > PAUSE) ours = event.ctrlKey || (event.deltaY < 0 ? scrollY <= 0 : near);
      last = event.timeStamp;
      if (!ours) return;
      if (event.cancelable) event.preventDefault();
      stop();
      const {left, top} = box.current!.getBoundingClientRect();
      const by = Math.max(-120, Math.min(120, event.deltaY * (event.deltaMode ? 30 : 1)));
      zoom(Math.exp(-by * (event.ctrlKey ? 0.012 : 0.0028)), [event.clientX - left, event.clientY - top]);
    };
    const element = box.current!;
    element.addEventListener("wheel", wheel, {passive: false});
    return () => element.removeEventListener("wheel", wheel);
  }, []);

  const fingers = useRef(new Map<number, At>());
  const moved = useRef(0);
  const point = (event: React.PointerEvent): At => { const {left, top} = box.current!.getBoundingClientRect(); return [event.clientX - left, event.clientY - top]; };
  const down = (event: React.PointerEvent) => {
    if (event.button) return;
    stop();
    if (!fingers.current.size) moved.current = 0;
    fingers.current.set(event.pointerId, point(event));
  };
  const drag = (event: React.PointerEvent) => {
    const before = fingers.current.get(event.pointerId);
    if (!before) return;
    const at = point(event);
    const other = [...fingers.current].find(([id]) => id !== event.pointerId)?.[1];
    fingers.current.set(event.pointerId, at);
    moved.current += Math.hypot(at[0] - before[0], at[1] - before[1]);
    if (moved.current < 6) return;
    // Taking the pointer any earlier would also take the click away from the signs.
    if (!box.current!.hasPointerCapture(event.pointerId)) box.current!.setPointerCapture(event.pointerId);
    if (!other) { pan(at[0] - before[0], at[1] - before[1]); return; }
    const middle = (p: At): At => [(p[0] + other[0]) / 2, (p[1] + other[1]) / 2];
    const [a, b] = [middle(before), middle(at)];
    pan(b[0] - a[0], b[1] - a[1]);
    zoom(Math.hypot(at[0] - other[0], at[1] - other[1]) / Math.max(1, Math.hypot(before[0] - other[0], before[1] - other[1])), b);
  };
  const up = (event: React.PointerEvent) => { fingers.current.delete(event.pointerId); };
  const key = (event: React.KeyboardEvent) => {
    if (event.metaKey || event.ctrlKey || event.altKey) return;
    const steps: Record<string, () => void> = {
      "+": closer, "=": closer, "-": farther, "0": () => fly(first()),
      ...near && {ArrowLeft: () => pan(90, 0), ArrowRight: () => pan(-90, 0), ArrowUp: () => pan(0, 90), ArrowDown: () => pan(0, -90), Escape: () => fly(first())},
    };
    const step = steps[event.key];
    if (!step) return;
    event.preventDefault();
    stop();
    step();
  };

  const shape = `park-${form === "phone" ? "tall" : "wide"}-`;
  const wanted = shape + pictureOf(sky, now, christmas);
  return (
    <section className="pano" data-near={near ? "" : undefined} aria-label="八爪樂園全景" onKeyDown={key}>
      <div ref={box} className="pano-view" tabIndex={0} role="group" aria-label="全景地圖。加號與減號縮放，放大後用方向鍵移動，0 回到全景。"
        onPointerDown={down} onPointerMove={drag} onPointerUp={up} onPointerCancel={up} onPointerLeave={(event) => { if (event.pointerType === "mouse" && !box.current!.hasPointerCapture(event.pointerId)) up(event); }}
        onDragStart={(event) => event.preventDefault()} onClickCapture={(event) => { if (event.detail && moved.current >= 6) { event.preventDefault(); event.stopPropagation(); } }}>
        {camera && <>
          <div className="pano-map" style={{width: w, height: h, backgroundImage: `url(${BLURS[`${form}-${sky}`]})`, transform: `translate(${view.w / 2 - camera.x * camera.k}px, ${view.h / 2 - camera.y * camera.k}px) scale(${camera.k})`}}>
            {[...new Set([loaded, wanted])].filter((name) => name.startsWith(shape)).map((name) => (
              <img key={name} src={`/art/${name}.webp`} alt="" width={w} height={h} className={name === loaded ? "ready" : ""} fetchPriority="high" onLoad={(event) => {
                const image = event.currentTarget;
                image.classList.add("ready");
                setTimeout(() => setLoaded(name), calm.matches ? 0 : 900);
              }} />
            ))}
          </div>
          {fireworks && <Show fireworks={fireworks} clock={clock} view={view} top={wide.matches ? ROOM.under - ROOM.below : 0} sky={sky} />}
          {Object.entries(sites).map(([site, [px, py, low]]) => {
            const here = signs.filter((sign) => sign.site === site);
            const [x, top] = toScreen(camera, view, [px, py]);
            const y = Math.max(top, Math.min(wide.matches ? ROOM.under : ROOM.below, toScreen(camera, view, [px, low])[1]));
            return here.length > 0 && <div key={site} className="pano-signs" style={{transform: `translate(${x.toFixed(1)}px, ${y.toFixed(1)}px) translate(-50%, -100%)`}}>{here.map(({key, body}) => <React.Fragment key={key}>{body}</React.Fragment>)}</div>;
          })}
        </>}
      </div>
      {children}
      <div className="pano-zoom">
        <button type="button" aria-label="拉近" aria-disabled={!!camera && camera.k >= least * CLOSEST * 0.99} onClick={closer}>＋</button>
        <button type="button" aria-label="拉遠" aria-disabled={!near} onClick={() => { if (near) farther(); }}>－</button>
      </div>
    </section>
  );
}
