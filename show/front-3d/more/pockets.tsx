import React, {useEffect, useRef, useState} from "react";
import {inTime} from "../../src/outage";
import {drawThing} from "../../src/world/things";

type View = {open: boolean; coins?: number; things?: {thing: string; name: string; count: number}[]};

const EVERY = 15_000;

function Picture({thing}: {thing: string}) {
  const canvas = useRef<HTMLCanvasElement>(null);
  useEffect(() => {
    const c = canvas.current!.getContext("2d")!;
    c.setTransform(1, 0, 0, 1, 0, 0);
    c.clearRect(0, 0, 72, 72);
    c.setTransform(0.36, 0, 0, 0.36, 36, 36);
    drawThing(c, thing);
  }, [thing]);
  return <canvas ref={canvas} width={72} height={72} aria-hidden="true" />;
}

/** Coins and bag of a resident, asked for only while somebody has picked them. */
export function usePockets(id: string) {
  const [view, setView] = useState<View | null>(null);
  useEffect(() => {
    let timer = 0, stopped = false, missing = false;
    const ask = async () => {
      if (!document.hidden) try {
        const response = await fetch(`/api/pockets/${encodeURIComponent(id)}`, {signal: inTime()});
        missing = response.status === 404;
        if (response.ok) { const next: View = await response.json(); if (!stopped) setView(next); }
      } catch { /* The next turn asks again. */ }
      if (!stopped && !missing) timer = window.setTimeout(() => void ask(), EVERY);
    };
    void ask();
    return () => { stopped = true; clearTimeout(timer); };
  }, [id]);

  return view?.open ? view : null;
}

/** The words on the button: coins are left out while the shop is closed. */
export const pocketWords = ({coins}: View) => coins === undefined ? "背包" : `背包・${coins} 枚貝殼幣`;

export function Pockets({things = []}: View) {
  return (
    <section className="pockets" aria-label="背包">
      {things.length ? <><p>有 {things.reduce((sum, {count}) => sum + count, 0)} 件東西</p><ul>{things.map(({thing, name, count}) => <li key={thing}><Picture thing={thing} /><span>{name}{count > 1 && ` × ${count}`}</span></li>)}</ul></> : <p>背包空空的。</p>}
    </section>
  );
}
