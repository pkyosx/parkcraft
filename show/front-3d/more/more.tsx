import React, {useState} from "react";
import {Greeting, useGreeting} from "./greeting";
import {Pockets, pocketWords, usePockets} from "./pockets";

/** What viewers can do with a resident they have picked. It is the same on every page, folded until asked for, one part at a time. */
export function MoreAbout({id}: {id: string}) {
  const greeting = useGreeting(id), pockets = usePockets(id);
  const [open, setOpen] = useState<"bag" | "hello" | null>(null);
  if (!greeting.shown && !pockets) return null;
  const part = (which: NonNullable<typeof open>, words: string) => <button type="button" aria-expanded={open === which} onClick={() => setOpen(open === which ? null : which)}>{words}</button>;
  return (
    <div className="more">
      <div className="more-parts">{pockets && part("bag", pocketWords(pockets))}{greeting.shown && part("hello", "打招呼")}</div>
      {open === "bag" && pockets && <Pockets {...pockets} />}
      {open === "hello" && greeting.shown && <Greeting {...greeting} />}
    </div>
  );
}
