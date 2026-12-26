import React, {useLayoutEffect, useRef, useState} from "react";
import {found, partsOf, whenOf} from "./bulletins";
import type {Bulletin, Named} from "./bulletins";
import type {Who} from "./follow";

type Place = {island: string; zone?: number; cell?: string};

/** A text in which names can be pressed. A name stays on one line with the brackets around it. */
export const Words = ({told, onName}: {told: Pick<Bulletin, "text" | "people">; onName: (who: Named, text: string) => void}) => <>{partsOf(told).map(({text, who}, n, all) => who ?
  <span key={n} className="named">{all[n - 1]?.text.endsWith("「") && "「"}<button type="button" className="who" onClick={() => onName(who, text)}>{text}</button>{all[n + 1]?.text.startsWith("」") && "」"}</span> :
  <span key={n}>{text.slice(n && text.startsWith("」") ? 1 : 0, n < all.length - 1 && text.endsWith("「") ? -1 : undefined)}</span>)}</>;

/** What is on in the park: the first of all, the others over the map once they are asked for. The height of the strip is in --news for what lies below it. */
export function BulletinBar({list, everybody, now, onGo, onWho}: {list: Bulletin[]; everybody?: Who[]; now: number; onGo: (place: Place) => void; /** Goes to somebody, as far as that is possible. */ onWho: (who: Named) => void}) {
  const [open, setOpen] = useState(false), [missed, setMissed] = useState<string | null>(null), bar = useRef<HTMLDivElement>(null);
  useLayoutEffect(() => { document.documentElement.style.setProperty("--news", `${bar.current?.offsetHeight ?? 0}px`); });
  if (!list.length) return null;
  const fold = () => { setOpen(false); setMissed(null); };
  const row = (one: Bulletin) => {
    const {id, island, zone, cell} = one, when = whenOf(one, now);
    return (
      <div key={id} role="listitem">
        <p>{when && <b>{when}</b>}<Words told={one} onName={(who, text) => { const one = found(who, everybody); if (one.is === "away") setMissed(text); else { fold(); onWho(one); } }} /></p>
        {island && <button type="button" onClick={() => { fold(); onGo({island, zone, cell}); }}>去看看</button>}
      </div>
    );
  };
  return (
    <section ref={bar} className="bulletins" aria-label="樂園活動" onKeyDown={(event) => { if (event.key === "Escape" && open) { event.stopPropagation(); fold(); } }}>
      <div role="list">{row(list[0])}</div>
      {list.length > 1 && <button type="button" className="more" aria-expanded={open} aria-controls="bulletins" onClick={() => open ? fold() : setOpen(true)}>{open ? "收起" : `還有 ${list.length - 1} 則`}</button>}
      <div className="drop">
        <p role="status">{missed && `${missed}現在不在樂園裡`}</p>
        {open && <div id="bulletins" role="list">{list.slice(1).map(row)}</div>}
      </div>
    </section>
  );
}
