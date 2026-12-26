// How long viewers keep a final position, and what comes after it. node checks/check_hold.mjs
import {build} from "esbuild";
await build({entryPoints: ["src/feed.ts"], bundle: true, format: "esm", platform: "node", outfile: "node_modules/.feed.mjs"});
const {Station} = await import("../node_modules/.feed.mjs");
let bad = 0;
const want = (ok, what) => { bad += !ok; console.log(ok ? "ok " : "BAD", what); };

const END = Date.parse("2026-01-01T00:00:00Z"), DELAY = 8000, HOLD = 20000;
const iso = (at) => new Date(at).toISOString();
let clock = END;
Date.now = () => clock;
const game = {kind: "reversi", title: "黑白棋"};
const table = (show, more) => ({table: 1, show, kind: "exhibition", game, players: [], started_at: iso(END - 60000), ended_at: null, next_at: null, ...more});

/** `starts` is when the next match starts, on the clock of the server. */
async function watch(starts, hold_ms) {
  globalThis.fetch = async (url) => ({ok: true, status: 200, json: async () => url === "/api/live" ?
    {now: iso(clock), delay_ms: DELAY, hold_ms, poll_ms: 5000, tables: [clock >= starts ? table("next", {started_at: iso(starts)}) : table("last", {ended_at: iso(END), next_at: iso(starts)})]} :
    {from: 0, events: [], ended_at: iso(END), match: null}});
  clock = END;
  const station = new Station();
  await station.poll();
  const channel = station.open(station.tables[0]);
  const seen = {};
  // From here on the time is that of the picture, which is behind the server.
  for (let passed = -DELAY; passed <= 60000; passed += 1000) {
    clock = END + DELAY + passed;
    await station.poll();
    if (channel.rested()) seen.rested ??= passed;
    if (channel.over() && station.after(channel)) seen.next ??= passed;
  }
  return seen;
}
let seen = await watch(END + HOLD, HOLD);
want(seen.rested === HOLD && seen.next === HOLD, `the next match is ready: the result stays for the whole time, ${JSON.stringify(seen)}`);
seen = await watch(END + HOLD + 30000, HOLD);
want(seen.rested === HOLD && seen.next === HOLD + 30000, `the next match is announced: the introduction has all of its time, ${JSON.stringify(seen)}`);
seen = await watch(END + 12000 + 30000, 12000);
want(seen.rested === 12000, "the server says how long");
process.exitCode = bad ? 1 : 0;
