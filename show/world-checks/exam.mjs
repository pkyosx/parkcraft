// The exam hall of the gate: EXAMS=story ./with.sh 60 day 80 node exam.mjs <name>, with PORT from with.sh. Follows one round of the story and checks in every frame that nobody is drawn twice, and afterwards how each exam was shown. EXAMS=full and EXAMS=empty only take pictures of the hall with every seat taken and with names on the board. Screenshots in shots/, wide, on a phone and without motion.
import {launch} from "./browser.mjs";
const name = process.argv[2] ?? "exam", kind = process.env.EXAMS, b = await launch(), phone = {viewport: {width: 390, height: 664}, deviceScaleFactor: 2, hasTouch: true, isMobile: true};
let failed = 0;
const say = (ok, ...what) => { if (!ok) failed++; console.log(ok ? "ok" : "NOT OK", ...what); };
// Looks at every frame right after it was drawn.
const watch = () => {
  const seen = window.seen = {frames: 0, wrong: [], shows: {}, waiting: 0, seated: 0, wall: 0};
  const wrong = (what) => { if (seen.wrong.length < 10 && !seen.wrong.includes(what)) seen.wrong.push(what); };
  const twice = (ids) => ids.filter((id, n) => ids.indexOf(id) !== n);
  const frame = park.frame.bind(park);
  park.frame = () => {
    frame();
    const {exam, drawn} = park, now = performance.now();
    seen.frames++;
    for (const id of twice(drawn.spots.map(({id}) => id))) wrong(`${id} is drawn twice`);
    for (const id of twice(drawn.tags.map(({id}) => id))) wrong(`${id} is named twice`);
    if (!exam) return;
    for (const {id, cell} of drawn.spots) {
      if (exam.hidden.has(id) && cell !== "exam") wrong(`${id} is in ${cell} during the exam`);
      const show = seen.shows[id] ??= {phases: {}};
      if (!exam.hidden.has(id)) show.outside ??= {at: now, cell};
    }
    for (const {by} of drawn.bubbles) if (exam.hidden.has(by)) wrong(`${by} speaks during the exam`);
    for (const {one: {id}, act: {phase}} of exam.players) {
      const phases = (seen.shows[id] ??= {phases: {}}).phases;
      (phases[phase] ??= {from: now}).to = now;
    }
    seen.waiting = Math.max(seen.waiting, exam.waiting); seen.seated = Math.max(seen.seated, exam.players.length);
    if (exam.passed.length) seen.wall++;
  };
};
await Promise.all(Object.entries({wide: {viewport: {width: 1440, height: 900}}, phone, calm: {...phone, reducedMotion: "reduce"}}).map(async ([size, options]) => {
  const g = await (await b.newContext(options)).newPage(), calm = size === "calm";
  g.on("pageerror", (e) => say(false, size, e.message));
  await g.addInitScript(() => localStorage.setItem("octopark-met", "yes"));
  await g.goto(`http://127.0.0.1:${process.env.PORT}/?island=gate&zone=1${size === "wide" ? "" : "&cell=exam"}`);
  await g.waitForFunction("window.park?.data.overview");
  await g.evaluate(watch);
  const shot = async (what, when, timeout = 60000) => {
    const there = await g.waitForFunction(when, null, {timeout, polling: 100}).then(() => true, () => false);
    say(there, size, what);
    if (there) await g.screenshot({path: `shots/${name}-${size}-${what}.png`});
  };
  if (kind !== "story") {
    await shot(kind, `park.exam && !park.flying && !park.sprites.working && !park.art.loading && ${kind === "full" ? "park.exam.players.length === 6 && park.exam.waiting === 3" : "!park.exam.players.length && park.exam.passed.length > 0"}`);
    await g.evaluate(() => park.go({island: "gate", zone: 1, cell: "exam"})); await g.waitForTimeout(2500);
    await g.screenshot({path: `shots/${name}-${size}-${kind}-cell.png`});
    const {wrong, frames} = await g.evaluate("window.seen"), sat = await g.evaluate("new Set(park.drawn.spots.filter(({cell}) => cell === 'exam').map(({x, y}) => `${x} ${y}`)).size");
    say(!wrong.length && sat === (kind === "full" ? 6 : 0), size, `${sat} at desks of their own in ${frames} frames`, wrong.join("; "));
    return;
  }
  const phase = (id, phase) => `park.exam?.players.some(({one, act}) => one.id.endsWith("${id}") && act.phase === "${phase}")`;
  await shot("opened", `${phase("opened", "writes")} && park.drawn.spots.length`);
  if (!calm) await shot("comes", phase("quick", "comes"));
  await shot("writes", phase("quick", "writes"));
  await shot("passed", phase("quick", "told"));
  await shot("resting", phase("rests", "told"));
  if (!calm) await shot("leaves", phase("rests", "leaves"));
  await shot("wall", "park.exam?.passed.length > 0");
  const seen = await g.evaluate("window.seen"), of = (what) => Object.entries(seen.shows).find(([id]) => id.startsWith("ex-0-") && id.endsWith(what))?.[1] ?? {phases: {}};
  const long = ({from, to} = {from: 0, to: 0}) => (to - from) / 1000;
  say(!seen.wrong.length, size, `nobody is drawn twice in ${seen.frames} frames`, seen.wrong.join("; "));
  say(!Object.keys(of("early").phases).length, size, "an exam decided before the page opened is not shown");
  say(of("opened").phases.writes && !of("opened").phases.comes, size, "who was there already does not walk in");
  const quick = of("quick").phases;
  say((calm ? long(quick.writes) > 13 : long(quick.comes) > 3 && long(quick.writes) > 9) && long(quick.told) > 3, size, "the exam takes its time:", [quick.comes, quick.writes, quick.told].map((one) => long(one).toFixed(1)).join(" "));
  for (const what of ["talks", "walks"]) say(Object.keys(of(what).phases).length && !of(what).phases.told, size, what, "on the island already, which ends the exam before its result");
  say(of("rests").phases.told && Boolean(of("rests").phases.leaves) === !calm && !of("rests").outside, size, "who has to rest leaves and is not on the island");
  say(Object.keys(of("vanishes").phases).length && !of("vanishes").phases.told, size, "who vanishes gets no result");
  if (size === "wide") for (const what of ["quick", "talks", "walks"]) say(of(what).outside, size, what, "is on the island afterwards, first in", of(what).outside?.cell);
  if (calm) say(!Object.values(seen.shows).some(({phases}) => phases.comes || phases.leaves), size, "nobody walks");
  say(!seen.waiting && seen.seated <= 6, size, `at most ${seen.seated} seated, and a seat for everybody`);
}));
await b.close();
process.exit(failed ? 1 : 0);
