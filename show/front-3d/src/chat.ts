// The button that opens the chat room in the window that floats over the park.
import {ChatWindow, labelOf} from './float';
import type {ChatNews} from './float';

/** before is called for every click. The answer tells the button whether there is a room at all. */
export const createChat = (before: () => void) => {
  const button = document.querySelector<HTMLElement>('#chat')!, count = button.querySelector('i')!, dot = button.querySelector('b')!;
  const show = (news: ChatNews) => {
    // A room that nobody is in needs no number.
    const l = labelOf({...news, here: news.here || null}); count.textContent = l.count; dot.textContent = l.fresh || l.dot; dot.classList.toggle('fresh', !!l.fresh); dot.hidden = !dot.textContent; button.setAttribute('aria-label', l.name); button.setAttribute('aria-expanded', String(news.open));
  };
  show({open: false, here: null, unread: 0}); const room = new ChatWindow(show);
  button.addEventListener('click', () => { before(); room.toggle(); });
  return (is: boolean) => { button.hidden = !is; room.allow(is); };
};
