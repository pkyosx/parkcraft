import {createContext, useEffect, useRef, useState} from "react";
import {CHEERS} from "./feed";
import type {Channel, Cheer, Cheers, Counts} from "./feed";

export type Message = {id: string; t: string; name: string; text: string; mine?: boolean; /** Tells people in the lounge apart. */ number?: number};
export type ChatState = {open: boolean; why?: string; note?: string; kept_days: number; name_limit: number; text_limit: number; messages: Message[]};
export type Burst = {id: number; seat: number; cheer: Cheer; count: number; born: number};
/** Cheers now rising beside each seat. */
export const Bursts = createContext<{seats: Burst[][]; small: boolean}>({seats: [], small: false});

export const POLL = 1500;
const GATHER = 500;
const MOST = 50;
export const BURST_LIFE = 2200;
/** Long enough to read a phrase. */
const VOICE_LIFE = 7000;
export type Phrase = {id: string; text: string};
export type Voice = {key: number; id: string; count: number; born: number};
export const lengthOf = (text: string) => [...text].length;
const none = (): Counts => ({heart: 0, clap: 0, stick: 0});
const sum = (counts?: Counts) => counts ? CHEERS.reduce((all, kind) => all + counts[kind], 0) : 0;

/** The server has the words for whatever went wrong. */
type Answer = {ok: boolean; code: string; text: string; body: any};
export async function post(url: string, body: unknown): Promise<Answer> {
  try {
    const response = await fetch(url, {method: "POST", headers: {"Content-Type": "application/json"}, body: JSON.stringify(body)});
    const found = await response.json().catch(() => ({}));
    return {ok: response.ok, code: found.code ?? "", text: found.text ?? "", body: found};
  } catch {
    return {ok: false, code: "", text: "沒有送出，請檢查網路後再試。", body: {}};
  }
}

export const barring = ({code}: Answer) => code === "jailed" || code === "barred";
export const problemOf = ({text}: Answer) => text || "沒有送出，請稍後再試。";

