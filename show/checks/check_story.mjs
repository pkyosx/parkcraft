// The story at the end of real matches: every number follows from the record, without its occasion there is none, and it comes with the places, not before. node checks/check_story.mjs
import {build} from "esbuild";
import {readFileSync, readdirSync} from "node:fs";
import {createElement} from "react";
import {renderToStaticMarkup} from "react-dom/server";
await build({stdin: {contents: 'export {reversi} from "./src/reversi"; export {hearts} from "./src/hearts"; export {ninetynine} from "./src/ninetynine"; export {marked} from "./src/recap"; export {Finale} from "./src/finale"; export {looksOf} from "./src/look";', resolveDir: ".", loader: "ts"}, bundle: true, format: "esm", platform: "node", external: ["react", "react-dom", "react/jsx-runtime"], outfile: "node_modules/.story.mjs", define: {AUDIENCE: "false", ISLANDS: "[]"}});
const {marked, Finale, looksOf, ...games} = await import("../node_modules/.story.mjs");
let bad = 0, checked = 0;
const want = (ok, ...what) => { checked++; if (!ok) { bad++; console.log("BAD", ...what); } };
const same = (a, b) => JSON.stringify(a) === JSON.stringify(b);

const names = ["甲甲", "乙乙", "丙丙", "丁丁"];
const players = names.map((name) => ({id: name, name, version: 1}));
const told = (game, events) => games[game].endingOf(events, players.slice(0, game === "reversi" ? 2 : 4)).story ?? [];

// The same stories, worked out here from the discs on the board and the cards played.
const RANKS = ["2", "3", "4", "5", "6", "7", "8", "9", "10", "J", "Q", "K", "A"];
const worth = (card) => card === "QS" ? 13 : card.endsWith("H") ? 1 : 0;
const EXPECTED = {
  reversi(events) {
    const leads = events.map(({position: {board}}) => [...board.join("")].reduce((lead, disc) => lead + (disc === "B") - (disc === "W"), 0));
    const end = leads.at(-1);
    if (!end) return [];
    const [winner, loser] = end > 0 ? names : [names[1], names[0]];
    const behind = Math.max(...leads.map((lead) => -lead * Math.sign(end)));
    return [...behind >= 10 ? [{say: `${winner}最多落後 ${behind} 顆，最後逆轉！`}] : [], ...Math.abs(end) <= 4 ? [{say: `${loser}只差最後一手，下次再來！`}] : []];
  },
  hearts(events) {
    const plays = events.filter(({action}) => action === "play");
    const tricks = Array.from({length: 13}, (_, n) => {
      const four = plays.slice(n * 4, n * 4 + 4);
      const following = four.filter(({card}) => card.at(-1) === four[0].card.at(-1));
      const {seat} = following.reduce((best, play) => RANKS.indexOf(play.card.slice(0, -1)) > RANKS.indexOf(best.card.slice(0, -1)) ? play : best);
      return {number: n + 1, seat, cards: four.map(({card}) => card), points: four.reduce((sum, {card}) => sum + worth(card), 0)};
    });
    const points = [1, 2, 3, 4].map((seat) => tricks.filter((trick) => trick.seat === seat).reduce((sum, trick) => sum + trick.points, 0));
    const [first, second] = [...points].sort((a, b) => a - b);
    const gap = second - first, seat = points.indexOf(second) + 1;
    const trick = tricks.filter((some) => some.seat === seat && some.points >= gap).at(-1);
    if (points.includes(26) || gap < 1 || gap > 5 || !trick) return [];
    return [{seat, say: `只差 ${gap} 分，差在第 ${trick.number} 墩那${trick.cards.includes("QS") ? "張黑桃 Q" : trick.points === 1 ? "張紅心" : ` ${trick.points} 分`}`}];
  },
  ninetynine: () => [],
};

/** The end as it is on screen so many milliseconds after the result. */
const shown = (game, events, after) => {
  const cast = players.slice(0, game === "reversi" ? 2 : 4);
  return renderToStaticMarkup(createElement(Finale, {scene: {ended: true, after, still: after === Infinity}, ending: games[game].endingOf(events, cast), players: cast, looks: looksOf(cast)}));
};

for (const file of readdirSync("games").filter((name) => !name.startsWith("ranking") && name.endsWith(".json"))) {
  const {game, events, participants} = JSON.parse(readFileSync(`games/${file}`));
  const story = told(game, events);
  want(same(story, EXPECTED[game](events)), file, "tells", story, "instead of", EXPECTED[game](events));
  want(same(told(game, marked(events)), story), file, "the recap tells", told(game, marked(events)));
  for (const {say} of story) {
    want([0, 1000, 1699].every((after) => !shown(game, events, after).includes(say)), file, "told before the places:", say);
    want([1700, 8000, Infinity].every((after) => shown(game, events, after).split(say).length === 2), file, "not told once:", say);
  }
  want(story.length > 0 || !shown(game, events, Infinity).includes("story"), file, "an empty story");
  console.log(file, games[game].endingOf(events, participants).story?.map(({say, seat}) => (seat ? `${participants[seat - 1].name}: ` : "") + say).join(" / ") || "-");
}

