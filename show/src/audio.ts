import {film} from "./film.ts";
import {askPhone} from "./session.ts";
import {sound} from "./sound.ts";
import {tunes} from "./tunes.ts";

/** The one switch for the music and the sounds, the same on every page. Each of them remembers its own choice, from when they had a button each. */
class ParkAudio {
  subscribe = (listener: () => void) => {
    const leave = [sound.subscribe(listener), tunes.subscribe(listener)];
    return () => leave.forEach((one) => one());
  };
  state = (): "off" | "waiting" | "on" => {
    const both = [sound.state(), tunes.state()];
    // During a film it is silent, but not because a tap is missing.
    return both.includes("on") || film.playing && both.includes("waiting") ? "on" : both.includes("waiting") ? "waiting" : "off";
  };
  toggle = () => {
    const before = this.state();
    // While both wait for a tap, one that was switched off earlier stays off.
    const next = (one: string) => before === "off" || before === "waiting" && one === "waiting";
    const music = next(tunes.state()), rest = next(sound.state());
    if (music || rest) askPhone(true);
    tunes.turn(music);
    sound.turn(rest);
  };
}
export const audio = new ParkAudio();

export const SAID = {off: "放音樂", waiting: "點一下放音樂", on: "聲音開著"};
/** While nothing is heard the button tells what it brings: a note, and below it, where there is no room for more words, NAME. */
export const NAME = "音樂";
export const ICON = {off: "M9 18V5l11-2v13M9 18a3 2.5 0 1 1-6 0a3 2.5 0 1 1 6 0M20 16a3 2.5 0 1 1-6 0a3 2.5 0 1 1 6 0", on: "M4 9.5v5h3.5L13 19V5L7.5 9.5zM16 9a4.5 4.5 0 0 1 0 6M18.5 6.5a8 8 0 0 1 0 11"};
