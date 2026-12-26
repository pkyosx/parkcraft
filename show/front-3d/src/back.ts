// The browser's way back closes what covers the world before it leaves the park. Every cover is a step in the history, with the same address, that says how many there are.
type Traversal = {committed: Promise<unknown>; finished: Promise<unknown>};
const {navigation} = window as unknown as {navigation?: {canGoBack: boolean; back(): Traversal}};
const covers: {close: () => void}[] = []; let moving = 0, long = 0, left = false, asked = false;
const coversOf = (state: any): number => Number(state?.covers) || 0;
// Safari may still answer the old history.state after a step back over a page of the small window; the event has the right one.
let at = coversOf(history.state);
/** Goes over a step of ours, which the browser does later. The page in the small window may have made steps of its own: navigation passes them, without it they are taken one by one. */
const stepBack = () => {
  moving = window.setTimeout(() => { moving = 0; if (!navigation && history.length > long) settle(); }, 1000);
  if (!navigation?.canGoBack) return history.back(); const {committed, finished} = navigation.back(); committed.catch(() => {}); finished.catch(() => {});
};
const settle = () => {
  if (moving) return; const stale = left && at > 0 && history.length > long; left = false; if (at > covers.length || stale) return stepBack();
  for (let i = at; i < covers.length; i++) { history.pushState({covers: i + 1}, ''); at = i + 1; long = history.length; }
};
/** After the whole act: one that closes a cover and opens another needs no step at all. */
const ask = () => { if (asked) return; asked = true; queueMicrotask(() => { asked = false; settle(); }); };
const arrive = () => { if (moving) { clearTimeout(moving); moving = 0; } else while (covers.length > at) covers.pop()!.close(); settle(); };
addEventListener('popstate', (e) => { at = coversOf(e.state); arrive(); });
// Loaded again, or come back to, at a step whose cover is gone.
addEventListener('pageshow', (e) => { at = coversOf(history.state); if (e.persisted || !moving) arrive(); });

/** To be called when something opens over the world; close is for the way back. Answers what to call when it closes in any way. */
export const cover = (close: () => void) => {
  const mine = {close}; covers.push(mine); ask();
  return () => { const i = covers.indexOf(mine); if (i < 0) return; covers.splice(i, 1); left = true; ask(); };
};
