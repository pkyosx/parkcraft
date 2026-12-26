// Every move of real matches, in quarter frames: numbers and words never run ahead of the discs and cards. node checks/check_acting.mjs
import {build} from "esbuild";
import {readFileSync, readdirSync} from "node:fs";
await build({stdin: {contents: 'export {reversi, countsAt} from "./src/reversi"; export {hearts, pointsAt} from "./src/hearts"; export {paceOf} from "./src/moments"; export {shotsOf, lengthOf} from "./src/recap";', resolveDir: ".", loader: "ts"}, bundle: true, format: "esm", platform: "node", external: ["react", "react-dom", "react/jsx-runtime"], outfile: "node_modules/.acting.mjs", define: {AUDIENCE: "false", ISLANDS: "[]"}});
const {reversi, countsAt, hearts, pointsAt, paceOf, shotsOf, lengthOf} = await import("../node_modules/.acting.mjs");
// The time the server leaves for a move, in milliseconds.
const room = (kind, event, step) => (event.moment?.hold_ms ?? 0) + (kind === "reversi" ? event.opening ? 600 : step <= 20 ? 1000 : event.position.scores[0] + event.position.scores[1] >= 59 ? 2500 : 1500 :
  event.position.phase === "passing" ? 0 : (event.action === "play" && !event.position.hearts_broken ? 1000 : 2000) + (event.position.trick?.winner ? 1000 : 0));
let bad = 0, moves = 0, most = 0;
const want = (ok, ...what) => { if (!ok) { bad++; console.log("BAD", ...what); } };
for (const file of readdirSync("games").filter((name) => !name.startsWith("ranking") && name.endsWith(".json"))) {
  const {game, events} = JSON.parse(readFileSync(`games/${file}`));
  const kind = game?.kind ?? game;
  const play = {reversi, hearts}[kind];
  if (!play) continue;
  const at = (step, frame) => ({events, step, frame, since: frame / 0.03 / paceOf(events[step]), still: false, ended: false, time: 0, players: []});
  events.forEach((event, step) => {
    if (!step) return;
    moves++;
    const total = play.framesOf(event), time = total / 0.03 / paceOf(event);
    const left = room(kind, event, step);
    if (left) most = Math.max(most, time / left);
    want(left ? time + 90 <= left : !time, file, step, "takes", Math.round(time), "of", left);
    if (kind === "reversi") {
      let last = countsAt(at(step, 0));
      const before = events[step - 1].position.scores ?? [2, 2];
      want(String(last) === String(before), file, step, "starts from", last);
      for (let frame = 0; frame <= total; frame += 0.25) {
        const now = countsAt(at(step, frame));
        const change = now.map((count, seat) => count - last[seat]);
        want(change.every((by) => Math.abs(by) <= 1), file, step, frame, "jumps", last, now);
        want(frame >= 13 || !event.flipped?.length || now[2 - event.seat] === before[2 - event.seat], file, step, frame, "counted before the first turn");
        want(frame >= total || play.landed(at(step, frame)) !== step || !event.move?.piece, file, step, frame, "told early");
        last = now;
      }
      want(String(last) === String(event.position.scores), file, step, "ends with", last, event.position.scores);
    } else if (event.position.trick?.winner) {
      const gone = total - 8;
      want(String(pointsAt(at(step, gone - 0.25))) === String(events[step - 1].position.points_taken), file, step, "points before the cards arrive");
      want(String(pointsAt(at(step, gone))) === String(event.position.points_taken), file, step, "points missing");
      want(play.landed(at(step, total - 0.25)) < step && play.landed(at(step, total)) === step, file, step, "told early");
    }
  });
  console.log(file, "recap", lengthOf(shotsOf(events)) / 1000, "s");
}
console.log("moves", moves, "fullest", most.toFixed(2), "problems", bad);
process.exitCode = bad ? 1 : 0;
