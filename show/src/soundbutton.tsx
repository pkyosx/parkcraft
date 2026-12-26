import React, {useEffect, useSyncExternalStore} from "react";
import {ICON, NAME, SAID, audio} from "./audio";
import {EMBEDDED, sound} from "./sound";
import {tunes} from "./tunes";
import type {Sky} from "./world/map";

const ROUND: React.CSSProperties = {display: "grid", placeItems: "center", width: 48, height: 48, minHeight: 0, padding: 0, border: 0, borderRadius: "50%", cursor: "pointer", pointerEvents: "auto"};
const DARK = {background: "rgb(27 24 56 / .85)", color: "#fff4dc"}, LIT = {background: "#ffc862", color: "#231b1e"};
export const roundLook = (on: boolean): React.CSSProperties => ({...ROUND, ...on ? LIT : DARK});
export const useSoundState = () => useSyncExternalStore(sound.subscribe, sound.state);

/** Switches the music and the sounds together. `round` is the speaker alone, for the corner of a map. */
export function SoundButton({christmas, sky, island, round = false}: {christmas: boolean; sky: Sky; /** Where the viewer is; without it the tune of the whole park plays. */ island?: string; round?: boolean}) {
  const state = useSyncExternalStore(audio.subscribe, audio.state);
  useEffect(() => tunes.set(christmas, sky, island), [christmas, sky, island]);
  if (EMBEDDED) return null;
  return (
    <button type="button" className={`sound ${state}`} aria-pressed={state === "on"} aria-label={round ? SAID[state] : undefined} title={round ? SAID[state] : undefined} style={round ? roundLook(state === "on") : undefined} onClick={audio.toggle}>
      <span style={round ? {display: "grid", justifyItems: "center", gap: 1, fontSize: 11, lineHeight: 1.1, fontWeight: 700} : {display: "contents"}}>
        <svg viewBox="0 0 24 24" width={round && state !== "on" ? 20 : 24} height={round && state !== "on" ? 20 : 24} fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true"><path d={ICON[state === "on" ? "on" : "off"]} /></svg>
        {!round ? SAID[state] : state !== "on" && NAME}
      </span>
    </button>
  );
}
