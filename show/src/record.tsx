import React, {useEffect, useState} from "react";
import type {Event, Player} from "./feed";
import type {Game} from "./game";

export type Finished = {id: string; game: string; events: Event[]; participants?: Player[]; cast?: Player[]; position?: {result?: string}};

export const playersOf = ({cast, participants}: Finished) => cast ?? participants ?? [];

/** A match that everybody has seen to its end. */
export function useRecord(id: string, games: {[kind: string]: Game}) {
  const [record, setRecord] = useState<Finished | null>(null);
  const [problem, setProblem] = useState("");
  useEffect(() => {
    (async () => {
      try {
        const response = await fetch(`/api/matches/${encodeURIComponent(id)}`);
        if (response.status === 404) return setProblem("找不到這場比賽。比賽播完後才看得到。");
        if (!response.ok) throw new Error(String(response.status));
        const found: Finished = await response.json();
        // The older page can show every game, and matches that are still going on.
        if (!(found.game in games) || !found.position?.result) return location.replace(`/watch?match=${encodeURIComponent(id)}`);
        setRecord(found);
      } catch {
        setProblem("暫時讀不到這場比賽，請稍後再試。");
      }
    })();
  }, [id]);
  return {record, problem};
}

export function Share() {
  const [copied, setCopied] = useState<"" | "yes" | "no">("");
  const share = async () => {
    try {
      await navigator.clipboard.writeText(location.href);
      setCopied("yes");
    } catch {
      setCopied("no");
    }
  };
  return (
    <>
      <button type="button" onClick={share}>{copied === "yes" ? "已複製連結" : "複製連結"}</button>
      {copied === "no" && <label className="link">這個瀏覽器不能自動複製，請自己選取：<input readOnly value={location.href} onFocus={(focus) => focus.target.select()} /></label>}
    </>
  );
}
