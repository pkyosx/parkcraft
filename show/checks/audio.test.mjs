// The one switch for the music and the sounds, without a browser: node --experimental-strip-types --test checks/audio.test.mjs
import assert from "node:assert/strict";
import {test} from "node:test";

const define = (name, value) => Object.defineProperty(globalThis, name, {configurable: true, writable: true, value});
const {sound} = await (async () => {
  define("location", {search: ""}); define("document", {addEventListener() {}}); define("addEventListener", () => {}); define("localStorage", {getItem: () => null, setItem() {}});
  return import("../src/sound.ts");
})();
const {tunes} = await import("../src/tunes.ts"), {audio} = await import("../src/audio.ts");

const press = (music, rest) => {
  const turned = [];
  for (const [part, state] of [[tunes, music], [sound, rest]]) { part.state = () => state; part.turn = (on) => turned.push(on); }
  const shown = audio.state();
  audio.toggle();
  return [shown, ...turned];
};
for (const [music, rest, shown, musicAfter, restAfter] of [
  ["waiting", "waiting", "waiting", true, true],
  ["on", "on", "on", false, false],
  ["off", "off", "off", true, true],
  ["on", "waiting", "on", false, false],
  ["off", "waiting", "waiting", false, true],
  ["waiting", "off", "waiting", true, false],
  ["off", "on", "on", false, false],
]) test(`music ${music} and sounds ${rest} show ${shown}, and a press turns them ${musicAfter ? "on" : "off"} and ${restAfter ? "on" : "off"}`, () => assert.deepEqual(press(music, rest), [shown, musicAfter, restAfter]));
