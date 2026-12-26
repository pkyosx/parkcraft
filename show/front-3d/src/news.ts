// What goes on in the park, with a way to the place and to those who are named. Words and names come from others and only go into textContent.
import type {Happening, Named} from './live-feed';

const text = (e: Element, s: string) => { if (e.textContent !== s) e.textContent = s; };
const button = (name: string, words: string, act: () => void) => { const e = document.createElement('button'); e.type = 'button'; e.className = name; e.textContent = words; e.addEventListener('click', act); return e; };
export const createNews = (visit: (to: NonNullable<Happening['go']>) => void, meet: (who: Named, name: string) => void) => {
  const box = document.querySelector<HTMLElement>('#events')!, list = box.querySelector('ul')!, more = box.querySelector<HTMLElement>(':scope > button')!, rows = new Map<string, {e: HTMLElement; when: HTMLElement; was: string}>(); let all = false, told: Happening[] = [];
  const born = (q: Happening) => { const e = document.createElement('li'), when = document.createElement('em'), line = document.createElement('span'); line.append(...q.parts.map(({text: words, who}) => (who ? button('name', words, () => meet(who, words)) : words))); e.append(when, line); if (q.go) { const {go} = q; e.append(button('go', '去看看', () => visit(go))); } return {e, when, was: ''}; };
  const show = () => {
    for (const id of rows.keys()) if (!told.some((q) => q.id === id)) rows.delete(id);
    const items = told.map((q, i) => { const was = JSON.stringify([q.parts, q.go]); let row = rows.get(q.id); if (row?.was !== was) rows.set(q.id, (row = {...born(q), was})); text(row.when, q.when); row.e.hidden = !all && i > 0; return row.e; });
    if (items.length !== list.children.length || items.some((e, i) => list.children[i] !== e)) list.replaceChildren(...items);
    box.hidden = !told.length; more.hidden = told.length < 2; text(more, all ? '收起' : `＋${told.length - 1}`); more.setAttribute('aria-label', all ? '收起' : `還有 ${told.length - 1} 則`); box.classList.toggle('all', all); more.setAttribute('aria-expanded', String(all));
  };
  more.addEventListener('click', () => { all = !all; show(); });
  /** The list would cover what the camera flies to. */
  list.addEventListener('click', (e) => { if (all && (e.target as Element).closest('button')) { all = false; show(); } });
  return {update(now: Happening[]) { told = now; if (now.length < 2) all = false; show(); }};
};
