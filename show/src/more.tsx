import React, {useState} from "react";
import {Greeting, useGreeting} from "./greeting";

/** What viewers can do with a resident they have picked. It is the same on every page, folded until asked for, one part at a time. */
export function MoreAbout({id}: {id: string}) {
  const greeting = useGreeting(id);
  const [open, setOpen] = useState<"hello" | null>(null);
  if (!greeting.shown) return null;
  const part = (which: NonNullable<typeof open>, words: string) => <button type="button" aria-expanded={open === which} onClick={() => setOpen(open === which ? null : which)}>{words}</button>;
  return (
    <div className="more">
      <div className="more-parts">{part("hello", "打招呼")}</div>
      {open === "hello" && <Greeting {...greeting} />}
    </div>
  );
}
