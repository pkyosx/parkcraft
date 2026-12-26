import assert from "node:assert/strict";
import {describe, it} from "node:test";
import {archipelago} from "../archipelago.ts";
import {readFileSync} from "node:fs";
import {Crowds, inView} from "../crowds.ts";
import {mapRect} from "../map.ts";
import {pressSeats} from "../press.ts";
import type {Tracked} from "../residents.ts";

const cells = [0, 1, 2].flatMap((row) => [0, 1, 2, 3].map((col) => ({col, row})));
const {sites} = archipelago(["gate", "hearts", "snow"].map((id) => ({id, cells})), 1.6), view = {w: 1000, h: 600};
const [gate, hearts] = ["gate", "hearts"].map((id) => sites.find((site) => site.id === id)!), left = mapRect(gate), right = mapRect(hearts);
/** The right edge of the view is `more` units into the island on the right. */
const until = (more: number) => ({x: right.x + more - view.w / 2, y: left.y + left.h / 2 + 100, k: 1});

describe("inView", () => {
  it("adds an island at the edge of the view, and lets it go only well beyond", () => {
    assert.deepEqual([5, -5].map((more) => inView(sites, until(more), view, ["gate"], false)), [["gate", "hearts"], ["gate"]]);
    assert.deepEqual([-5, -45, -55].map((more) => inView(sites, until(more), view, ["gate", "hearts"], false).includes("hearts")), [true, true, false]);
  });
  it("adds none while the camera flies, and keeps those that are there", () => assert.deepEqual([["gate"], ["gate", "hearts"]].map((had) => inView(sites, until(50), view, had, true)), [["gate"], ["gate", "hearts"]]));
  it("leaves out an island that is closed", () => assert.deepEqual(inView(sites.map((site) => ({...site, open: site !== hearts})), until(50), view, [], false), ["gate"]));
});

describe("Crowds", () => {
  const make = () => {
    const watched: string[][] = [], zone = (n: number, residents: number) => ({zone: n, residents, awake: residents});
    const overview = {islands: [{id: "gate", name: "", zones: [zone(1, 9), zone(2, 3)]}, {id: "hearts", name: "", zones: [zone(1, 2), zone(2, 5)]}]};
    const feed = {overview, islands: [], everybody: () => new Map<string, Tracked>(), ground: new Map(), summons: new Map(), things: new Map(), watch: (keys: string[]) => { watched.push(keys); }} as unknown as ConstructorParameters<typeof Crowds>[0];
    return {crowds: new Crowds(feed, {seatsOf: () => undefined, clearOf: () => [], smallOf: () => []}), watched, hearts: overview.islands[1].zones};
  };
  it("reads the zone in focus and the busiest one of every other island in sight, and tells the feed only of changes", () => {
    const {crowds, watched} = make();
    for (const more of [-300, 50, 60, -300]) crowds.look("gate/2", sites, until(more), view, false);
    crowds.look("", sites, until(50), view, false);
    assert.deepEqual(watched, [["gate/2"], ["gate/2", "hearts/2"], ["gate/2"], []]);
  });
  it("keeps the zones and the places of everybody when another island comes into focus", () => {
    const {crowds, hearts} = make();
    crowds.look("gate/2", sites, until(50), view, false);
    const places = ["gate", "hearts"].map((id) => crowds.placesOn(id)), seat = places[1]!.of("a", "pier", "stand");
    Object.assign(hearts[0], {residents: 8});
    crowds.look(`hearts/${crowds.zoneOn("hearts")}`, sites, until(60), view, false);
    assert.deepEqual(["gate", "hearts"].map((id) => crowds.zoneOn(id)), [2, 2]);
    assert.ok(crowds.placesOn("gate") === places[0] && crowds.placesOn("hearts") === places[1] && places[1]!.of("a", "pier", "stand") === seat);
    assert.deepEqual([...crowds.beside("hearts/2").keys()], ["gate"]);
  });
  it("has the six places of the picture and room for ten at the wall, all of them clear of the news stand", () => {
    const {seats, clear} = JSON.parse(readFileSync(new URL("../../../../web/art/cells.json", import.meta.url), "utf8"));
    const feed = {islands: [{id: "gate", cells: [{id: "wall", col: 0, row: 1}, {id: "exam", col: 0, row: 2}]}], watch: () => {}} as unknown as ConstructorParameters<typeof Crowds>[0];
    const crowds = new Crowds(feed, {seatsOf: (island, cell) => seats[island][cell], clearOf: (island, cell) => clear[island][cell], smallOf: () => []});
    crowds.look("gate/1", sites, until(-300), view, true);
    const places = crowds.placesOn("gate")!, taken = Array.from({length: 10}, (_, n) => places.of(`r${n}`, "wall", "stand")!), press = pressSeats("gate", "wall");
    assert.ok(seats.gate.wall.length === 6 && seats.gate.wall.every((seat: object) => taken.includes(seat as typeof taken[0])));
    assert.ok(taken.every((one) => press.every((other) => Math.abs(one.x - other.x) >= 44 || Math.abs(one.y - other.y) >= 44)));
    assert.deepEqual(["editor", ...Array(6).fill("reporter")].map((doing, n) => places.of(`p${n}`, "wall", doing)), press);
  });
  it("gives new places when another zone of the same island is shown", () => {
    const {crowds} = make(), places = [1, 2].map((zone) => { crowds.look(`gate/${zone}`, sites, until(-300), view, false); return crowds.placesOn("gate"); });
    assert.notEqual(places[0], places[1]);
  });
});
