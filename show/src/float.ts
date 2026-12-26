// The chat room in a window that floats over the park. The 2D map and the 3D front page have this same file; the room itself is /chat in a frame.

/** Sent by the page in the frame whenever something has changed. ids are the lines of others, oldest first. */
export const CHAT = "octopark-chat";
export type Told = {here: number | null; ids: string[]};
export type ChatNews = {open: boolean; /** Nobody can tell how many there are while this is null. */ here: number | null; unread: number};
type State = "open" | "small" | "";

/** Only for this tab, so that the window is back after a change between 2D and 3D. */
const KEY = "octopark-chat-window";
const MINUTE = 60000;
const CSS = `
#chat-window { --side: 72px; position: fixed; right: calc(var(--side) + env(safe-area-inset-right)); bottom: calc(12px + env(safe-area-inset-bottom)); z-index: 3; display: flex; flex-direction: column; width: min(360px, calc(100vw - var(--side) - 12px)); height: min(480px, calc(100dvh - 90px)); overflow: hidden; border-radius: 18px; background: #fffdf8; color: #fff4dc; box-shadow: 0 10px 44px #231b3e88; font: 16px/1.5 "Octo Sans", system-ui, "PingFang TC", sans-serif; }
#chat-window[hidden] { display: none; }
#chat-window header { position: relative; display: flex; align-items: center; flex: none; padding: 0 6px 0 18px; background: #3d2f6e; touch-action: none; }
#chat-window h2 { flex: 1; margin: 0; font-size: 1rem; }
#chat-window button { width: 44px; height: 44px; margin: 0; padding: 0; border: 0; border-radius: 12px; background: none; color: inherit; font: 700 1.2rem/1 system-ui, sans-serif; cursor: pointer; }
#chat-window button:hover { background: #ffffff1f; }
#chat-window :focus-visible { outline: 3px solid #ffc862; outline-offset: -3px; }
#chat-window iframe { flex: 1; width: 100%; min-height: 0; border: 0; }
@media (max-width: 600px) and (orientation: portrait) {
  #chat-window { left: 0; right: 0; bottom: 0; width: auto; height: max(54dvh, min(380px, 100dvh - 60px)); border-radius: 18px 18px 0 0; box-shadow: 0 -6px 30px #231b3e88; animation: chat-up .22s ease-out; }
  #chat-window header { padding-top: 8px; }
  #chat-window header::before { content: ""; position: absolute; left: 50%; top: 5px; width: 40px; height: 4px; margin-left: -20px; border-radius: 2px; background: #ffffff73; }
}
@keyframes chat-up { from { transform: translateY(100%); } }
@media (prefers-reduced-motion: reduce) { #chat-window { animation: none !important; } }
`;

export class ChatWindow {
  news: ChatNews = {open: false, here: null, unread: 0};
  private state: State = "";
  /** The newest line that was in sight. */
  private read = "";
  private box: HTMLElement | null = null;
  private from: Element | null = null;
  private allowed = false;
  private timer = 0;

  /** onChange is for the button that opens the window. */
  constructor(private readonly onChange: (news: ChatNews) => void) {
    addEventListener(CHAT, (event) => this.told((event as CustomEvent<Told>).detail));
    const query = new URLSearchParams(location.search), asked = query.has("chat");
    if (asked) {
      query.delete("chat");
      history.replaceState(history.state, "", location.pathname + (query.size ? `?${query}` : "") + location.hash);
    }
    try {
      const kept = JSON.parse(sessionStorage.getItem(KEY) ?? "{}");
      this.read = typeof kept.read === "string" ? kept.read : "";
      if (asked || kept.state === "open" || kept.state === "small") this.set(asked ? "open" : kept.state);
    } catch { if (asked) this.set("open"); }
    document.addEventListener("visibilitychange", () => void this.count());
    window.visualViewport?.addEventListener("resize", this.fit);
    window.visualViewport?.addEventListener("scroll", this.fit);
  }

  /** Whether there is a chat now. The page knows it from the overview of the park. */
  allow(on: boolean) {
    if (on === this.allowed) return;
    this.allowed = on;
    void this.count();
  }

  toggle() { this.set(this.state === "open" ? "small" : "open"); }

  private set(state: State) {
    const was = this.state;
    this.state = state;
    if (state && !this.box) this.build();
    if (!state) { this.box?.remove(); this.box = null; }
    if (this.box) this.box.hidden = state !== "open";
    if (state === "open" && was !== "open") {
      if (document.activeElement !== document.body) this.from = document.activeElement;
      this.fit();
      this.box!.focus({preventScroll: true});
    } else if (was === "open" && this.from instanceof HTMLElement && this.from.isConnected) this.from.focus({preventScroll: true});
    this.keep();
    this.tell({open: state === "open", unread: state === "small" ? this.news.unread : 0});
    void this.count();
  }

