// The window with everybody in the park, to pick one to go along with. Names and words come from others and only go into textContent.
import {cover} from './back';
import {nameOf} from './grid';
import type {LiveResident} from './live-feed';
import {mark, shortName, sortOf} from './overlay';

const ORDER = {ai: 0, local: 0, guest: 0, human: 1, staff: 2, test: 3, player: 4};
const text = (e: Element, s: string) => { if (e.textContent !== s) e.textContent = s; };
type Row = {e: HTMLButtonElement; name: HTMLElement; sort: HTMLElement; where: HTMLElement};
export const createFinder = (everybody: () => LiveResident[], wordsOf: (r: LiveResident) => string, pick: (id: string) => void) => {
  const box = document.querySelector<HTMLElement>('#finder')!, field = box.querySelector('input')!, list = box.querySelector<HTMLElement>('ul')!, none = box.querySelector<HTMLElement>('p')!, opener = document.querySelector<HTMLElement>('#find')!, rows = new Map<string, Row>(); let timer = 0, uncover = () => {};
  const born = (id: string): Row => { const item = document.createElement('li'), e = document.createElement('button'), name = document.createElement('b'), sort = document.createElement('i'), where = document.createElement('span'); e.type = 'button'; e.append(name, ' ', sort, where); e.addEventListener('click', () => { show(false); pick(id); }); item.append(e); return {e, name, sort, where}; };
  const fill = () => {
    const words = field.value.trim().toLowerCase(), all = everybody().filter((r) => !r.player), here = new Set(all.map((r) => r.id)); for (const [id, q] of rows) if (!here.has(id)) { q.e.parentElement!.remove(); rows.delete(id); }
    const found = all.filter((r): boolean => { let q = rows.get(r.id); if (!q) rows.set(r.id, (q = born(r.id))); mark(q.sort, r); text(q.name, shortName(r)); text(q.where, `${nameOf((r.ride ? r.place : r.in).split('/')[0])}・${wordsOf(r)}`); return r.name.toLowerCase().includes(words); }).sort((a, b) => ORDER[sortOf(a)] - ORDER[sortOf(b)] || a.name.localeCompare(b.name, 'zh-Hant') || (a.id < b.id ? -1 : 1));
    const items = found.map((r) => rows.get(r.id)!.e.parentElement!); if (items.length !== list.children.length || items.some((e, i) => list.children[i] !== e)) list.replaceChildren(...items);
    none.hidden = found.length > 0; text(none, all.length ? '沒有叫這個名字的 AI' : '還沒有收到名單');
  };
  const hide = () => { show(false); opener.focus(); };
  const show = (on: boolean) => { uncover(); if (on) uncover = cover(hide); box.hidden = !on; document.body.classList.toggle('finding', on); opener.setAttribute('aria-expanded', String(on)); clearInterval(timer); if (!on) return; field.value = ''; fill(); list.scrollTop = 0; timer = window.setInterval(fill, 1000); if (matchMedia('(pointer: fine)').matches) field.focus(); };
  field.addEventListener('input', fill); opener.addEventListener('click', () => show(!!box.hidden)); box.querySelector('[data-close]')!.addEventListener('click', () => show(false)); box.addEventListener('keydown', (e: KeyboardEvent) => { if (e.key === 'Escape') hide(); });
  return {show};
};
