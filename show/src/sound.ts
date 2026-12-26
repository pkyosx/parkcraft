import type {Event} from "./feed";
import {film} from "./film.ts";
import {askPhone} from "./session.ts";
import {tunes} from "./tunes.ts";

/** Plays the sounds of the park. Nothing is fetched and no audio starts before the first tap of a viewer. */
type Layer = "ambience" | "effect" | "moment";
export type Loop = "waves" | "snow" | "birds" | "crickets" | "chimes" | "onsen" | "market" | "pier" | "plaza" | "promenade" | "arch" | "belltower" | "notes" | "juicebar" | "beach" | "cliff" | "jail" | "crowd_walk";
/** Lengths as made in sound/build.py, without the part that overlaps. */
const LOOPS: Record<Loop, number> = {
  waves: 52, snow: 40, birds: 44, crickets: 36, chimes: 40, onsen: 38, market: 42, pier: 36, plaza: 32,
  promenade: 47, arch: 43, belltower: 49, notes: 41, juicebar: 39, beach: 46, cliff: 51, jail: 45, crowd_walk: 37,
};
/** `pan` is -1 on the left and 1 on the right. */
export type Blend = Partial<Record<Loop, {level: number; pan: number}>>;
type Voice = {level: GainNode; side: StereoPannerNode; copies: Set<AudioBufferSourceNode>; over: boolean};
export type Phase = "day" | "dusk" | "night";
/** Where the viewer is; an island of null is the view over all of them, a phase of null is indoors, where no sky is heard. */
export type Place = {island: string | null; phase: Phase | null};
/** What is heard at a place, and how much of it. */
function heardAt({island, phase}: Place): Partial<Record<Loop, number>> {
  if (island === "snow") return {waves: 0.35, snow: 1};
  const sky: Partial<Record<Loop, number>> = phase ? {day: {birds: 0.3}, dusk: {birds: 0.15, crickets: 0.25}, night: {crickets: 0.5}}[phase] : {};
  switch (island) {
    case "reversi": return {...sky, waves: 0.7, chimes: 0.7};
    case "hearts": return {...sky, waves: 0.5};
    case "onsen": return {...sky, waves: 0.4, onsen: 1};
    case "market": return {...sky, waves: 0.3, market: 1};
  }
  return {...sky, waves: 1};
}
/** Seconds that the sounds of one place take to become those of the next. */
const TRAVEL = 3;
/** Must match OVERLAP in sound/build.py. */
const OVERLAP = 1;
/** How loud each layer is, on top of the loudness inside the files (see TARGET in sound/build.py). */
const LEVEL: Record<Layer, number> = {ambience: 0.22, effect: 0.7, moment: 1};
const DUCK = 0.35;
const MAKEUP = 4.9;
const KEY = "octopark-sound";
/** A sound this late no longer belongs to the picture. */
const LATE = 0.25;

export type Note = {sound: string; /** 1 is as recorded, 2 an octave higher. */ rate?: number; gain?: number; /** -1 left, 1 right. */ pan?: number; moment?: boolean; /** Waits until the key moment before it has been heard. */ last?: boolean};
/** A sound at a frame of a move's animation. */
export type Cue = Note & {frame: number};
/** Which sounds a game uses, and which of them a step makes. Only the step on screen and those before it may be read. */
export type Cues = {sounds: string[]; of: (events: Event[], step: number) => Cue[]};

function remembered(key: string) {
  try { return localStorage.getItem(key); } catch { return null; }
}
function remember(key: string, on: boolean) {
  try { localStorage.setItem(key, on ? "on" : "off"); } catch { /* Private windows may refuse. */ }
}

/** Inside another page, which has the sounds and the button. */
export const EMBEDDED = globalThis.self !== globalThis.top || new URLSearchParams(location.search).has("here");

class Sound {
  on = !EMBEDDED && remembered(KEY) !== "off";
  /** When the last key moment has been heard, on the clock of the context. */
  private quiet = 0;
  private context: AudioContext | null = null;
  private layers = {} as Record<Layer, GainNode>;
  private files = new Map<string, Promise<AudioBuffer | null>>();
  private loops = new Map<Loop, Voice>();
  private guard: AudioNode | null = null;
  private far: BiquadFilterNode | null = null;
  private place: Place = {island: null, phase: null};
  private listeners = new Set<() => void>();

