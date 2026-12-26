// What the octopus says at every step of real matches: each line fits what happened, none comes back within its round, and nothing needs a later step. node checks/check_turns.mjs
import {build} from "esbuild";
import {readFileSync, readdirSync} from "node:fs";
await build({stdin: {contents: 'export {reversi} from "./src/reversi"; export {hearts} from "./src/hearts"; export {lineOf} from "./src/game"; export {inTurn} from "./src/turns"; export {marked, shotsOf} from "./src/recap";', resolveDir: ".", loader: "ts"}, bundle: true, format: "esm", platform: "node", external: ["react", "react-dom", "react/jsx-runtime"], outfile: "node_modules/.turns.mjs", define: {AUDIENCE: "false", ISLANDS: "[]"}});
const {lineOf, inTurn, marked, shotsOf, ...games} = await import("../node_modules/.turns.mjs");
let bad = 0, checked = 0;
const want = (ok, ...what) => { checked++; if (!ok) { bad++; console.log("BAD", ...what); } };

const names = ["甲甲", "乙乙", "丙丙", "丁丁"];
const players = names.map((name) => ({id: name, name, version: 1}));
const matches = Array.from({length: 24}, (_, n) => `show-${n}`);
const sum = (list) => list.reduce((a, b) => a + b, 0);
const has = (line, ...parts) => parts.every((part) => line.includes(part));

// Facts, worked out here from the record alone.
const corner = ({move}) => !!move?.piece && [1, 8].includes(move.to.x) && [1, 8].includes(move.to.y);
const pass = ({move}) => !!move && !move.piece;
const own = (events, at, like) => events.slice(0, at + 1).filter((event) => event.seat === events[at].seat && like(event)).length;
const score = ({position: {scores}}) => `${Math.max(...scores)} 比 ${Math.min(...scores)}`;
const ahead = (events, at) => Math.sign(events[at].position.scores[0] - events[at].position.scores[1]);
const steady = (events, at) => at > 20 && !!ahead(events, at) && [1, 2, 3, 4, 5, 6].every((back) => ahead(events, at - back) === -ahead(events, at));
const seatName = ({seat}) => names[seat - 1];
const trick = ({action, position}) => action === "play" ? position.trick : undefined;
const taker = (event) => names[trick(event)?.winner - 1];
const queen = (event) => trick(event)?.plays.some(({card}) => card === "QS");
const holds = ({position: {points_taken: taken}}) => taken.findIndex((points) => points >= 13 && points === sum(taken));
const unlocks = (events, at) => events[at].position.hearts_broken && !events[at - 1].position.hearts_broken;
const plain = (event) => !!trick(event)?.winner && trick(event).points >= 4 && !queen(event);

