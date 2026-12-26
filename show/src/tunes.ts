import {film} from "./film.ts";
import {askPhone} from "./session.ts";
import type {Sky} from "./world/map";

/** Plays the tune of the park. Nothing is fetched before the first tap of a viewer. */
type Tune = {file: string; /** Once around, which is a second less than the file. */ seconds: number; /** Tunes of one beat take over from each other in the middle of a bar. */ beat: string; /** The same place has the same chords under every sky. */ place: string};
const CHRISTMAS: Record<"day" | "night", Tune> = {day: {file: "/tunes/christmas-day.mp3", seconds: 84, beat: "christmas-day", place: "christmas-day"}, night: {file: "/tunes/christmas-night.mp3", seconds: 80, beat: "christmas-night", place: "christmas-night"}};
/** Islands with a tune of their own, one for every sky. */
const MADE = ["gate", "reversi", "hearts", "lighthouse", "snow", "ninetynine", "bluff", "onsen", "market"];
/** Heard over the whole park, and on an island without a tune. */
const HOME = "gate";
function tuneAt(sky: Sky, island: string): Tune {
  const place = MADE.includes(island) ? island : HOME;
  return {file: `/tunes/${place}-${sky}.mp3`, seconds: 80, beat: "park", place};
}
/** The file holds the first second of the loop again at its end. */
const OVERLAP = 1;
const LEVEL = 0.74;
/** The same beside the sea and the sounds of a match, so that neither covers the other. */
const BESIDE = 0.5;
/** What is left of the music during a key moment of a match. */
const HUSH = 0.35;
/** Seconds in which one tune makes way for another. */
const CHANGE = 3;
/** Tunes of two islands have different chords and clash when both are heard, so the old one is nearly gone after this many seconds and only then the new one comes in. */
const APART = 1;
/** Milliseconds that a viewer stays before the tune of a place is fetched, so that passing by costs nothing. */
const STAY = 1500;
const KEY = "octopark-music";
const BEGAN = "octopark-music-began";

const read = (store: () => Storage, key: string) => { try { return store().getItem(key); } catch { return null; } };
const write = (store: () => Storage, key: string, value: string) => { try { store().setItem(key, value); } catch { /* Private windows may refuse. */ } };

class Tunes {
  private wanted = globalThis.self === globalThis.top && read(() => localStorage, KEY) !== "off";
  private tune: Tune | null = null;
  private context: AudioContext | null = null;
  /** Everything goes through here, so that a hush also covers a tune that is just coming in. */
  private out: GainNode | null = null;
  private hushed = 0;
  private loud = 1;
  private voice: {tune: Tune; /** When it was at its first bar, on the clock of the context. */ began: number; level: GainNode; source: AudioBufferSourceNode} | null = null;
  private load: {file: string; stop: AbortController} | null = null;
  private begun = false;
  private listeners = new Set<() => void>();

  subscribe = (listener: () => void) => {
    this.listeners.add(listener);
    if (!this.begun) this.begin();
    return () => { this.listeners.delete(listener); };
  };
  private tell = () => this.listeners.forEach((listener) => listener());

  /** Browsers may want a tap on every new page, so a remembered choice can be waiting for one. */
  state = (): "off" | "waiting" | "on" => !this.wanted ? "off" : this.context?.state === "running" ? "on" : "waiting";

  private begin() {
    this.begun = true;
    film.subscribe(() => this.settle());
    document.addEventListener("visibilitychange", () => this.settle());
    addEventListener("pagehide", () => { this.context?.suspend(); });
    addEventListener("pageshow", () => this.settle());
    // The button itself decides what a tap on it means.
    for (const type of ["pointerup", "keydown"]) addEventListener(type, ({target}) => { if (this.state() === "waiting" && !(target as Element).closest?.("button.sound")) this.settle(true); }, true);
  }

  /** Called with every answer of the server and whenever the viewer comes to an island; the music changes over by itself. */
  set(christmas: boolean, sky: Sky, island: string = HOME) {
    const tune = christmas ? CHRISTMAS[sky === "night" ? "night" : "day"] : tuneAt(sky, island);
    if (tune.file === this.tune?.file) return;
    this.tune = tune;
    this.settle();
    this.tell();
  }