  constructor() {
    film.subscribe(() => this.settle());
    document.addEventListener("visibilitychange", () => this.settle());
    // Leaving through the back button keeps the page, and its sound, alive in some browsers.
    addEventListener("pagehide", () => { this.context?.suspend(); });
    addEventListener("pageshow", () => this.settle());
    // The button itself decides what a tap on it means.
    for (const type of ["pointerup", "keydown"]) addEventListener(type, ({target}) => { if (this.state() === "waiting" && !(target as Element).closest?.("button.sound")) this.settle(true); }, true);
  }

  subscribe = (listener: () => void) => { this.listeners.add(listener); return () => { this.listeners.delete(listener); }; };
  /** Browsers only allow sound after a tap, so a remembered choice waits for the first one. */
  state = (): "off" | "waiting" | "on" => !this.on ? "off" : this.context?.state === "running" ? "on" : "waiting";
  private tell = () => this.listeners.forEach((listener) => listener());

  turn(on: boolean) {
    this.on = on;
    remember(KEY, this.on);
    this.settle(true);
    // An answer at once; the sea and the tune take a moment to arrive.
    if (this.on) this.context!.resume().then(() => this.play({sound: "flip", rate: 1.5, gain: 0.5}, 0, 2), () => { /* Still not allowed. */ });
    this.tell();
  }

  /** Sound runs only while it is wanted, the page can be seen and no film plays. */
  private settle(tapped = false) {
    if (this.on && !document.hidden && !film.playing) {
      if (!this.context && !tapped) return;
      this.context ??= this.open();
      this.context.resume().catch(() => { /* The next tap tries again. */ });
    } else {
      this.context?.suspend();
    }
  }

  private open() {
    askPhone();
    const context = new AudioContext({latencyHint: "interactive"});
    context.onstatechange = () => { tunes.share(context.state === "running"); this.tell(); };
    const guard = new DynamicsCompressorNode(context, {threshold: -9, knee: 6, ratio: 12, attack: 0.002, release: 0.2});
    // Browsers make the output of a compressor louder by a fixed amount that follows from its settings; this takes it back.
    guard.connect(new GainNode(context, {gain: 10 ** (-MAKEUP / 20)})).connect(context.destination);
    this.guard = guard;
    for (const layer of Object.keys(LEVEL) as Layer[]) {
      this.layers[layer] = new GainNode(context, {gain: LEVEL[layer]});
      this.layers[layer].connect(guard);
    }
    this.context = context;
    this.mix();
    return context;
  }

  /** Call it whenever the viewer moves or the sky changes; the sounds change over by themselves. */
  ambience(place: Place) {
    if (place.island === this.place.island && place.phase === this.place.phase) return;
    this.place = place;
    if (this.context) this.mix();
  }

  private mix() {
    this.blend(Object.fromEntries(Object.entries(heardAt(this.place)).map(([loop, level]) => [loop, {level, pan: 0}])), TRAVEL);
  }

  /** Changes over to these loops in so many seconds; those that are not named fall silent. */
  blend(heard: Blend, seconds: number) {
    const context = this.context;
    if (!context) return;
    for (const loop of Object.keys(LOOPS) as Loop[]) {
      const {level, pan} = heard[loop] ?? {level: 0, pan: null};
      let voice = this.loops.get(loop);
      if (!voice) {
        if (!level) continue;
        voice = {level: new GainNode(context, {gain: 0}), side: new StereoPannerNode(context, {pan: pan ?? 0}), copies: new Set(), over: false};
        voice.level.connect(voice.side).connect(this.layers.ambience);
        this.loops.set(loop, voice);
        this.repeat(loop, voice);
      }
      voice.level.gain.cancelScheduledValues(context.currentTime);
      voice.level.gain.setTargetAtTime(level, context.currentTime, seconds / 3);
      if (pan === null) continue;
      voice.side.pan.cancelScheduledValues(context.currentTime);
      voice.side.pan.setTargetAtTime(pan, context.currentTime, seconds / 3);
    }
  }

  /** Ends a loop and frees its memory, about 14 MB each. */
  drop(loop: Loop) {
    const voice = this.loops.get(loop);
    if (!voice) return;
    voice.over = true;
    voice.copies.forEach((copy) => copy.stop());
    voice.side.disconnect();
    this.loops.delete(loop);
    this.files.delete(loop);
  }

