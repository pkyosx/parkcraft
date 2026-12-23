import assert from "node:assert/strict";
import {describe, it} from "node:test";
import {addressOf, placeOf} from "../address.ts";

const read = (address: string) => placeOf(new URL(address, "http://localhost"));

describe("placeOf", () => {
  it("answers the whole park for addresses that name no island", () => {
    for (const address of ["/", "/island/", "/ranking/gate", "/island/?zone=2"]) assert.deepEqual(read(address), {});
  });
  it("leaves out a zone that is not a number from 1", () => {
    for (const zone of ["0", "-1", "1.5", "x"]) assert.deepEqual(read(`/island/gate?zone=${zone}`), {island: "gate"});
  });
});

describe("addressOf", () => {
  it("gives an address that leads back to the same place", () => {
    for (const place of [{}, {island: "snow", zone: 1}, {island: "snow", zone: 3, cell: "rink"}]) assert.deepEqual(read(addressOf(place)), place);
  });
  it("keeps what else was asked for", () => {
    assert.equal(addressOf({island: "gate", zone: 2}, "?page=a&zone=1"), "/island/gate?page=a&zone=2");
  });
});