// Reversi: where the winner was at worst, and how it ended.
{
  const match = (behind, scores, winner) => [[2, 2], winner === 1 ? [10, 10 + behind] : [10 + behind, 10], scores].map((now, step) => ({position: {scores: now, winner: step === 2 ? winner : undefined}}));
  const says = (...from) => told("reversi", match(...from)).map(({say}) => say);
  const back = (name, count) => `${name}最多落後 ${count} 顆，最後逆轉！`, close = (name) => `${name}只差最後一手，下次再來！`;
  for (const [from, expected] of [
    [[9, [40, 24], 1], []], [[10, [40, 24], 1], [back("甲甲", 10)]], [[9, [24, 40], 2], []], [[10, [24, 40], 2], [back("乙乙", 10)]],
    [[0, [34, 30], 1], [close("乙乙")]], [[0, [34, 29], 1], []], [[0, [30, 34], 2], [close("甲甲")]], [[0, [29, 34], 2], []],
    [[10, [33, 31], 1], [back("甲甲", 10), close("乙乙")]], [[20, [32, 32], undefined], []],
  ]) want(same(says(...from), expected), "reversi", from, "tells", says(...from), "instead of", expected);
}

// Hearts: who took which cards in which trick, and the points that came of it.
{
  const match = (tricks, scores, taken = scores) => [
    ...tricks.map(([number, winner, ...cards]) => ({action: "play", position: {trick: {number, winner, points: cards.reduce((sum, card) => sum + worth(card), 0), plays: cards.map((card, at) => ({seat: at + 1, card}))}}})),
    {action: "play", position: {scores, points_taken: taken, winners: scores.flatMap((points, at) => points === Math.min(...scores) ? [at + 1] : []), trick: {number: 13, winner: 1, points: 0, plays: []}}},
  ];
  const one = ["2H", "3C", "4C", "5C"], three = ["2H", "3H", "4H", "5C"], four = ["2H", "3H", "4H", "5H"], queen = ["QS", "2S", "3S", "4S"], both = ["QS", "2H", "3H", "4S"];
  for (const [what, tricks, scores, expected, taken] of [
    ["one heart", [[3, 2, ...one], [5, 2, ...one], [6, 3, ...four]], [1, 2, 11, 12], [{seat: 2, say: "只差 1 分，差在第 5 墩那張紅心"}]],
    ["several hearts", [[4, 3, ...three], [8, 3, ...one]], [2, 11, 4, 9], [{seat: 3, say: "只差 2 分，差在第 4 墩那 3 分"}]],
    ["the queen alone", [[7, 4, ...queen]], [16, 15, 10, 13], [{seat: 4, say: "只差 3 分，差在第 7 墩那張黑桃 Q"}]],
    ["the queen with hearts", [[10, 1, ...both]], [15, 11, 16, 17], [{seat: 1, say: "只差 4 分，差在第 10 墩那張黑桃 Q"}]],
    ["5 points", [[9, 1, ...both]], [15, 10, 16, 17], [{seat: 1, say: "只差 5 分，差在第 9 墩那張黑桃 Q"}]],
    ["6 points", [[9, 1, ...both]], [16, 10, 17, 18], []],
    ["no trick large enough", [[2, 2, ...one], [3, 2, ...one], [4, 2, ...one]], [1, 3, 11, 11], []],
    ["two in second place", [[2, 2, ...one], [9, 4, ...one]], [2, 3, 18, 3], [{seat: 2, say: "只差 1 分，差在第 2 墩那張紅心"}]],
    ["the same points for the first two", [[2, 2, ...one]], [1, 1, 12, 12], []],
    ["everything taken", [[2, 1, ...one]], [0, 26, 26, 26], [], [26, 0, 0, 0]],
  ]) {
    const found = told("hearts", match(tricks, scores, taken));
    want(same(found, expected), what, "tells", found, "instead of", expected);
  }
  // Nobody is named, so the words belong under the one they are about.
  const events = match([[2, 2, ...one], [9, 4, ...one]], [2, 3, 18, 3]);
  const row = shown("hearts", events, Infinity).split("<li>").find((part) => part.includes("只差"));
  want(row?.includes("乙乙"), "told under", row);
}
console.log("checked", checked, "problems", bad);
process.exitCode = bad ? 1 : 0;
