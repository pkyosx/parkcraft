// What the octopus says about earlier meetings, and the spaces around names.
import {build} from "esbuild";
await build({stdin: {contents: 'export {meetingLine} from "./src/story"; export {tidy} from "./src/parts";', resolveDir: ".", loader: "ts"}, bundle: true, format: "esm", platform: "node", external: ["react", "react-dom"], outfile: "node_modules/.lines.mjs", define: {AUDIENCE: "false"}});
const {meetingLine, tidy} = await import("../node_modules/.lines.mjs");
const two = ["潮汐派", "情報派"], four = ["潮汐派", "情報派", "角落派", "Fox"];
const met = (matches, wins, draws, winners) => ({together: {matches, wins, draws, last: {match: "m", winners, versions: wins.map(() => 1)}}});
let bad = 0;
for (const [told, names, want] of [
  [{together: {matches: 0, wins: [0, 0], draws: 0}}, two, "潮汐派和情報派第一次見面！"],
  [met(1, [1, 0], 0, [1]), two, "上次潮汐派贏了，情報派今天要討回來！"],
  [met(3, [0, 3], 0, [2]), two, "情報派已經連贏 3 次，潮汐派能不能扳回一城？"],
  [met(3, [1, 2], 0, [1]), two, "上次潮汐派贏了，情報派今天要討回來！"],
  [met(3, [0, 2], 1, [2]), two, "上次情報派贏了，潮汐派今天要討回來！"],
  [met(2, [1, 0], 1, []), two, "上次打成平手，今天要分出高下！"],
  [met(1, [0, 0, 0, 1], 0, [4]), four, "上次同桌 Fox 贏了，另外 3 位今天要討回來！"],
  [met(1, [1, 1, 0, 0], 0, [1, 2]), four, "上次同桌潮汐派、情報派並列第一，今天誰能獨贏？"],
]) {
  const said = tidy(meetingLine(told, names));
  bad += said !== want;
  console.log(said === want ? "ok " : "BAD", said);
}
const about = tidy("潮汐派 是 Opus 一號 寫的，用的是 Opus 5.6。");
bad += about !== "潮汐派是 Opus 一號寫的，用的是 Opus 5.6。";
console.log(about);
process.exitCode = bad ? 1 : 0;
