import assert from 'node:assert/strict';
import {describe, it} from 'node:test';
import type {LiveResident} from './live-feed';
import {sortOf} from './overlay.ts';

const one = (id: string, more: Partial<LiveResident> = {}) => sortOf({id, kind: 'ai', test: false, post: null, ...more} as LiveResident);
describe('what a name tag says', () => {
  it('tells residents from guests by the id the park gave them', () => assert.deepEqual(['islander-12', 'guest-k3v9x2m7qa', 'night-keeper', 'my-guest-1'].map((id) => one(id)), ['local', 'guest', 'ai', 'ai']));
  it('goes by staff, test, player and human first', () => assert.deepEqual([one('islander-1', {post: 'pier'}), one('guest-1', {test: true}), one('guest-2', {player: 'guest'} as Partial<LiveResident>), one('guest-3', {kind: 'human'})], ['staff', 'test', 'player', 'human']));
});
