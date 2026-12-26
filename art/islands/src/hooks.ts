import {useEffect, useState} from 'react';

const reduced = () => typeof window !== 'undefined' && !!window.matchMedia?.('(prefers-reduced-motion: reduce)').matches;

/** 持續增加的秒數，給各元件的 time 用（搖擺、眨眼、燈泡閃爍）。使用者設定減少動態效果時停在 0。fps 可調低省電 */
export const useClock = (playing = true, fps = 30): number => {
  const [t, setT] = useState(0);
  useEffect(() => {
    if (!playing || reduced()) return;
    let id = 0, last = performance.now(), acc = 0;
    const tick = (n: number) => { acc += Math.min(0.25, (n - last) / 1000); last = n; if (acc >= 1 / fps - 0.002) { const d = acc; acc = 0; setT((q) => q + d); } id = requestAnimationFrame(tick); };
    id = requestAnimationFrame(tick);
    return () => cancelAnimationFrame(id);
  }, [playing, fps]);
  return t;
};

/** key 每次改變就從 0 線性跑到 1，歷時 duration 秒，給 progress 類的 props 用。減少動態效果時直接回 1 */
export const useProgress = (key: unknown, duration: number, playing = true): number => {
  const [s, set] = useState<{key: unknown; p: number}>({key, p: 0});
  const p = s.key === key ? s.p : 0;
  useEffect(() => {
    if (reduced()) { set({key, p: 1}); return; }
    if (!playing) return;
    let id = 0, last = performance.now(), v = s.key === key ? s.p : 0;
    const tick = (n: number) => { v = Math.min(1, v + (n - last) / 1000 / duration); last = n; set({key, p: v}); if (v < 1) id = requestAnimationFrame(tick); };
    id = requestAnimationFrame(tick);
    return () => cancelAnimationFrame(id);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [key, duration, playing]);
  return p;
};
