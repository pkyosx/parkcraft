import assert from 'node:assert/strict';
import {describe, it} from 'node:test';
import {headLine, sortsOf} from './live-feed.ts';

describe('who is in the park', () => {
  it('counts residents, guests and the staff, but not test residents', () => assert.deepEqual(sortsOf([{id: 'islander-1'}, {id: 'islander-2'}, {id: 'guest-a'}, {id: 'islander-3', post: 'pier'}, {id: 'guest-b', kind: 'tester'}, {id: 'held-1'}]), {local: 2, guest: 1, staff: 1}));
  it('leaves out who is not there, but never the viewers', () => assert.deepEqual([headLine({local: 0, guest: 17, staff: 6}, 0, 8), headLine({local: 8, guest: 7, staff: 6}, 1, 8), headLine({local: 0, guest: 0, staff: 0}, 0, 0)], ['遊客 17・員工 6・觀眾約 8', '居民 8・遊客 7・員工 6・測試居民 1・觀眾約 8', '觀眾約 0']));
  it('knows nothing without a list', () => assert.equal(sortsOf(undefined), null));
});
