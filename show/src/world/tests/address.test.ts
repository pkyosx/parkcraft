import assert from "node:assert/strict";
import {describe, it} from "node:test";
import {addressOf, frontOf, placeOf} from "../address.ts";

const read = (address: string) => placeOf(new URL(address, "http://localhost"));

describe("placeOf", () => {
  it("opens the first island when the address names none", () => {
    for (const address of ["/", "/?utm_source=x", "/?island="]) assert.deepEqual(read(address), {island: "gate"});
  });
  it("answers the whole park when asked for it", () => {
    for (const address of ["/?island=all", "/island/", "/island/?zone=2"]) assert.deepEqual(read(address), {});
  });
  it("leads shared addresses of the island page to the same place", () => {
    assert.deepEqual(read("/island/snow/rink?zone=3"), {island: "snow", zone: 3, cell: "rink"});
  });
  it("names whoever is followed, with and without a place", () => {
    assert.deepEqual([read("/?who=a1"), read("/?island=all&who=a1"), read("/?island=snow&cell=rink&who=a1"), read("/?who=")], [{island: "gate", who: "a1"}, {who: "a1"}, {island: "snow", cell: "rink", who: "a1"}, {island: "gate"}]);
  });
  it("leaves out a zone that is not a number from 1", () => {
    for (const zone of ["0", "-1", "1.5", "x"]) assert.deepEqual(read(`/?island=gate&zone=${zone}`), {island: "gate"});
  });
});

describe("frontOf", () => {
  it("leads back to the same place, and names it only after the #", () => {
    for (const place of [{island: "snow"}, {island: "snow", cell: "rink"}]) { assert.deepEqual(read(frontOf(place)), place); assert.equal(new URL(frontOf(place), "http://localhost").search, ""); }
    assert.equal(frontOf({}), "/");
  });
  it("counts less than an island that is asked for in the usual way", () => assert.deepEqual(read("/?island=hearts#island=snow&cell=rink"), {island: "hearts"}));
  it("opens the first island for anything else after the #", () => { for (const hash of ["#", "#island=", "#cell=rink", "#x"]) assert.deepEqual(read(`/${hash}`), {island: "gate"}); });
});

describe("addressOf", () => {
  it("gives an address that leads back to the same place", () => {
    for (const place of [{}, {island: "snow", zone: 1}, {island: "snow", zone: 3, cell: "rink"}, {who: "a&b"}, {island: "snow", zone: 1, who: "a1"}]) assert.deepEqual(read(addressOf(place)), place);
  });
  it("drops whoever is not followed any more", () => assert.equal(addressOf({island: "gate"}, "?who=a1&page=a"), "/?page=a&island=gate"));
  it("keeps what else was asked for", () => {
    assert.equal(addressOf({island: "gate", zone: 2}, "?page=a&zone=1&island=snow&cell=rink"), "/?page=a&island=gate&zone=2");
  });
});
