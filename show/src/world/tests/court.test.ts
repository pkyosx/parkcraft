import assert from "node:assert/strict";
import {readFileSync} from "node:fs";
import {describe, it} from "node:test";
import {courtSigns} from "../court.ts";
import type {Hearings} from "../../court/hearings.ts";

const examples: Record<string, Hearings> = JSON.parse(readFileSync(new URL("../../../world-checks/court-hearings.json", import.meta.url), "utf8"));
const signs = (name: string, later = 0, island = "gate", zone = 1) => courtSigns(examples[name].hearings!, examples[name].now + later, island, zone);
const ON = [{cell: "police", on: true}], SOON = [{cell: "police", on: false}];

describe("courtSigns", () => {
  it("hangs where a hearing is on", () => assert.deepEqual(["charge", "plea", "judging", "result_guilty", "moved"].map((name) => signs(name)), Array(5).fill(ON)));
  it("stays while a step goes on for longer than was told", () => assert.deepEqual([signs("charge", 35), signs("judging", 200)], [ON, ON]));
  it("is gone when the time of the result is up", () => { const [{ends}] = examples.result_guilty.hearings!, {now} = examples.result_guilty; assert.deepEqual([signs("result_guilty", ends - now - 1), signs("result_guilty", ends - now)], [ON, []]); });
  it("announces a hearing half an hour ahead", () => assert.deepEqual([signs("scheduled", -1201), signs("scheduled", -1200), signs("scheduled")], [[], SOON, SOON]));
  it("is missing when a hearing is cancelled or there is none", () => assert.deepEqual([signs("cancelled"), signs("none")], [[], []]));
  it("only hangs in the zone of the hearing", () => assert.deepEqual([signs("charge", 0, "gate", 2), signs("charge", 0, "snow")], [[], []]));
  it("tells of the hearing that is on when the next one is near", () => { const all = [...examples.charge.hearings!, ...examples.scheduled.hearings!]; assert.deepEqual([courtSigns(all, examples.charge.now, "gate", 1), courtSigns(all.toReversed(), examples.charge.now, "gate", 1)], [ON, ON]); });
});