// Each kind: how its lines are told apart, and when they are true. A line that fits no kind is a mistake as well.
const KINDS = {
  reversi: [
    ["opening", /擺幾顆|隨機擺/, (events, at) => at === 1 && events[at].opening],
    ["pass", /先喝口水|這一手讓給|沒有地方可以下|只能看著/, (events, at, line) => pass(events[at]) && line.includes(seatName(events[at])) && own(events, at, pass) !== 2],
    ["pass", /又沒地方下了|順便幫大家/, (events, at, line) => pass(events[at]) && line.includes(seatName(events[at])) && own(events, at, pass) === 2],
    ["pass", /有點冷淡|認識每一格/, (events, at, line) => pass(events[at]) && line.includes(seatName(events[at])) && own(events, at, pass) >= 3],
    ["corner", /拿下角落|只有一張椅子|背後靠牆/, (events, at, line) => corner(events[at]) && line.includes(seatName(events[at]))],
    ["corner", /又拿一個角落/, (events, at, line) => corner(events[at]) && line.includes(seatName(events[at])) && own(events, at, corner) === 2],
    ["corner", /都客滿了/, (events, at) => corner(events[at]) && [0, 7].every((y) => [0, 7].every((x) => events[at].position.board[y][x] !== "."))],
    ["flips", /啪啪|換了一件衣服|跟著轉身|一陣小雨/, (events, at, line) => events[at].flipped?.length >= 7 && has(line, seatName(events[at]), `${events[at].flipped.length} 顆`)],
    ["flips", /數不過來/, (events, at, line) => events[at].flipped?.length >= 9 && has(line, seatName(events[at]), `${events[at].flipped.length} 顆`)],
    ["flips", /反超了！|一起翻面/, (events, at, line) => events[at].flipped?.length >= 7 && ahead(events, at - 1) === -ahead(events, at) && has(line, seatName(events[at]), `${events[at].flipped.length} 顆`, score(events[at]))],
    ["lead", /^換 |追過去了|棋子比較多|剛剛還是/, (events, at, line) => steady(events, at) && has(line, seatName(events[at]), score(events[at]))],
    ["lead", /又換人了|換回/, (events, at, line) => steady(events, at) && has(line, seatName(events[at]), score(events[at])) && events.slice(0, at).some((_, before) => steady(events, before))],
  ],
  hearts: [
    ["pass", /傳給左邊|傳牌時間|各傳三張|往左邊走/, (events, at) => at === 4],
    ["clubs", /梅花 2/, (events, at, line) => events[at].card === "2C" && line.includes(seatName(events[at]))],
    ["heart", /第一張紅心|紅心開張/, (events, at, line) => events[at].card?.endsWith("H") && unlocks(events, at) && line.includes(seatName(events[at]))],
    ["unlocked", /也可以先出紅心|也可以先出了|也能先出紅心|也解禁了/, (events, at, line) => events[at].card === "QS" && unlocks(events, at) && line.includes(seatName(events[at]))],
    ["queen_out", /誰會收下/, (events, at, line) => events[at].card === "QS" && !unlocks(events, at) && !trick(events[at]).winner && line.includes(seatName(events[at]))],
    ["queen", /草莓汁先幫你|找到新家|黑桃 Q 跟著|黑桃 Q 也在裡面|壓壓驚/, (events, at, line) => !!trick(events[at])?.winner && queen(events[at]) && holds(events[at]) < 0 && has(line, taker(events[at]), `${trick(events[at]).points} 分`)],
    ["heavy", /紅心排排站|的口袋|全歸|特別喜歡/, (events, at, line) => plain(events[at]) && has(line, taker(events[at]), `${trick(events[at]).points} 分`)],
    ["heavy", /^又是/, (events, at, line) => plain(events[at]) && has(line, taker(events[at]), `${trick(events[at]).points} 分`) && events.slice(0, at).some((event) => plain(event) && taker(event) === taker(events[at]))],
    ["near", /已經 (\d+) 分|其他三位都還是 0 分|^注意|氣氛不太一樣/, (events, at, line) => trick(events[at])?.points > 0 && names[holds(events[at])] === taker(events[at]) && line.includes(taker(events[at])) && (line.startsWith("注意") || line.includes(`${sum(events[at].position.points_taken)} 分`))],
    ["all", /全收成功|全收挑戰成功|真的收齊了/, (events, at, line) => trick(events[at])?.points > 0 && events[at].position.points_taken.includes(26) && line.includes(taker(events[at]))],
    ["broken", /全收挑戰到|收不齊了|差一點就全收|不會翻過來/, (events, at, line) => trick(events[at])?.points > 0 && holds(events[at - 1]) >= 0 && Math.max(...events[at - 1].position.points_taken) >= 20 && names[holds(events[at - 1])] !== taker(events[at]) && has(line, taker(events[at]), `${trick(events[at]).points} 分`)],
  ],
};
const ENDS = {
  reversi: ({position: {scores, winner}}, line) => winner ? /獲勝|贏了|贏下/.test(line) && has(line, names[winner - 1], `${Math.max(...scores)} 比 ${Math.min(...scores)}`) && (!line.includes("只差") || Math.abs(scores[0] - scores[1]) <= 4 && line.includes(`只差 ${Math.abs(scores[0] - scores[1])} 顆`)) :
    line.includes("平手") && line.includes(String(scores[0])),
  hearts: ({position: {scores, winners, points_taken: taken}}, line) => taken.includes(26) ? line.includes(names[taken.indexOf(26)]) && /自己變成 0 分|0 分，其他三位|牠 0 分/.test(line) :
    winners.length > 1 ? has(line, winners.map((seat) => names[seat - 1]).join("、"), "並列第一", `${Math.min(...scores)} 分`) : /獲勝|贏了/.test(line) && line.includes(names[winners[0] - 1]) && (line.includes(`${Math.min(...scores)} 分`) || line.includes("一分都沒拿") && Math.min(...scores) === 0),
};
/** The line without names and numbers that change, to recognise it again. */
const shape = (line) => names.reduce((text, name) => text.replaceAll(name, "○"), line).replace(/\d+/g, "#");