/** The audience of one match. Its cheers do not touch the match itself. */
export function useRoom(channel: Channel) {
  const base = `/api/live/${encodeURIComponent(channel.table.show)}`;
  const [trouble, setTrouble] = useState("");
  /** Stopped by those who run the park, so there is something to object to. */
  const [barred, setBarred] = useState(false);
  const [, redraw] = useState(0);
  const bursts = useRef<Burst[]>([]);
  /** The latest count of every seat, from whichever answer was newer. */
  const known = useRef<Counts[] | null>(null);
  const waiting = useRef<Counts[]>([]);
  const sending = useRef<Counts[]>([]);
  const [phrases, setPhrases] = useState<Phrase[]>([]);
  const voices = useRef<Voice[]>([]);
  const heard = useRef<Record<string, number> | null>(null);
  const timer = useRef(0);

  const rise = (seat: number, cheer: Cheer, count: number) => {
    const now = performance.now();
    const last = bursts.current.find((burst) => burst.seat === seat && burst.cheer === cheer && now - burst.born < GATHER);
    if (last) last.count += count;
    else bursts.current = [...bursts.current.filter((burst) => now - burst.born < BURST_LIFE), {id: now + Math.random(), seat, cheer, count, born: now}];
  };
  /** Counts only grow, so an answer that was overtaken changes nothing. Own cheers have risen already. */
  const learn = (seats: Counts[], own?: {seat: number; counts: Counts}) => {
    known.current = seats.map((counts, seat) => {
      const before = known.current?.[seat];
      const next = none();
      for (const kind of CHEERS) {
        next[kind] = Math.max(before?.[kind] ?? 0, counts[kind]);
        const added = next[kind] - (before?.[kind] ?? 0) - (own?.seat === seat ? own.counts[kind] : 0);
        if (before && added > 0) rise(seat, kind, added);
      }
      return next;
    });
  };
  /** Phrases that were picked since the last answer, merged into one line for each. */
  const hear = ({said}: Cheers) => {
    const before = heard.current;
    const now = performance.now();
    voices.current = voices.current.filter(({born}) => now - born < VOICE_LIFE);
    const next = {...before};
    for (const [id, count] of Object.entries(said)) {
      const added = count - (before?.[id] ?? 0);
      if (added <= 0) continue;
      next[id] = count;
      if (before) voices.current = [...voices.current, {key: now + Math.random(), id, count: added, born: now}];
    }
    heard.current = next;
  };
  const {cheers} = channel;
  const {id: game = "", kind} = channel.table.game;
  const has = !!cheers;
  useEffect(() => {
    if (!has) return;
    let live = true;
    fetch(`/api/phrases/${encodeURIComponent(game || kind)}`).then((answer) => answer.json()).then((found) => { if (live) setPhrases(found.phrases); }).catch(() => { /* Cheering works without them. */ });
    return () => { live = false; };
  }, [game, kind, has]);
  useEffect(() => { if (cheers) hear(cheers); }, [cheers]);
  // While a batch is on its way, nobody can tell whether an answer already holds it.
  useEffect(() => { if (cheers && !sending.current.length) learn(cheers.seats); }, [cheers]);

  useEffect(() => () => clearTimeout(timer.current), [base]);

  const flush = async () => {
    sending.current = waiting.current;
    waiting.current = [];
    for (const [seat, counts] of sending.current.entries()) {
      if (!counts || !sum(counts)) continue;
      const answer = await post(`${base}/cheers`, {seat: seat + 1, ...counts});
      if (answer.ok) learn(answer.body.seats, {seat, counts});
      setTrouble(answer.ok ? "" : problemOf(answer));
      setBarred(barring(answer));
      delete sending.current[seat];
    }
    sending.current = [];
    timer.current = waiting.current.length ? window.setTimeout(flush, GATHER) : 0;
  };
  const cheer = (seat: number, kind: Cheer) => {
    const counts = waiting.current[seat] ??= none();
    if (sum(counts) >= MOST) return;
    counts[kind]++;
    rise(seat, kind, 1);
    redraw((n) => n + 1);
    if (!timer.current) timer.current = window.setTimeout(flush, GATHER);
  };
  const pick = async (phrase: string) => {
    const answer = await post(`${base}/phrases`, {phrase});
    if (answer.ok) hear(answer.body);
    setTrouble(answer.ok ? "" : problemOf(answer));
    setBarred(barring(answer));
  };
  const total = (seat: number) => sum(known.current?.[seat]) + sum(waiting.current[seat]) + sum(sending.current[seat]);

  return {cheers, phrases, pick, voices: voices.current.filter(({born}) => performance.now() - born < VOICE_LIFE).slice(-3), trouble, appeal: !!channel.station.live?.letters && barred, bursts: bursts.current, total, cheer};
}
export type Audience = ReturnType<typeof useRoom>;

const kept = (key: string) => { try { return localStorage.getItem(key) ?? ""; } catch { return ""; } };
/** What name.js on the front page tells of as well. */
export const NAMED = "octopark-name";
/** Tells name.js that a viewer has taken part, so that it asks for a name. */
export const acted = (thanks: string) => dispatchEvent(new CustomEvent("octopark-acted", {detail: thanks}));
/** The server knows the name of this browser. It takes a new one along with the next remark. */
export function useNickname(): [string, (value: string) => void] {
  const [name, setName] = useState("");
  useEffect(() => {
    let live = true;
    const told = (event: Event) => setName((event as CustomEvent<string>).detail);
    addEventListener(NAMED, told);
    fetch("/api/viewer").then((answer) => answer.json()).then((found) => { if (live) setName((now) => now || found.name); }).catch(() => { /* The chat asks for one. */ });
    return () => { live = false; removeEventListener(NAMED, told); };
  }, []);
  return [name, setName];
}
/** Remembered on this device. */
export function useKept(key: string, first = ""): [string, (value: string) => void] {
  const [value, setValue] = useState(() => kept(key) || first);
  return [value, (next) => {
    setValue(next);
    try { localStorage.setItem(key, next); } catch { /* Private windows may refuse. */ }
  }];
}
