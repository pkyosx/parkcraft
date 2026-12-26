// Every position of real matches against the server's own rules (legal/*.legal, black and white per move).
import {build} from "../node_modules/esbuild/lib/main.js";
import {readFileSync, readdirSync} from "node:fs";
const {outputFiles: [{text}]} = await build({stdin: {contents: 'export {outlookOf} from "./src/outlook"', resolveDir: "."}, bundle: true, write: false, format: "esm", platform: "node", external: ["react"], banner: {js: ""}});
const {outlookOf} = await import("data:text/javascript;base64," + Buffer.from(text.replace(/from "react"/g, `from "${import.meta.resolve("../node_modules/react/index.js")}"`)).toString("base64"));
let checked = 0;
for (const file of readdirSync("checks/legal")) {
  const {events} = JSON.parse(readFileSync(`games/${file.replace(".legal", "")}`));
  JSON.parse(readFileSync(`checks/legal/${file}`)).forEach((want, step) => {
    const {board} = events[step].position;
    const corners = (disc) => [board[0][0], board[0][7], board[7][0], board[7][7]].filter((c) => c === disc).length;
    ["B", "W"].forEach((color, seat) => {
      const {moves, corners: held} = outlookOf(board, color);
      if (moves !== want[seat] || held !== corners(color)) { console.error(file, step, color, moves, want[seat], held); process.exitCode = 1; }
      checked++;
    });
  });
}
console.log("positions checked", checked);
