import React from "react";
import {renderToStaticMarkup} from "react-dom/server";
import {writeFileSync} from "node:fs";
import {Person, headTop} from "../src/kit/person";
import type {LookData, PersonPose} from "../src/kit/person";
import {Ground} from "../src/ground";
import catalog from "../../internal/looks/looks.json";

/** Draws people for looking at: node sheet.js <parts|crowd|scene|poses|hats|backs|small|box> <out.html> [seed] */
const [mode, out, seed = "1"] = process.argv.slice(2);
type Field = {id: string; many?: number; given?: boolean; drawn?: boolean; parts: {id: string; name: string}[]};
const fields = catalog.fields as Field[];
let state = Number(seed) >>> 0;
const random = () => { state = (state + 0x6d2b79f5) >>> 0; let t = Math.imul(state ^ (state >>> 15), 1 | state); t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t; return ((t ^ (t >>> 14)) >>> 0) / 4294967296; };
const pick = <V,>(list: V[]) => list[Math.floor(random() * list.length)];
const SKIN = ["porcelain", "peach", "honey", "caramel", "cocoa", "espresso"];
function anyone(): LookData {
  const look: Record<string, string | string[]> = {};
  for (const {id, parts, many, given} of fields) {
    if (given) continue;
    look[id] = many ? (random() < 0.5 ? [pick(parts).id] : []) : ["hat", "glasses", "neck", "back", "hand"].includes(id) && random() < 0.6 ? "none" : pick(parts).id;
  }
  if (look.kind === "person") look.skin = pick(SKIN);
  return look as LookData;
}
const base = {kind: "person", build: "regular", skin: "peach", hair: "short", hair_color: "brown", eyes: "round", mouth: "smile", marks: [], top: "tee", top_color: "mint", bottom: "shorts", bottom_color: "navy", shoes: "sneakers", hat: "none", glasses: "none", neck: "none", back: "none", hand: "none"} as unknown as LookData;
const svg = (w: number, h: number, box: string, inside: React.ReactNode, back = "#ffedc6") => <svg xmlns="http://www.w3.org/2000/svg" width={w} height={h} viewBox={box} style={{background: back}}>{inside}</svg>;
const name = (x: number, y: number, text: string) => <text x={x} y={y} textAnchor="middle" fontSize={24} fontFamily="PingFang TC" fill="#3b335c">{text}</text>;

/** A figure in the box the island page caches it in, with the ground line and the seat height. */
const boxed = (key: string | number, x: number, y: number, look: LookData, props: Partial<React.ComponentProps<typeof Person>>) => <g key={key} transform={`translate(${x} ${y})`}>
  <rect x={-150} y={-335} width={300} height={390} fill="none" stroke="#d9c49a" />
  {props.pose === "chair" && <path d="M-80 -36H60V-24H-80ZM-70 -24V42M50 -24V42" fill="#b98a5e" stroke="#b98a5e" strokeWidth={6} />}
  <path d="M-150 0H150" stroke="#d9c49a" />
  <Person look={look} {...props} />
</g>;
const SIX = ([
  {build: "round", hair: "twintails", hair_color: "pink", top: "sweater", top_color: "gold", bottom: "trousers", shoes: "yellow", back: "backpack"},
  {build: "tall", hair: "long", hair_color: "black", top: "shirt", top_color: "sky", bottom: "trousers", shoes: "white", glasses: "round", hand: "book", skin: "cocoa"},
  {build: "small", hair: "curly", hair_color: "red", top: "overalls", top_color: "cream", shoes: "rainboots", hand: "balloon"},
  {kind: "robot", skin: "lilac", hair: "bob", hair_color: "blue", top: "hoodie", top_color: "coral", back: "wings"},
  {kind: "fox", skin: "ginger", hat: "beanie", hair: "short", top: "striped", top_color: "navy", shoes: "boots", hand: "net"},
  {kind: "rabbit", skin: "snow", hair: "wavy", hair_color: "purple", top: "tee", top_color: "pink", bottom: "skirt", back: "cape", shoes: "sandals"},
] as Partial<LookData>[]).map((look) => ({...base, ...look}) as LookData);
const POSES: PersonPose[] = ["stand", "walk", "talk", "chair", "ground", "sleep", "away", "awaysit", "watch", "hi", "clap", "reach", "open", "high", "hold", "tickle", "self", "scratch", "cheer", "laugh", "sit"];
const HATS = ["fisher", "shell", "pineapple", "sailor", "crab", "clover"];
const night = (hex: string) => "#" + [29, 26, 74].map((to, n) => Math.round(parseInt(hex.slice(1 + n * 2, 3 + n * 2), 16) * 0.66 + to * 0.34).toString(16).padStart(2, "0")).join("");

