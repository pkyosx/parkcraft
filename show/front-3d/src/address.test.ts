import assert from 'node:assert/strict';
import {describe, it} from 'node:test';
import {placeIn} from './grid.ts';
import {HIDDEN} from './islands';
import {CELLS, ISLES, PIERS} from './layout.ts';

describe('an address that names a place', () => {
  it('leads to an island, and to a place there', () => assert.deepEqual([placeIn('#island=hearts'), placeIn('#island=hearts&cell=snacks'), placeIn('#cell=rink&island=snow')], [{island: 'hearts', cell: null}, {island: 'hearts', cell: 'snacks'}, {island: 'snow', cell: 'rink'}]));
  it('leads to the island if the place is unknown', () => assert.deepEqual(placeIn('#island=hearts&cell=<b>'), {island: 'hearts', cell: null}));
  it('leads nowhere without an island of this page', () => { for (const hash of ['', '#', '#island=', '#cell=rink', '#island=nowhere', '#island=<img>', '#hearts', ...HIDDEN.map((id) => `#island=${id}`)]) assert.equal(placeIn(hash), null, hash); });
});
describe('the islands', () => {
  it('leave out the hidden ones', () => { for (const id of HIDDEN) assert.ok(!ISLES.some((q) => q.id === id), id); });
  it('keep their numbers, which the scene goes by', () => assert.deepEqual(ISLES.slice(0, 8).map((q) => q.id), ['gate', 'reversi', 'hearts', 'lighthouse', 'ninetynine', '', 'snow', 'market']));
  it('have places and a pier each, on their own land', () => { for (const [i, q] of ISLES.entries()) if (q.id) { const own = CELLS.filter((c) => c.isle === i); assert.ok(own.length >= 9, q.id); for (const c of own) assert.ok(Math.hypot((c.x - q.x) / q.rx, (c.z - q.z) / q.rz) < 1.5, `${q.id}/${c.id}`); assert.equal(PIERS.filter((p) => p.isle === i).length, 1, q.id); } });
});