const heard = new Set();
for (const file of readdirSync("games").filter((name) => !name.startsWith("ranking") && name.endsWith(".json"))) {
  const {game, events} = JSON.parse(readFileSync(`games/${file}`));
  const play = games[game], kinds = KINDS[game];
  if (!kinds) continue;
  const last = events.length - 1;
  const cast = players.slice(0, game === "hearts" ? 4 : 2);
  const recap = marked(events), shots = shotsOf(recap);
  for (const match of matches) {
    const say = (list, step, ended = false) => play.lineAt(list, step, cast, ended, match);
    const rounds = {};
    let before = "";
    for (let step = 1; step <= last; step++) {
      const line = say(events, step);
      want(say(events.slice(0, step + 1), step) === line, file, match, step, "needs a later step:", line);
      // A line is about this step, one of the two before, or the pass that has to follow.
      const about = [step, step - 1, step - 2, ...step < last && pass(events[step + 1]) ? [step + 1] : []].filter((at) => at > 0);
      const found = kinds.filter(([, words, fits]) => words.test(line) && about.some((at) => fits(events, at, line)));
      want(!line || found.length > 0, file, match, step, "does not fit:", line);
      if (game === "reversi" && step < last && pass(events[step + 1])) {
        want(line === say(events, step + 1) || kinds.some(([, words, fits]) => words.test(line) && fits(events, step, line)), file, match, step, "the pass is told late:", line);
      }
      if (line && line !== before && found.length) {
        const kind = found[0][0];
        (rounds[kind] ??= []).push(shape(line));
        heard.add(shape(line));
      }
      if (line) before = line;
      const scene = {match, events, step, players: cast, frame: 0, since: 0, still: false, ended: false, time: 0};
      if (play.framesOf(events[step])) want(lineOf(play, scene) === say(events, step - 1), file, match, step, "told before the move is over");
    }
    // Every kind has at least four lines for any occasion, except the queen of spades, which comes once.
    for (const [kind, told] of Object.entries(rounds)) {
      want(told.every((line, at) => !told.slice(Math.max(0, at - 3), at).includes(line)), file, match, kind, "comes back too early:", told.join(" / "));
    }
    const result = say(events, last, true);
    want(ENDS[game](events[last], result), file, match, "result:", result);
    heard.add(shape(result));
    for (const {step, title} of shots.slice(1, -1)) {
      if (recap[step].moment.kind !== "decisive") want(say(recap, step) === say(events, step), file, match, step, title, "the recap says", say(recap, step), "and the match", say(events, step));
    }
    want(say(recap, last, true) === result, file, match, "the recap ends with", say(recap, last, true));
    // Points that turn around at the end are told only once they have.
    const scene = {match, events, step: last, players: cast, frame: 1000, since: 1e6, still: false, ended: true, time: 0};
    want(lineOf(play, {...scene, after: 0}) === (events[last].position.points_taken?.includes(26) ? say(events, last) : result), file, match, "as the result comes:", lineOf(play, {...scene, after: 0}));
    want(lineOf(play, {...scene, after: Infinity}) === result, file, match, "after the result:", lineOf(play, {...scene, after: Infinity}));
  }
}