  turn(on: boolean) {
    this.wanted = on;
    write(() => localStorage, KEY, this.wanted ? "on" : "off");
    this.settle(true);
    this.tell();
  }

  /** Music runs only while it is wanted, the page can be seen and no film plays. */
  private settle(tapped = false) {
    if (!this.wanted || document.hidden || film.playing) {
      this.context?.suspend();
      return;
    }
    if (!this.context) {
      // The first tap counts, even when it comes before the park has told which tune it is. On the next page the tune goes on by itself where the browser allows it.
      if (!tapped && !read(() => sessionStorage, BEGAN)) return;
      askPhone();
      this.context = new AudioContext();
      this.out = new GainNode(this.context, {gain: this.loud});
      this.out.connect(this.context.destination);
      this.context.onstatechange = () => { this.tell(); this.change(); };
    }
    this.context.resume().catch(() => { /* The next tap tries again. */ });
    this.change();
  }

  private async change() {
    const {context, tune} = this;
    if (!context || !tune || context.state !== "running" || this.load?.file === tune.file) return;
    this.load?.stop.abort();
    this.load = null;
    if (this.voice?.tune.file === tune.file) return;
    const stop = new AbortController(), {signal} = stop;
    this.load = {file: tune.file, stop};
    if (this.voice) await new Promise((stayed) => setTimeout(stayed, STAY));
    if (signal.aborted) return;
    const buffer = await fetch(tune.file, {signal}).then((response) => response.ok ? response.arrayBuffer() : Promise.reject()).then((data) => context.decodeAudioData(data)).catch(() => null);
    if (signal.aborted) return;
    this.load = null;
    if (!buffer) {
      setTimeout(() => this.change(), 20000);
      return;
    }
    const now = context.currentTime, old = this.voice;
    // The clock of the context stands still while the page is hidden, and so does the tune.
    const at = old?.tune.beat === tune.beat ? (now - old.began) % tune.seconds : this.place(tune);
    write(() => sessionStorage, BEGAN, `${tune.beat} ${Date.now() / 1000 - at}`);
    const apart = old && old.tune.place !== tune.place ? APART : 0;
    old?.level.gain.setTargetAtTime(0, now, apart ? APART / 3 : CHANGE / 3);
    old?.source.stop(now + (apart ? APART * 3 : CHANGE * 2));
    const level = new GainNode(context, {gain: 0});
    level.gain.setTargetAtTime(LEVEL, now + apart, CHANGE / 3);
    const source = new AudioBufferSourceNode(context, {buffer, loop: true, loopStart: OVERLAP / 2, loopEnd: OVERLAP / 2 + tune.seconds});
    source.connect(level).connect(this.out!);
    source.start(now, at);
    this.voice = {tune, began: now - at, level, source};
  }

  /** Makes room for something else for so many seconds. */
  hush(seconds: number) {
    const {context, out} = this;
    if (!context || !out || context.state !== "running") return;
    const now = context.currentTime;
    this.hushed = Math.max(this.hushed, now + seconds);
    out.gain.cancelScheduledValues(now);
    out.gain.setTargetAtTime(HUSH * this.loud, now, 0.1 / 3);
    out.gain.setTargetAtTime(this.loud, this.hushed, 1 / 3);
  }

  /** Told whether the other sounds of the park are on. */
  share(beside: boolean) {
    this.loud = beside ? BESIDE / LEVEL : 1;
    this.out?.gain.setTargetAtTime(this.loud, Math.max(this.context!.currentTime, this.hushed), 0.3);
  }

  /** Goes on where the page before this one was. */
  private place({beat, seconds}: Tune) {
    const [name, began] = (read(() => sessionStorage, BEGAN) ?? "").split(" ");
    return name === beat && Number(began) ? Math.max(0, Date.now() / 1000 - Number(began)) % seconds : 0;
  }
}

export const tunes = new Tunes();
