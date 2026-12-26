// Other pages of the park in a small window over the world, which goes on behind it. Only pages of the park itself.
import {cover} from './back';

export type Page = {title: string; address: string; /** What is on the page, to say what is being waited for. */ what: string; /** Shows this part of the page alone. */ only?: string};

/** As in window.tsx of the 2D page: small enough for the whole board, and without what leads home. */
const SMALL = '@media (max-width: 480px) { html { zoom: .82; } } .masthead .brand, .masthead a[href="/"], .page > header, .announcement { display: none; }';
const ONLY = '[data-alone] { position: fixed !important; inset: 0 !important; z-index: 99999; box-sizing: border-box; width: auto !important; max-width: none !important; max-height: none !important; margin: 0 !important; padding: 16px !important; overflow: auto !important; border: 0 !important; border-radius: 0 !important; } [data-alone] > summary { display: none !important; } [data-aside] { visibility: hidden !important; } [data-outer] { transform: none !important; filter: none !important; backdrop-filter: none !important; contain: none !important; }';

export const createWindow = (home: (to: URL) => void) => {
  const box = document.querySelector<HTMLElement>('#window')!, title = box.querySelector('h2')!, word = box.querySelector<HTMLElement>('p')!, large = box.querySelector<HTMLElement>('[data-large]')!, own = box.querySelector<HTMLAnchorElement>('a')!;
  let frame: HTMLElement | null = null, from: Element | null = null, waiting = 0, uncover = () => {};
  /** Over all of the page, until the part that was asked for stands alone. */
  const hide = (on: boolean) => { box.classList.toggle('waiting', on); word.hidden = !on; };
  const size = (on: boolean) => { box.classList.toggle('large', on); large.textContent = on ? '縮小' : '放大'; };
  const close = () => { clearInterval(waiting); box.classList.remove('waiting'); frame?.remove(); frame = null; own.hidden = false; if (box.hidden) return; box.hidden = true; uncover(); if (from instanceof HTMLElement && from.isConnected) from.focus(); };
  const alone = (page: Document, only: string) => {
    let tries = 0; clearInterval(waiting); hide(true);
    waiting = window.setInterval(() => {
      const part = page.querySelector<HTMLElement>(only); if (!part) { /* What the page itself says is seen from then on, as when the park does not answer. */ if (++tries === 100) hide(false); return; } clearInterval(waiting);
      if (part instanceof page.defaultView!.HTMLDetailsElement) part.open = true; part.dataset.alone = ''; for (let e: HTMLElement = part; e.parentElement; e = e.parentElement) { for (const other of e.parentElement.children) if (other !== e && other instanceof page.defaultView!.HTMLElement) other.dataset.aside = ''; e.parentElement.dataset.outer = ''; }
      if (getComputedStyle(part).backgroundColor === 'rgba(0, 0, 0, 0)') part.style.background = '#fff4dc'; hide(false);
    }, 100);
  };
  /** A page of plain text, in letters that a phone can show; lead says whom it is for. */
  const read = async (page: Page, lead: string) => {
    const was = box.hidden ? document.activeElement : from; close(); from = was; title.textContent = page.title; own.href = page.address; word.textContent = `正在載入${page.what}。`; word.hidden = false;
    const f = (frame = document.createElement('div')), top = document.createElement('p'), all = document.createElement('div'); f.className = 'text'; f.tabIndex = 0; top.textContent = lead; f.append(top, all); box.append(f); size(innerWidth <= 600); box.hidden = false; uncover = cover(close); box.querySelector<HTMLElement>('[data-close]')!.focus();
    try { const r = await fetch(page.address, {signal: AbortSignal.timeout(15000)}); if (!r.ok) throw new Error(String(r.status)); const said = await r.text(); if (f === frame) { all.textContent = said; word.hidden = true; } } catch { if (f === frame) word.textContent = '現在讀不到，等一下再打開看看'; }
  };
  /** Words that are here already, each below its own small title. */
  const show = (name: string, parts: {title: string; words: string}[]) => {
    const was = box.hidden ? document.activeElement : from; close(); from = was; title.textContent = name; own.hidden = true; word.hidden = true;
    const f = (frame = document.createElement('div')); f.className = 'text'; f.tabIndex = 0; for (const p of parts) { if (p.title) { const h = document.createElement('h3'); h.textContent = p.title; f.append(h); } const d = document.createElement('div'); d.textContent = p.words; f.append(d); }
    box.append(f); size(innerWidth <= 600); box.hidden = false; uncover = cover(close); box.querySelector<HTMLElement>('[data-close]')!.focus();
  };
  /** A list that is read while the window is open already. */
  const list = (name: string, wait: string) => {
    const was = box.hidden ? document.activeElement : from; close(); from = was; title.textContent = name; own.hidden = true; word.textContent = wait; word.hidden = false;
    const f = (frame = document.createElement('ol')); f.className = 'text matches'; f.tabIndex = 0; box.append(f); size(innerWidth <= 600); box.hidden = false; uncover = cover(close); box.querySelector<HTMLElement>('[data-close]')!.focus();
    return {open: () => f === frame, put: (rows: HTMLElement[], none: string) => { f.replaceChildren(...rows); word.hidden = rows.length > 0; word.textContent = none; }};
  };
  const open = (page: Page) => {
    const was = box.hidden ? document.activeElement : from; close(); from = was; title.textContent = page.title; own.href = page.address; word.textContent = `正在載入${page.what}。`; word.hidden = false;
    if (page.only) { word.textContent = `正在打開${page.what}`; hide(true); }
    const f = document.createElement('iframe'); frame = f; f.title = page.title; f.allowFullscreen = true;
    f.addEventListener('load', () => {
      if (f !== frame) return; word.hidden = true; const inside = f.contentDocument; if (!inside?.head) return;
      const style = inside.createElement('style'); style.textContent = SMALL + (page.only ? ONLY : ''); inside.head.append(style); if (page.only) alone(inside, page.only);
      inside.addEventListener('keydown', (e) => { if (e.key === 'Escape' && !e.defaultPrevented) close(); });
      // Links back to the map lead to what is right behind the window, and home learns to which place.
      inside.addEventListener('click', (e) => { const link = (e.target as Element).closest?.('a'); if (!link || e.metaKey || e.ctrlKey || e.shiftKey) return; const to = new URL(link.href, location.href); if (to.origin !== location.origin || (to.pathname !== '/' && !to.pathname.startsWith('/island/'))) return; e.preventDefault(); e.stopPropagation(); close(); home(to); }, true);
    });
    f.src = page.address; box.append(f); size(innerWidth <= 600 || innerHeight <= 480); box.hidden = false; uncover = cover(close); box.querySelector<HTMLElement>('[data-close]')!.focus();
  };
  large.addEventListener('click', () => size(!box.classList.contains('large'))); box.querySelector('[data-close]')!.addEventListener('click', close); box.addEventListener('keydown', (e) => { if (e.key === 'Escape') close(); });
  return {open, read, show, list, close};
};
