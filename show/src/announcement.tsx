import React, {useLayoutEffect, useRef} from "react";
import {announced} from "./outage";
import type {Outage, Told} from "./outage";

/** Always on the page, so that a screen reader hears it when it gets a text. Its height is in --told for what lies below it. */
export function Announcement({outage, told, now}: {outage: Outage; told: Told | null; now: number}) {
  const lines = announced(outage, told ?? {}, now, navigator.onLine), bar = useRef<HTMLDivElement>(null);
  useLayoutEffect(() => { document.documentElement.style.setProperty("--told", `${lines.length ? bar.current!.offsetHeight : 0}px`); });
  return <div ref={bar} className="announcement" role="status">{lines.map((line) => <p key={line}>{line}</p>)}</div>;
}
