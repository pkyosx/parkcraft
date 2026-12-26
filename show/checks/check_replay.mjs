// How long whole replays take, that every step has time to finish, and which moments are marked.
import {build} from "esbuild";
import {readFileSync, readdirSync} from "node:fs";
await build({stdin: {contents: 'export * from "./src/replay"; export {paceOf} from "./src/moments"; export {reversi} from "./src/reversi"; export {hearts} from "./src/hearts"; export {ninetynine} from "./src/ninetynine";', resolveDir: ".", loader: "ts"}, bundle: true, format: "esm", platform: "node", external: ["react", "react-dom"], outfile: "node_modules/.replay.mjs", define: {AUDIENCE: "false"}});
const {paceOf, startsOf, marksOf, incidentsOf, askedFor, ...games} = await import("../node_modules/.replay.mjs");
let bad = 0;
const want = (ok, what) => { bad += !ok; console.log(ok ? "ok " : "BAD", what); };
for (const file of readdirSync("games").filter((name) => name.endsWith(".json") && !name.startsWith("ranking"))) {
  const {game, events} = JSON.parse(readFileSync(`games/${file}`));
  const {framesOf} = games[game];
  const starts = startsOf(events, framesOf);
  const enough = events.every((event, step) => starts[step + 1] - starts[step] >= framesOf(event) * 1000 / 30 / paceOf(event) + 400 || step > 0 && event.position.phase === "passing");
  want(enough && starts.length === events.length + 1, `${file}: ${(starts.at(-1) / 1000).toFixed(0)}s for ${events.length - 1} steps; ${marksOf(events).map(({title, step, from}) => `${title}@${from}-${step}`).join(" ")}`);
}
const made = [{opening: true, auto: true}, {auto: true, seat: 1}, {fault: "steps", seat: 2}, {rejected: [{reason: "x"}]}, {rejected_count: 2}, {seat: 1}];
want(incidentsOf(made).map(({step}) => step).join() === "1,2,3,4", "timeouts, faults and refusals are listed, the random opening is not");
want([{x: 3, y: 4}, {to: {x: 9, y: 1}}, {type: "pass"}, {card: "QS"}, {cards: ["2C", "3C"]}, "raw", null, {odd: 1}].map(askedFor).join("|") === '下在 C4|下在 （9, 1）|停一手|打出 QS|傳 2C、3C|raw||{"odd":1}', "whatever a script asked for can be shown");
process.exitCode = bad ? 1 : 0;