// Equal points: whoever has more tricks wins, and is named first. The real matches here have no such end.
{
  const {events} = JSON.parse(readFileSync("games/hearts-moon.json"));
  const end = events.at(-1);
  const ended = (seats, tricks, winner) => [...events.slice(0, -1), {...end, position: {...end.position, points_taken: [1, 2, 3, 20], scores: [0, 1, 2, 3].map((n) => seats.includes(n + 1) ? 2 : 11), winners: [winner], tie: {seats, tricks}}}];
  const lines = new Set();
  for (const match of matches) for (const [seats, tricks, winner, equal, extra] of [[[1, 3], [2, 5], 3, "丙丙、甲甲", 3], [[1, 2, 4], [6, 4, 1], 1, "甲甲、乙乙、丁丁", 2]]) {
    const line = games.hearts.lineAt(ended(seats, tricks, winner), events.length - 1, players, true, match);
    lines.add(shape(line).replace(/(○、)+/, "○、"));
    want(has(line, names[winner - 1], `${extra} 墩`, "獲勝") && (line.startsWith("同分！") || line.startsWith(`${equal} 都是 2 分`)), match, "more tricks:", line);
  }
  want(lines.size === 3, "more tricks, different lines:", [...lines].join(" / "));
}

// Open hands have a welcome of their own; with the cards face down the four others take turns.
{
  const {events: [deal]} = JSON.parse(readFileSync("games/hearts-moon.json"));
  const start = [{...deal, hands: [[], [], [], []]}];
  Object.defineProperty(globalThis, "localStorage", {value: {getItem: () => "closed"}, configurable: true});
  const closed = await import("../node_modules/.turns.mjs?closed");
  const welcomes = new Set(matches.map((match) => closed.hearts.lineAt(start, 0, players, false, match)));
  Object.defineProperty(globalThis, "localStorage", {value: {getItem: () => "open"}, configurable: true});
  const open = await import("../node_modules/.turns.mjs?open");
  const told = new Set(matches.map((match) => open.hearts.lineAt(start, 0, players, false, match)));
  want([...told].join() === "歡迎來到傷心小棧！你看得到大家的牌，牠們只看得到自己的。", "open hands:", [...told].join(" / "));
  want(welcomes.size > 1 && [...welcomes].every((line) => /會加分|紅心一張 1 分|笑得越久|點心很好吃/.test(line)), "closed hands:", [...welcomes].join(" / "));
}

// The octopus plays for both sides: twice for the first in a row of its own, once for the second.
{
  const {events} = JSON.parse(readFileSync("games/r16-140.json"));
  const [first, again] = events.flatMap(({seat}, step) => step >= 10 && seat === 1 ? [step] : []);
  const other = events.findIndex(({seat}, step) => step > first && seat === 2);
  const helped = (fault) => events.map((event, step) => [first, again, other].includes(step) ? {...event, auto: true, fault} : event);
  const said = {time: /由小章魚代打|小章魚先來|幫牠走一步/, steps: /超出運算上限/, memory: /超出記憶體上限/, error: /沒有交出可以用的一步|打了個噴嚏|這裡卡住了/};
  for (const match of matches) for (const [fault, words] of Object.entries(said)) {
    const at = (step) => games.reversi.lineAt(helped(fault), step, players.slice(0, 2), false, match);
    want(words.test(at(first)) && at(first).includes(names[0]), match, fault, at(first));
    want(words.test(at(other)) && at(other).includes(names[1]), match, fault, at(other));
    want((fault === "time" ? /繼續代打|還在幫/ : words).test(at(again)) && at(again).includes(names[0]), match, fault, "again:", at(again));
    want(new Set([first, other, again].map((step) => shape(at(step)))).size === 3, match, fault, "comes back too early");
  }
}

// The turns themselves: a whole round without repeats, in order, and lines for a special occasion first.
{
  const lines = [..."ABCD"].map((letter) => ({say: () => letter}));
  const round = (list, match, count) => Array.from({length: count}, (_, n) => inTurn(list, Array(n + 1).fill(0), match)).join("");
  for (const match of matches) {
    const told = round(lines, match, 8);
    want("ABCDABCD".includes(told.slice(0, 4)) && told.slice(4) === told.slice(0, 4), match, "goes around as", told);
    const special = round([...lines, {first: true, when: (_, nth) => nth === 2, say: () => "S"}], match, 5);
    want(special[1] === "S" && new Set(special).size === 5, match, "with a special line", special);
  }
  want(new Set(matches.map((match) => round(lines, match, 1))).size > 1, "every match begins with the same line");
}
console.log("checked", checked, "different lines heard", heard.size, "problems", bad);
process.exitCode = bad ? 1 : 0;
