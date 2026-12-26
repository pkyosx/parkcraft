// Open hands at every move of real matches: nobody shows a card twice, one already played, or fewer than the server counts. node checks/check_hands.mjs
// Hands come from serve.py's sample: node checks/check_hands.mjs < <(python3 checks/hands.py)
import {build} from "esbuild";
import {readFileSync} from "node:fs";
await build({stdin: {contents: 'export {hearts, heldAt} from "./src/hearts";', resolveDir: ".", loader: "ts"}, bundle: true, format: "esm", platform: "node", external: ["react", "react-dom", "react/jsx-runtime"], outfile: "node_modules/.hands.mjs", define: {AUDIENCE: "false", ISLANDS: "[]"}});
const {hearts, heldAt} = await import("../node_modules/.hands.mjs");
let bad = 0, moves = 0;
const want = (ok, ...what) => { if (!ok) { bad++; console.log("BAD", ...what); } };
for (const [name, events] of Object.entries(JSON.parse(readFileSync(0)))) {
  events.forEach((event, step) => {
    moves++;
    const last = hearts.framesOf(event);
    for (const [frame, still] of [[0, false], [last / 2, false], [last, false], [last, true]]) {
      // Only what has been on air may be needed.
      const {hands, sent} = heldAt({events: events.slice(0, step + 1), step, frame, still});
      const all = [...hands.flat(), ...(sent ?? []).flat()];
      want(new Set(all).size === all.length, name, step, frame, "shows a card twice");
      want(!events.slice(0, step + 1).some(({card}) => card && all.includes(card)), name, step, frame, "shows a card already played");
      if (event.action === "play") want(String(hands.map((cards) => cards.length)) === String(event.position.card_counts), name, step, frame, "counts differ");
      if (sent && frame < last) want(sent.every((cards) => cards.length === 3), name, step, frame, "passes", sent.map((cards) => cards.length));
      if (step && step < 5 && !(sent && frame >= last)) want(all.length === 52, name, step, frame, "lost cards while passing", all.length);
    }
  });
}
console.log("moves", moves, "problems", bad); process.exit(bad || !moves ? 1 : 0);