  private build() {
    if (!document.getElementById("chat-window-style")) {
      const style = document.createElement("style");
      style.id = "chat-window-style";
      style.textContent = CSS;
      document.head.append(style);
    }
    const box = this.box = document.createElement("section"), top = document.createElement("header"), title = document.createElement("h2"), frame = document.createElement("iframe");
    box.id = "chat-window";
    box.tabIndex = -1;
    box.ariaLabel = title.textContent = frame.title = "聊天室";
    const button = (sign: string, name: string, state: State) => {
      const one = document.createElement("button");
      one.type = "button";
      one.textContent = sign;
      one.ariaLabel = one.title = name;
      one.addEventListener("click", () => this.set(state));
      return one;
    };
    top.append(title, button("－", "縮小聊天室", "small"), button("×", "關掉聊天室", ""));
    // Pulled down by its upper edge, as other sheets of a phone.
    let start: number | null = null;
    top.addEventListener("pointerdown", (event) => { start = (event.target as Element).closest("button") ? null : event.clientY; if (start !== null) top.setPointerCapture(event.pointerId); });
    top.addEventListener("pointerup", (event) => { if (start !== null && event.clientY - start > 50) this.set("small"); start = null; });
    top.addEventListener("pointercancel", () => { start = null; });
    const escape = (event: KeyboardEvent) => { if (event.key === "Escape" && !event.defaultPrevented) this.set("small"); };
    // The map moves with the arrow keys.
    box.addEventListener("keydown", (event) => { event.stopPropagation(); escape(event); });
    frame.addEventListener("load", () => frame.contentDocument?.addEventListener("keydown", escape));
    frame.src = "/chat?here";
    box.append(top, frame);
    document.body.append(box);
  }

  /** The keyboard of a phone covers the lower end of the page without making it smaller. */
  private readonly fit = () => {
    const view = window.visualViewport;
    if (!this.box || this.state !== "open" || !view) return;
    const under = Math.round(innerHeight - view.height - view.offsetTop), low = view.scale < 1.05 && under > 60;
    this.box.style.bottom = low ? `${under}px` : "";
    this.box.style.maxHeight = low ? `${Math.round(view.height - 8)}px` : "";
  };

  private told({here, ids}: Told) {
    if (!this.state) return;
    if (this.state === "open") this.read = ids.at(-1) ?? this.read;
    const at = ids.indexOf(this.read);
    // Without the line that was read last nobody knows what is new.
    if (at < 0) this.read = ids.at(-1) ?? "";
    this.keep();
    this.tell({here, unread: this.state === "open" || at < 0 ? 0 : ids.length - 1 - at});
  }

  private tell(change: Partial<ChatNews>) {
    const next = {...this.news, ...change};
    if (next.open === this.news.open && next.here === this.news.here && next.unread === this.news.unread) return;
    this.news = next;
    this.onChange(next);
  }

  /** How many are in the room while its page is not open. Without the cookie, or somebody who has left would stay on the list. */
  private async count() {
    clearTimeout(this.timer);
    if (!this.allowed || this.box) return;
    if (!document.hidden) {
      const here = await fetch("/api/lounge/chat", {credentials: "omit", cache: "no-store"}).then((answer) => answer.json()).then((door) => door.code === "join" && door.open && typeof door.here === "number" ? door.here as number : null, () => null);
      if (this.box) return;
      this.tell({here});
    }
    clearTimeout(this.timer);
    this.timer = window.setTimeout(() => void this.count(), MINUTE);
  }

  private keep() { try { sessionStorage.setItem(KEY, JSON.stringify({state: this.state, read: this.read})); } catch { /* Private windows may refuse. */ } }
}

const short = (n: number) => (n > 99 ? "99+" : String(n));
/** What the button says besides 聊天: count follows it on a wide page, dot is in its corner on a narrow one, and fresh takes the place of the dot on both. name is for those who listen. */
export const labelOf = ({here, unread}: ChatNews) => ({
  count: here === null ? "" : `・${here} 人`,
  dot: here === null ? "" : short(here),
  fresh: unread > 0 ? short(unread) : "",
  name: `聊天${here === null ? "" : `，聊天室裡現在 ${here} 人`}${unread > 0 ? `，${unread} 則新訊息` : ""}`,
});
