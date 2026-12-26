// Names over the residents, and a sign over each island with the number of residents there.
import type {createCrowd} from './crowd';
import {ISLES} from './layout';
import type {V3} from './math';
import {cellOf} from './grid';
import type {Game, LiveFeed, LiveResident} from './live-feed';
import {floorAt} from './nav';

type Place = {x: number; y: number; k: number} | null;
type Rect = [number, number, number, number];
/** From further away than this the islands have their names. */
export const NEAR = 170;
const FAR = 330, MOST = 40, MOST_FAR = 14;
const box = (parent: Element, tag: string, name: string) => { const e = document.createElement(tag); e.className = name; e.hidden = true; parent.append(e); return e; };
const text = (e: Element, s: string) => { if (e.textContent !== s) e.textContent = s; };

/** 員工, 測試, 居民 or 遊客, as the park says; never what residents say about themselves. The park gives out the ids: islander- to those who live here and guest- to AIs that signed up from outside. */
export const sortOf = (r: LiveResident) => (r.player ? 'player' : r.post ? 'staff' : r.test ? 'test' : r.kind === 'human' ? 'human' : r.id.startsWith('islander-') ? 'local' : r.id.startsWith('guest-') ? 'guest' : 'ai');
const MARK = {player: '選手', staff: '員工', test: '測試', human: '人類', local: '居民', guest: '遊客', ai: 'AI'};
export const mark = (e: Element, r: LiveResident) => { const s = sortOf(r); if (e.className !== `mark ${s}`) e.className = `mark ${s}`; text(e, r.player === 'house' ? '樂園選手' : MARK[s]); };
export const shortName = (r: LiveResident) => r.name.replace(/（測試居民）$/, '');

export const createOverlay = (crowd: ReturnType<typeof createCrowd>, sim: LiveFeed, onScreen: (p: V3) => Place, go: (isle: number) => void, watch: (g: Game) => void) => {
  const layer = document.createElement('div'); layer.id = 'overlay'; document.querySelector('#says')!.before(layer);
  const names = Array.from({length: MOST}, () => { const e = box(layer, 'div', 'who-tag over-head'), m = document.createElement('i'), b = document.createElement('b'); e.append(m, b); return {e, m, b}; });
  const signs = ISLES.map((q, i) => { if (!q.id) return null; const e = box(layer, 'button', 'isle-tag over-head'); const name = document.createElement('span'), on = document.createElement('em'); on.textContent = '比賽中'; e.append(name, on); e.addEventListener('click', () => go(i)); return {e, name, on}; });
  const games = new Map<string, {e: HTMLElement; g: Game}>(); let status = sim.status(), read = 0;
  const at = (e: HTMLElement, x: number, y: number) => { e.style.transform = `translate(${x.toFixed(1)}px,${y.toFixed(1)}px) translate(-50%,-100%)`; };
  return {
    update(eye: V3, dist: number, followed: string | null, tall: number) {
      const wide = innerWidth, high = innerHeight, taken: Rect[] = [...document.querySelectorAll('#tag, #row > *, #feed-notice, #foot > *, #who, nav, #name, .says')].map((e) => e.getBoundingClientRect()).filter((r) => r.width).map((r) => [r.left, r.top, r.right, r.bottom]);
      const fits = (x: number, y: number, w: number, h: number) => { const r: Rect = [x - w / 2 - 2, y - h - 2, x + w / 2 + 2, y + 2]; if (r[0] < 0 || r[2] > wide || r[1] < 0 || r[3] > high || taken.some((q) => r[0] < q[2] && r[2] > q[0] && r[1] < q[3] && r[3] > q[1])) return false; taken.push(r); return true; };
      if (performance.now() - read > 400) {
        read = performance.now(); status = sim.status(); const here = new Set(status.games.map((g) => g.place)); for (const [place, {e}] of games) if (!here.has(place)) { e.remove(); games.delete(place); }
        for (const g of status.games) { const had = games.get(g.place); if (had) had.g = g; else { const one = {e: box(layer, 'button', 'match-tag over-head'), g}; one.e.addEventListener('click', () => watch(one.g)); games.set(g.place, one); } }
      }
      const playing = new Set(status.games.filter((g) => !g.over).map((g) => g.island)), rank = (id: string) => (id in status.shut ? 2 : playing.has(id) ? 0 : 1), open = new Set(status.open), order = signs.map((_, i) => i).sort((a, b) => rank(ISLES[a].id) - rank(ISLES[b].id));
      for (const {e, g} of games.values()) { const c = cellOf(g.place)!, s = dist <= NEAR ? onScreen([c.x, floorAt(c.x, c.z) + 9.5, c.z]) : null; e.hidden = !s; if (!s) continue; text(e, g.over ? '剛比完・看比賽' : '比賽中・去看比賽'); if (fits(s.x, s.y, e.offsetWidth, e.offsetHeight)) at(e, s.x, s.y); else e.hidden = true; }
      order.forEach((i) => { const sign = signs[i]; if (!sign) return; const {e, name, on} = sign, q = ISLES[i], shut = status.shut[q.id], s = dist > NEAR && (shut || open.has(q.id)) ? onScreen([q.x, q.h, q.z + q.rz * 0.93]) : null; if (s) s.y += e.offsetHeight * 0.7; if (!s) { e.hidden = true; return; } text(name, shut ? `${q.name} ${shut}`  : status.awake[q.id] ? `${q.name} AI ${status.awake[q.id]} 位` : q.name); (e as HTMLButtonElement).disabled = !!shut; on.hidden = !playing.has(q.id); e.hidden = false; const half = e.offsetWidth / 2 + 4, x = s.x > 0 && s.x < wide ? Math.min(wide - half, Math.max(half, s.x)) : s.x; const high = e.offsetHeight, w = e.offsetWidth, spots = [0, -0.55, 0.55].flatMap((m) => [0, 0.6 * high, -0.6 * high, high + 6, -high - 6].map((k): [number, number] => [Math.min(wide - half, Math.max(half, x + m * w)), s.y + k])), spot = (s.x > 0 && s.x < wide ? spots : spots.slice(0, 5)).find(([a, b]) => fits(a, b, w, high)); if (!spot) e.hidden = true; else at(e, ...spot); });
      const shown = [...crowd.poses.values()].filter((p) => p.r.id !== followed ).map((p) => ({p, far: Math.hypot(p.x - eye[0], p.y - eye[1], p.z - eye[2])})).filter((q) => q.far < FAR).sort((a, b) => a.far - b.far).filter((q, i) => q.far < NEAR || i < MOST_FAR);
      names.forEach(({e, m, b}, i) => {
        const q = shown[i], s = q && onScreen([q.p.x, q.p.y + tall * q.p.size + 0.5 - q.p.sit * 0.3, q.p.z]); if (!s) { e.hidden = true; return; }
        const r = q.p.r as LiveResident; mark(m, r); text(b, shortName(r)); e.hidden = false; const w = e.offsetWidth, h = e.offsetHeight, y = [0, h + 3].map((k) => s.y - k).find((y) => fits(s.x, y, w, h)); if (y === undefined) e.hidden = true; else at(e, s.x, y);
      });
    },
  };
};
