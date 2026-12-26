// The scenes picked from real matches, how long the recap takes, and that the last move is kept for the result.
import {build} from "../node_modules/esbuild/lib/main.js";
import {readFileSync, readdirSync} from "node:fs";
await build({entryPoints: ["src/recap.tsx"], bundle: true, format: "esm", platform: "node", external: ["react", "react-dom"], outfile: "node_modules/.recap.mjs", define: {AUDIENCE: "false"}});
const {shotsOf, lengthOf, highlights} = await import("../node_modules/.recap.mjs");
for (const file of readdirSync("games").filter((name) => name.endsWith(".json") && !name.startsWith("ranking"))) {
  const {events} = JSON.parse(readFileSync(`games/${file}`));
  const shots = shotsOf(events), total = lengthOf(shots) / 1000;
  const marked = events.some(({moment}) => moment);
  // A game that marks nothing shows only how it began and ended.
  const ok = (marked ? shots.length >= 4 && shots.length <= 5 && total >= 12 && total <= 24 : shots.length === 2) && shots.at(-1).step === events.length - 1;
  console.log(ok ? "ok " : "BAD", file, total + "s", shots.map(({title, step}) => `${title}@${step}`).join(" "));
  if (!ok) process.exitCode = 1;
}
// A game may tell the points only at the end, or never. It gets a recap without a deciding move, not a broken page.
{
  const {events} = JSON.parse(readFileSync("games/r16-140.json"));
  const without = (keep) => events.map((event, at) => ({...event, moment: undefined, position: {...event.position, scores: keep && at === events.length - 1 ? event.position.scores : undefined}}));
  for (const keep of [true, false]) {
    let titles = "";
    try { titles = shotsOf(without(keep)).map(({title}) => title).join(" "); } catch (error) { titles = String(error); }
    const ok = titles === `開場 ${shotsOf(events).at(-1).title}`;
    console.log(ok ? "ok " : "BAD", keep ? "points at the end only:" : "no points at all:", titles);
    if (!ok) process.exitCode = 1;
  }
}