  /** Takes away what is higher than this from everything, as distance does. */
  muffle(hertz: number, seconds: number) {
    const {context, guard} = this;
    if (!context || !guard) return;
    if (!this.far) {
      this.far = new BiquadFilterNode(context, {type: "lowpass", frequency: hertz, Q: 0.5});
      this.far.connect(guard);
      for (const layer of Object.values(this.layers)) { layer.disconnect(); layer.connect(this.far); }
    }
    this.far.frequency.cancelScheduledValues(context.currentTime);
    this.far.frequency.setTargetAtTime(hertz, context.currentTime, seconds / 3);
  }

  /** Null when it cannot be had now. */
  file(name: string) {
    let found = this.files.get(name);
    if (!found) {
      found = fetch(`/sounds/${name}.mp3`).then((response) => response.ok ? response.arrayBuffer() : Promise.reject()).then((data) => this.context!.decodeAudioData(data)).catch(() => {
        this.files.delete(name);
        return null;
      });
      this.files.set(name, found);
    }
    return found;
  }

  /** Copies that overlap: the end of one and the start of the next hold the same sound, so their fades add up to it. */
  private async repeat(loop: Loop, voice: Voice) {
    const buffer = await this.file(loop);
    const context = this.context!;
    if (voice.over) return;
    if (!buffer) {
      setTimeout(() => { if (!voice.over) this.repeat(loop, voice); }, 20000);
      return;
    }
    const seconds = LOOPS[loop];
    const copy = (at: number) => {
      const source = new AudioBufferSourceNode(context, {buffer});
      const fade = new GainNode(context, {gain: 0});
      fade.gain.setValueAtTime(0, at);
      fade.gain.linearRampToValueAtTime(1, at + OVERLAP);
      fade.gain.setValueAtTime(1, at + seconds);
      fade.gain.linearRampToValueAtTime(0, at + seconds + OVERLAP);
      source.connect(fade).connect(voice.level);
      voice.copies.add(source);
      source.onended = () => voice.copies.delete(source);
      source.start(at);
      source.stop(at + seconds + OVERLAP);
      // The clock of the context stands still while it is suspended, and so do its sources: one copy starts the next.
      const half = new ConstantSourceNode(context, {offset: 0});
      half.connect(context.destination);
      half.start(at);
      half.stop(at + seconds / 2);
      half.onended = () => { if (!voice.over) copy(at + seconds); };
    };
    copy(context.currentTime + 0.05);
  }

  /** Fetches sounds ahead of their first use. Does nothing while the sound is off. */
  prepare(names: string[]) {
    if (this.on && this.context) names.forEach((name) => this.file(name));
  }

  /** `wait` in seconds. A sound that is not there in time is left out. */
  async play(note: Note, wait: number, late = LATE) {
    const context = this.context;
    if (!this.on || context?.state !== "running") return;
    const due = context.currentTime + wait;
    const buffer = await this.file(note.sound);
    if (!buffer || !this.on || context.state !== "running" || context.currentTime - due > late) return;
    const at = Math.max(due, context.currentTime, note.last ? this.quiet : 0);
    this.start(buffer, note, at);
    if (!note.moment) return;
    this.quiet = at + buffer.duration * 0.6;
    this.duck(at, buffer.duration);
  }

  private start(buffer: AudioBuffer, note: Omit<Note, "sound">, at: number) {
    const source = new AudioBufferSourceNode(this.context!, {buffer, playbackRate: note.rate ?? 1});
    const level = new GainNode(this.context!, {gain: note.gain ?? 1});
    const place = new StereoPannerNode(this.context!, {pan: note.pan ?? 0});
    source.connect(level).connect(place).connect(this.layers[note.moment ? "moment" : "effect"]);
    source.start(at);
    return source;
  }

  /** Plays at once what has been fetched already, and answers with the way to stop it. */
  strike(buffer: AudioBuffer, note: Omit<Note, "sound" | "moment" | "last">): () => void {
    const source = this.start(buffer, note, this.context!.currentTime);
    return () => source.stop();
  }

  private duck(at: number, seconds: number) {
    const {gain} = this.layers.ambience;
    gain.cancelScheduledValues(at);
    gain.setTargetAtTime(LEVEL.ambience * DUCK, at, 0.08);
    gain.setTargetAtTime(LEVEL.ambience, at + seconds * 0.7, 0.8);
    setTimeout(() => tunes.hush(seconds * 0.7), (at - this.context!.currentTime) * 1000);
  }
}

export const sound = new Sound();
