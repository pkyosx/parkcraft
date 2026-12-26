// What the park has told everybody, to read again. Words come from others and only go into textContent. Nothing is kept but the id of the newest that was seen: a name that the park has taken out has to be gone here too.
import {cover} from './back';
import {parkTime, plain} from './live-feed';
import type {Where} from './live-feed';

type Told = {id: string; kind: string; when: string; text: string; go: Where | null; /** The match that can be watched again. */ match: string};
type Part = {told: Told[]; next: string};
const KEY = 'parkcraft-news-seen', EVERY = 60000, /** Asked again after this time where the park has no such answer. */ ABSENT = 300000, LONGEST = 300;
const KINDS = new Map([['match', '比賽'], ['notice', '公告'], ['gathering', '聚會'], ['fireworks', '煙火'], ['opening', '新島'], ['leader', '第一名'], ['verdict', '判決'], ['cleared', '改判'], ['hearing', '開庭']]);
const put = (tag: string, words: string, name = '') => { const e = document.createElement(tag); e.textContent = words; e.className = name; return e; };

export const createPast = (where: (island: unknown, cell: unknown) => Where | null, visit: (to: Where) => void, replay: (match: string) => void) => {
  const box = document.querySelector<HTMLElement>('#past')!, list = box.querySelector('ul')!, word = box.querySelector('p')!, opener = document.querySelector<HTMLElement>('#past-open')!;
  let newest = '', seen = '', open = false, parts = 1, turn = 0, timer = 0, drawn = '', uncover = () => {}; try { seen = localStorage.getItem(KEY) ?? ''; } catch { /* no storage */ }
  const ask = async (before: string): Promise<Part> => {
    const r = await fetch(`/api/news${before && `?before=${encodeURIComponent(before)}`}`, {signal: AbortSignal.timeout(15000), credentials: 'omit', cache: 'no-cache'}); if (!r.ok) throw new Error(String(r.status)); const body = await r.json(); if (!Array.isArray(body?.news)) throw new Error('no news');
    return {told: body.news.filter((q: any) => typeof q?.id === 'string' && typeof q.text === 'string' && Number.isFinite(Date.parse(q.at))).map((q: any): Told => ({id: q.id, kind: KINDS.get(q.kind) ?? '消息', when: parkTime(Date.parse(q.at)), text: plain(q.text, LONGEST), go: where(q.island, q.cell), match: typeof q.match === 'string' && /^[\w-]{1,80}$/.test(q.match) ? q.match : ''})).filter((q: Told) => q.text), next: typeof body.next === 'string' ? body.next : ''};
  };
  const read = async (most: number): Promise<Part> => { const told = new Map<string, Told>(); let next = ''; for (let i = 0; i < most; i++) { const part = await ask(next), had = told.size; for (const q of part.told) if (!told.has(q.id)) told.set(q.id, q); next = told.size > had ? part.next : ''; if (!next) break; } return {told: [...told.values()], next}; };
  const row = (q: Told) => { const e = document.createElement('li'), top = put('div', ''); top.append(put('em', q.kind), put('time', q.when)); const {go, match} = q; if (go || match) { const b = put('button', match ? '看回放' : '去看看', 'go'); b.addEventListener('click', () => { show(false); if (match) replay(match); else visit(go!); }); top.append(b); } e.append(top, put('span', q.text)); return e; };
  const draw = ({told, next}: Part) => {
    word.hidden = told.length > 0; word.textContent = '還沒有廣播'; const now = JSON.stringify([told, next]); if (now === drawn) return; drawn = now; const rows = told.map(row);
    if (next) { const e = document.createElement('li'), b = put('button', '看更早的', 'more'); b.addEventListener('click', () => { b.textContent = '正在讀…'; void update(parts + 1); }); e.append(b); rows.push(e); } list.replaceChildren(...rows);
  };
  const clear = (words: string) => { drawn = ''; list.replaceChildren(); word.hidden = false; word.textContent = words; };
  const update = async (most = parts) => {
    const mine = ++turn; clearTimeout(timer); let part: Part | null = null; try { part = await read(open ? most : 1); } catch { /* the button goes */ } if (mine !== turn) return;
    newest = part?.told[0]?.id ?? ''; if (open) { if (part) { parts = most; draw(part); } else clear('現在讀不到，等一下再打開看看'); if (newest) { seen = newest; try { localStorage.setItem(KEY, seen); } catch { /* no storage */ } } }
    const fresh = !!newest && newest !== seen; opener.hidden = !newest; opener.classList.toggle('new', fresh); opener.setAttribute('aria-label', fresh ? '歷史廣播，有還沒看過的' : '歷史廣播'); timer = window.setTimeout(() => { if (!document.hidden) void update(); }, part || open ? EVERY : ABSENT);
  };
  const hide = () => { show(false); opener.focus(); };
  const show = (on: boolean) => { uncover(); if (on) uncover = cover(hide); open = on; box.hidden = !on; document.body.classList.toggle('finding', on); opener.setAttribute('aria-expanded', String(on)); if (!on) return clear(''); parts = 1; clear('正在讀…'); void update(); box.querySelector<HTMLElement>('[data-close]')!.focus(); };
  opener.addEventListener('click', () => show(true)); box.querySelector('[data-close]')!.addEventListener('click', hide); box.addEventListener('keydown', (e) => { if (e.key === 'Escape') hide(); });
  document.addEventListener('visibilitychange', () => { if (!document.hidden) void update(); }); void update();
};
