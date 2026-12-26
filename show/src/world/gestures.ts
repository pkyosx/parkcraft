import {useEffect, useRef} from "react";
import type React from "react";
import type {At} from "./map";

export type Moves = {pan: (dx: number, dy: number, /** Two fingers are zooming, or were until one was lifted. */ pinched: boolean) => void; /** Answers false when there is nothing left to zoom, so that the page may scroll. */ zoom: (factor: number, at?: At) => boolean | void; tap?: (at: At) => void; whole: () => void; out: () => void; /** The map fills only a part of a page, which scrolls back to its top before the wheel zooms in. */ unzoomed?: () => boolean};

/** Mouse, touch, wheel and keyboard for a map on a canvas. `pointers` also goes on what holds the buttons that lie on the map: a drag that begins on one moves the map, a click is for the button. */
export function useGestures(canvas: React.RefObject<HTMLCanvasElement | null>, moves: Moves | null, /** Parts of the page around the map that scroll by themselves. */ panels = "") {
  const now = useRef(moves);
  now.current = moves;
  useEffect(() => {
    // React listens passively, and then the page would scroll and zoom as well.
    const page = canvas.current!.parentElement!;
    let zoomed = -Infinity, scrolled = -Infinity, over: At | null = null;
    const wheel = (event: WheelEvent) => {
      const panel = panels && (event.target as Element).closest(panels);
      const scrolls = panel && [panel, ...panel.querySelectorAll("*")].some((one) => /auto|scroll/.test(getComputedStyle(one).overflow) && (one.scrollHeight > one.clientHeight || one.scrollWidth > one.clientWidth));
      // A panel that opens under the pointer must not stop the zoom; it scrolls once the pointer has gone to it.
      const stays = over && Math.hypot(event.clientX - over[0], event.clientY - over[1]) < 4;
      if (!now.current || scrolls && !stays && event.timeStamp - zoomed > 400) return;
      if (scrollY > 0 && event.deltaY < 0 && !event.ctrlKey && now.current.unzoomed?.()) { scrolled = event.timeStamp; return; }
      // One turn of the wheel does one thing: what began as scrolling does not end as zooming.
      if (event.timeStamp - scrolled < 400 && !event.ctrlKey) { scrolled = event.timeStamp; return; }
      const box = canvas.current!.getBoundingClientRect();
      const factor = Math.exp(-Math.max(-120, Math.min(120, event.deltaY * (event.deltaMode ? 30 : 1))) * (event.ctrlKey ? 0.012 : 0.0028));
      if (now.current.zoom(factor, [event.clientX - box.left, event.clientY - box.top]) === false && !event.ctrlKey && event.timeStamp - zoomed > 400) { scrolled = event.timeStamp; return; }
      zoomed = event.timeStamp;
      over = [event.clientX, event.clientY];
      event.preventDefault();
    };
    page.addEventListener("wheel", wheel, {passive: false});
    return () => page.removeEventListener("wheel", wheel);
  }, []);

  const fingers = useRef(new Map<number, At>());
  const moved = useRef(0);
  const pinched = useRef(false);
  const point = (event: React.PointerEvent): At => { const box = canvas.current!.getBoundingClientRect(); return [event.clientX - box.left, event.clientY - box.top]; };
  const down = (event: React.PointerEvent) => {
    (event.target as Element).setPointerCapture(event.pointerId);
    if (!fingers.current.size) { moved.current = 0; pinched.current = false; }
    fingers.current.set(event.pointerId, point(event));
    if (fingers.current.size > 1) pinched.current = true;
  };
  const drag = (event: React.PointerEvent) => {
    const before = fingers.current.get(event.pointerId);
    if (!before || !moves) return;
    const at = point(event);
    const other = [...fingers.current].find(([id]) => id !== event.pointerId)?.[1];
    fingers.current.set(event.pointerId, at);
    moved.current += Math.hypot(at[0] - before[0], at[1] - before[1]);
    if (moved.current < 6) return;
    // From here on the button that it began on gets no click.
    if (event.target !== canvas.current) canvas.current!.setPointerCapture(event.pointerId);
    if (!other) { moves.pan(at[0] - before[0], at[1] - before[1], pinched.current); return; }
    const middle = (p: At): At => [(p[0] + other[0]) / 2, (p[1] + other[1]) / 2];
    const [a, b] = [middle(before), middle(at)];
    moves.pan(b[0] - a[0], b[1] - a[1], true);
    moves.zoom(Math.hypot(at[0] - other[0], at[1] - other[1]) / Math.max(1, Math.hypot(before[0] - other[0], before[1] - other[1])), b);
  };
  const up = (event: React.PointerEvent) => {
    const tapped = fingers.current.delete(event.pointerId) && !fingers.current.size && moved.current < 6 && event.type === "pointerup" && event.target === canvas.current;
    if (tapped) moves?.tap?.(point(event));
  };
  const key = (event: React.KeyboardEvent) => {
    if (!moves) return;
    const steps: Record<string, () => void> = {
      ArrowLeft: () => moves.pan(90, 0, false), ArrowRight: () => moves.pan(-90, 0, false), ArrowUp: () => moves.pan(0, 90, false), ArrowDown: () => moves.pan(0, -90, false),
      "+": () => void moves.zoom(1.35), "=": () => void moves.zoom(1.35), "-": () => void moves.zoom(1 / 1.35), "0": moves.whole, Escape: moves.out,
    };
    const step = !event.metaKey && !event.ctrlKey && !event.altKey && steps[event.key];
    if (step) { event.preventDefault(); step(); }
  };
  return {key, pointers: {onPointerDown: down, onPointerMove: drag, onPointerUp: up, onPointerCancel: up}};
}
