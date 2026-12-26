// The page /watch without a browser: a finished match starts at its first step and goes on by itself. node checks/check_watch.mjs
import {readFileSync} from "node:fs";
import vm from "node:vm";

let bad = 0;
const want = (ok, what) => { bad += !ok; console.log(ok ? "ok " : "BAD", what); };
const node = () => ({dataset: {}, style: {}, children: [], hidden: false, textContent: "", append() {}, replaceChildren() {}, setAttribute() {}, removeAttribute() {}});
const settled = () => new Promise((resolve) => setTimeout(resolve));

async function open({over, still = false, simulation = false, archive = false}) {
  const parts = {}, timers = new Map();
  let count = 0;
  const select = (id) => parts[id] ??= node();
  const position = (step) => ({step, result: over && step === 4 ? "score" : undefined});
  const events = [0, 1, 2, 3, 4].map((step) => ({position: position(step)}));
  const match = (id) => ({id, game: "reversi", version: 1, players: ["海獺", "限制派"], events, position: position(4), rules: {goal: "棋子多的贏。"}, simulation, limits: simulation ? {steps: 1000000, memory_bytes: 16 * 2 ** 20} : undefined});
  const matches = [match("one"), match("two")];
  const page = vm.createContext({
    select, URL, Date, Boolean, console, location: {href: "http://park/watch?match=one"},
    document: {hidden: false, createElement: node}, matchMedia: () => ({matches: still}),
    setInterval: (run, pause) => { timers.set(++count, {run, pause}); return count; }, clearInterval: (id) => timers.delete(id),
    json: async (url) => url === "/api/lobby" ? {games: [{id: "reversi", kind: "reversi", version: 1, rules: {title: "黑白棋"}}], matches: [...matches]} : matches.find(({id}) => url.endsWith(id)),
    renderers: {reversi: {summary: () => "", names: (players) => players, status: (_, {step, result}) => `${step}${result ?? ""}`, draw() {}, step: () => "", event: () => ""}},
    drawScores() {}, faultOf: () => "", incidentLabel: () => "", clock: () => "", el: node, downloadButtons: () => [], Option: class {},
  });
  page.window = page;
  if (archive) page.archive = {};
  vm.runInContext(readFileSync(new URL("../../web/watch.js", import.meta.url), "utf8"), page);
  await settled();
  const ticking = () => [...timers.values()].filter(({pause}) => pause < 5000);
  return {
    parts, page, ticking, at: () => parts.matchStatus.textContent, tick: () => ticking().forEach(({run}) => run()),
    poll: async () => { [...timers.values()].filter(({pause}) => pause === 5000).forEach(({run}) => run()); await settled(); },
  };
}

for (const archive of [false, true]) {
  const it = await open({over: true, archive});
  const seen = [it.at()];
  want(it.parts.play.textContent === "暫停", "it plays by itself");
  for (let n = 0; n < 4; n++) { it.tick(); await it.poll(); seen.push(it.at()); }
  want(seen.join() === "0,1,2,3,4score", `${archive ? "a downloaded match" : "a match"} goes from the start to the result: ${seen}`);
  want(!it.ticking().length && it.parts.play.textContent === "重播", "it stops at the result");
  await it.poll();
  want(it.at() === "4score", "reading the list again does not start it once more");
  it.parts.play.onclick();
  want(it.at() === "0" && it.ticking().length === 1, "it can be played again");
  it.tick(); it.parts.previous.onclick();
  want(it.at() === "0" && !it.ticking().length && it.parts.play.textContent === "播放", "picking a step stops it");
  it.parts.live.onclick();
  want(it.at() === "4score", "the result is one click away");
}
{
  const it = await open({over: true});
  it.tick(); it.tick();
  it.page.document.hidden = true; it.tick();
  want(it.at() === "2", "it waits while nobody looks");
  it.page.document.hidden = false;
  it.parts.tables.onchange({target: {value: "two"}});
  want(!it.ticking().length, "the old match does not go on while another is read");
  await settled();
  want(it.at() === "0" && it.ticking().length === 1, "another match starts at its first step");
}
{
  const it = await open({over: true, still: true});
  want(it.at() === "0" && !it.ticking().length && it.parts.play.textContent === "播放", "with reduced motion it waits at the first step");
  it.parts.play.onclick(); it.tick();
  want(it.at() === "1", "and plays when asked");
}
{
  const it = await open({over: false});
  want(it.at() === "4" && !it.ticking().length && it.parts.play.hidden, "a match that is still on shows its latest step");
}
{
  const it = await open({over: true, simulation: true});
  want(!it.parts.limits.hidden && it.parts.limitsText.textContent.includes("100 萬步、記憶體 16 MB") && !it.parts.goal.textContent.includes("萬步"), "the limits of a script are apart from the goal");
  want((await open({over: true})).parts.limits.hidden, "other matches have no such line");
  const html = readFileSync(new URL("../../web/watch.html", import.meta.url), "utf8");
  want(/<details id="limits"[^>]*>/.test(html) && !/<details id="limits"[^>]*\bopen\b/.test(html), "the limits are folded");
}
process.exitCode = bad ? 1 : 0;
