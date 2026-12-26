import React from "react";
import {createRoot} from "react-dom/client";
import {flushSync} from "react-dom";
import {AiWalker} from "../src/kit/walker";
import {Person} from "../src/kit/person";
import {fullLook} from "../src/face";
import catalog from "../../internal/looks/looks.json";

/** How long one frame of 100 walking figures takes, beside the walkers there were before. */
let seed = 5;
const random = () => (seed = seed * 16807 % 2147483647) / 2147483647;
const looks = Array.from({length: 100}, () => fullLook(Object.fromEntries(catalog.fields.filter(({id}) => id !== "outfit").map((field) => { const id = field.parts[Math.floor(random() * field.parts.length)].id; return [field.id, "many" in field ? [id] : id]; }))));
const at = (n: number) => ({x: 90 + n % 20 * 92, y: 200 + Math.floor(n / 20) * 180, scale: 0.5});
const Crowd = ({kind, t}: {kind: string; t: number}) => <svg viewBox="0 0 1920 1130" width={1280}>{looks.map((look, n) => kind === "person" ?
  <Person key={n} look={look} {...at(n)} pose="walk" step={t + n * 0.1} time={t} /> : <AiWalker key={n} {...at(n)} pose="walk" step={t + n * 0.1} time={t} accessories={["straw"]} />)}</svg>;
async function measure(kind: string) {
  const box = document.body.appendChild(document.createElement("div"));
  const root = createRoot(box);
  flushSync(() => root.render(<Crowd kind={kind} t={0} />));
  const script: number[] = [], frames: number[] = [];
  let last = performance.now();
  for (let n = 1; n <= 40; n++) {
    const start = performance.now();
    flushSync(() => root.render(<Crowd kind={kind} t={n / 60} />));
    script.push(performance.now() - start);
    await new Promise(requestAnimationFrame);
    frames.push(performance.now() - last); last = performance.now();
  }
  const mid = (list: number[], q: number) => Number([...list].sort((a, b) => a - b)[Math.floor(list.length * q)].toFixed(1));
  const result = {kind, elements: box.querySelectorAll("svg *").length, script_ms: mid(script, 0.5), frame_ms: mid(frames, 0.5), frame_p95: mid(frames, 0.95)};
  root.unmount(); box.remove();
  return result;
}
(async () => { (window as any).result = [await measure("walker"), await measure("person")]; })();
