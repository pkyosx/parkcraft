import {createContext, useEffect, useRef, useState} from "react";

declare const AUDIENCE: boolean;
export const CHEERS = ["heart", "clap", "stick"] as const;
export type Cheer = typeof CHEERS[number];
type Counts = Record<string, Partial<Record<Cheer, number>>>;
export type Message = {id: string; t: string; name: string; text: string};
type Room = {cheers: Counts; chat: {open: boolean; messages: Message[]}};
export type Burst = {id: number; player: string; cheer: Cheer; count: number; born: number};
/** Cheers now rising beside each seat. */
export const Bursts = createContext<{seats: Burst[][]; small: boolean}>({seats: [], small: false});

export const NAME_LIMIT = 20;
export const TEXT_LIMIT = 200;
const POLL = 2500;
const GATHER = 500;
export const BURST_LIFE = 2200;
export const lengthOf = (text: string) => [...text].length;

async function post(url: string, body: unknown): Promise<{ok: boolean; status: number; wait: number}> {
  try {
    const response = await fetch(url, {method: "POST", headers: {"Content-Type": "application/json"}, body: JSON.stringify(body)});
    return {ok: response.ok, status: response.status, wait: Number(response.headers.get("Retry-After")) || 0};
  } catch {
    return {ok: false, status: 0, wait: 0};
  }
}

const PROBLEMS: Record<number, string> = {0: "沒有送出，請檢查網路後再試。", 400: "這則訊息不能送出，請修改後再試。", 403: "聊天室目前關閉。"};
const problemOf = ({status, wait}: {status: number; wait: number}) => status === 429 ? `說得太快了，請等 ${wait || 5} 秒再送。` : PROBLEMS[status] ?? "沒有送出，請稍後再試。";

/** The audience of one match: cheers and chat. Neither touches the match itself. */
export function useRoom(show: string) {
  const base = `/api/live/${encodeURIComponent(show)}`;
  const [room, setRoom] = useState<Room | null>(null);
  const [mine, setMine] = useState<Counts>({});
  const bursts = useRef<Burst[]>([]);
  const seen = useRef<Counts | null>(null);
  const waiting = useRef<Counts>({});
  const timer = useRef(0);
  const read = useRef(async () => {});

  const rise = (player: string, cheer: Cheer, count: number) => {
    const now = performance.now();
    const last = bursts.current.find((burst) => burst.player === player && burst.cheer === cheer && now - burst.born < GATHER);
    if (last) last.count += count;
    else bursts.current = [...bursts.current.filter((burst) => now - burst.born < BURST_LIFE), {id: now + Math.random(), player, cheer, count, born: now}];
  };

  useEffect(() => {
    if (!AUDIENCE) return;
    let live = true;
    let next = 0;
    read.current = async () => {
      try {
        const response = await fetch(`${base}/room`);
        if (!response.ok) return;
        const found: Room = await response.json();
        if (!live) return;
        for (const [player, counts] of Object.entries(found.cheers)) {
          for (const cheer of CHEERS) {
            const added = (counts[cheer] ?? 0) - (seen.current?.[player]?.[cheer] ?? 0);
            if (seen.current && added > 0) rise(player, cheer, added);
          }
        }
        seen.current = found.cheers;
        setRoom(found);
      } catch { /* The match goes on without its audience. */ }
    };
    const again = async () => {
      if (!document.hidden) await read.current();
      if (live) next = window.setTimeout(again, POLL);
    };
    again();
    return () => { live = false; clearTimeout(next); clearTimeout(timer.current); };
  }, [base]);

  const flush = async () => {
    timer.current = 0;
    const batch = waiting.current;
    waiting.current = {};
    for (const [player, counts] of Object.entries(batch)) {
      const {ok} = await post(`${base}/cheers`, {player, ...counts});
      // Own cheers have already risen, so they must not rise again with the next answer.
      if (ok && seen.current) for (const cheer of CHEERS) seen.current = {...seen.current, [player]: {...seen.current[player], [cheer]: (seen.current[player]?.[cheer] ?? 0) + (counts[cheer] ?? 0)}};
    }
    await read.current();
    setMine((all) => {
      const left = {...all};
      for (const [player, counts] of Object.entries(batch)) left[player] = Object.fromEntries(CHEERS.map((cheer) => [cheer, (left[player]?.[cheer] ?? 0) - (counts[cheer] ?? 0)]));
      return left;
    });
  };
  const add = (all: Counts, player: string, cheer: Cheer): Counts => ({...all, [player]: {...all[player], [cheer]: (all[player]?.[cheer] ?? 0) + 1}});
  const cheer = (player: string, kind: Cheer) => {
    rise(player, kind, 1);
    waiting.current = add(waiting.current, player, kind);
    setMine((all) => add(all, player, kind));
    if (!timer.current) timer.current = window.setTimeout(flush, GATHER);
  };
  const total = (player: string) => CHEERS.reduce((sum, kind) => sum + (room?.cheers[player]?.[kind] ?? 0) + (mine[player]?.[kind] ?? 0), 0);

  const say = async (name: string, text: string) => {
    const answer = await post(`${base}/chat`, {name, text});
    if (answer.ok) await read.current();
    return answer.ok ? "" : problemOf(answer);
  };
  const report = async (id: string) => (await post(`${base}/chat/${encodeURIComponent(id)}/report`, {})).ok;
  return {ready: !!room, chat: room?.chat, bursts: bursts.current, total, cheer, say, report};
}
export type Audience = ReturnType<typeof useRoom>;

const kept = (key: string) => { try { return localStorage.getItem(key) ?? ""; } catch { return ""; } };
/** Remembered on this device; the nickname will also serve the park entrance. */
export function useKept(key: string, first = ""): [string, (value: string) => void] {
  const [value, setValue] = useState(() => kept(key) || first);
  return [value, (next) => {
    setValue(next);
    try { localStorage.setItem(key, next); } catch { /* Private windows may refuse. */ }
  }];
}