let page: React.ReactNode;
if (mode === "poses") {
  // seed picks which block of seven rows: 1, 2, 3
  const rows = POSES.slice((Number(seed) - 1) * 7, Number(seed) * 7);
  page = svg(2000, rows.length * 215, `0 0 3720 ${rows.length * 400}`, rows.map((pose, row) => SIX.map((look, at) => [0, 1].map((frame) =>
    <g key={pose + at + frame}>{boxed(pose, 155 + at * 620 + frame * 306, row * 400 + 345, look, {pose, frame, step: frame * 0.5 + 0.25, excited: 1, time: 1})}{frame === 0 && at === 0 && name(-60 + 155, row * 400 + 390, pose)}</g>))));
} else if (mode === "hats") {
  const who = ([{hair: "curly", hair_color: "red"}, {hair: "bun"}, {kind: "cat", skin: "ginger"}, {kind: "rabbit", skin: "snow", hair: "bob", hair_color: "pink"}, {kind: "robot", skin: "lilac", hair: "none"}, {hair: "none"}, {kind: "fox", skin: "ginger", hair: "long", build: "tall"}, {kind: "bear", skin: "caramel", hair: "twintails", build: "small"}] as Partial<LookData>[]).map((look) => ({...base, ...look}) as LookData);
  page = svg(2000, 1960, "0 0 2480 2430", HATS.map((hat, row) => who.map((look, at) => <g key={hat + at}>{boxed(at, 155 + at * 310, row * 405 + 345, {...look, hat}, {pose: (Number(seed) === 2 ? "away" : "stand"), time: 1})}{at === 0 && name(60, row * 405 + 385, hat)}</g>)));
} else if (mode === "box") {
  // Everything that reaches far out, all at one place: the box around it is the room a picture of anybody needs.
  const far: Partial<LookData>[] = [{hat: "crab"}, {hat: "pineapple"}, {hair: "twintails", back: "wings"}, {hair: "bun", back: "cape"}, {hand: "balloon"}, {hand: "net"}, {hand: "flag"}];
  page = svg(2000, 1130, "-300 -500 600 600", ["tall", "round"].flatMap((build) => ["robot", "fox", "rabbit"].flatMap((kind) => (["stand", "walk", "ground", "sleep", "watch", "hi", "high", "cheer"] as const).flatMap((pose) => far.map((rest, at) =>
    <Person key={build + kind + pose + at} look={{...base, build, kind, ...rest} as LookData} pose={pose} frame={at % 2} step={at * 0.13} excited={1} time={at} shadow={false} />)))));
} else if (mode === "backs") {
  const hairs = fields.find(({id}) => id === "hair")!.parts.map(({id}) => id);
  const colors = fields.find(({id}) => id === "hair_color")!.parts.map(({id}) => id);
  const rows: Partial<LookData>[] = [{}, {kind: "cat", skin: "ginger", top: "dress"}, {kind: "fox", skin: "ginger", hat: "beret", back: "backpack", top: "hoodie"}, {kind: "robot", skin: "lilac", back: "cape"}, {kind: "bear", skin: "caramel", hat: "beanie", back: "wings", build: "round", bottom: "skirt"}, {kind: "rabbit", skin: "snow", hat: "ribbon", top: "overalls", build: "tall", neck: "scarf"}];
  page = svg(2000, 1280, `0 0 3720 2400`, rows.map((extra, row) => hairs.map((hair, at) => boxed(row + hair, 155 + at * 310, row * 400 + 345, {...base, ...extra, hair, hair_color: colors[(at + row) % colors.length]} as LookData, {pose: "away", time: 1}))));
} else if (mode === "small") {
  // Real size: somebody standing is about 90 px high. The lower half is the same people at night.
  const people = Array.from({length: 48}, () => anyone());
  const poses: PersonPose[] = ["stand", "walk", "talk", "chair", "ground", "sleep", "away", "awaysit", "watch", "hi", "clap", "high"];
  page = svg(1200, 1120, "0 0 1200 1120", <><rect x={0} y={560} width={1200} height={560} fill="#4a4470" />{[0, 560].map((top) => people.map((look, at) =>
    <Person key={top + "" + at} look={look} x={50 + (at % 12) * 100} y={top + 125 + Math.floor(at / 12) * 135} scale={0.33} pose={poses[at % 12]} frame={Math.floor(at / 12) % 2} step={at * 0.13 + 0.2} excited={1} time={1} tint={top ? night : undefined} />))}</>);
} else if (mode === "parts") {
  // One row per field, everything else unchanged.
  const rows = fields.filter(({drawn, given}) => drawn !== false && !given);
  console.log(["regular", "small", "round", "tall"].map((build) => build + " " + Math.round(headTop({...base, build}))).join(", "));
  page = svg(2000, rows.length * 172, `0 0 4000 ${rows.length * 344}`, rows.map((field, row) => field.parts.map((part, at) => {
    const extra = field.id === "hair_color" ? {hair: "long"} : field.id === "bottom" ? {top: "tee"} : {};
    const look = {...base, ...extra, [field.id]: field.many ? [part.id] : part.id} as LookData;
    return <g key={field.id + part.id} transform={`translate(${140 + at * 262} ${row * 344 + 305})`}><Person look={look} />{name(0, 32, part.name)}</g>;
  })));
} else if (mode === "crowd") {
  page = svg(2000, 2600, "0 0 2600 3420", Array.from({length: 100}, (_, at) => <g key={at} transform={`translate(${130 + (at % 10) * 260} ${340 + Math.floor(at / 10) * 336})`}><Person look={anyone()} pose={(["stand", "stand", "walk", "sit", "watch"] as const)[at % 5]} step={0.2 + at * 0.13} excited={1} time={at % 7} />{name(0, 30, String(at + 1))}</g>));
} else {
  const cells = [["garden", "花園", 0, 0, "grass"], ["gate", "城堡大門", 1, 0, "stone"], ["yard", "城牆迴廊", 2, 0, "stone"], ["signup", "報名處", 0, 1, "stone"], ["table-a", "草地", 1, 1, "grass"], ["table-b", "樹蔭", 2, 1, "grass"], ["snacks", "點心攤", 3, 1, "sand"], ["dock", "碼頭", 0, 2, "dock"], ["table-c", "海邊", 1, 2, "grass"], ["beach", "沙灘", 2, 2, "sand"]].map(([id, title, col, row, ground]) => ({id, name: title, about: "", col, row, ground})) as React.ComponentProps<typeof Ground>["cells"];
  const people = (JSON.parse(process.env.PEOPLE ?? "[]") as Partial<LookData>[]).map((look) => ({...base, ...look}) as LookData);
  while (people.length < Number(process.env.COUNT ?? 16)) people.push(anyone());
  const poses = ["stand", "walk", "stand", "watch", "sit"] as const;
  page = svg(1920, 1130, "0 0 1920 1130", <><Ground cells={cells} time={0} />{people.map((look, at) => {
    const [cell, spot] = [cells[1 + at % 9], Math.floor(at / 9)];
    return {look, at, x: 150 + (cell.col + 0.22 + 0.36 * (spot % 3) + 0.04 * (at % 3)) * 425, y: 330 + (cell.row + (at % 2 ? 0.86 : 0.72)) * 235};
  }).sort((a, b) => a.y - b.y).map(({look, at, x, y}) => <Person key={at} look={look} x={x} y={y} scale={Number(process.env.SCALE ?? 0.5)} pose={poses[at % 5]} excited={0.8} step={at * 0.3 + 0.2} flip={at % 3 === 1} time={at} />)}</>);
}
writeFileSync(out, `<!doctype html><meta charset="utf-8"><body style="margin:0">${renderToStaticMarkup(<>{page}</>)}`);
