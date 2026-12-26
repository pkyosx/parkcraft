/** Tells whether a film with sound is playing on this page or in a window of it, so that the park can be silent meanwhile. */
class Film {
  playing = false;
  private readonly films = new Set<HTMLMediaElement>();
  private readonly listeners = new Set<() => void>();
  private timer = 0;

  constructor() {
    this.watch(document);
    // Every page that a window opens is a new document.
    document.addEventListener("load", ({target}) => { if ((target as Element).tagName === "IFRAME") this.watch((target as HTMLIFrameElement).contentDocument); }, true);
  }

  subscribe(listener: () => void) { this.listeners.add(listener); }

  private watch(page: Document | null) {
    page?.addEventListener("play", ({target}) => this.add(target as HTMLMediaElement), true);
    page?.querySelectorAll?.("video").forEach((film) => this.add(film));
  }

  private add(film: HTMLMediaElement) {
    this.films.add(film);
    // A window that is closed takes its film away without a word.
    this.timer ||= setInterval(this.look, 300) as unknown as number;
    this.look();
  }

  private look = () => {
    for (const film of this.films) if (film.paused || !film.isConnected || !film.ownerDocument.defaultView) this.films.delete(film);
    const playing = this.films.size > 0;
    if (!playing) { clearInterval(this.timer); this.timer = 0; }
    if (playing === this.playing) return;
    this.playing = playing;
    this.listeners.forEach((listener) => listener());
  };
}
export const film = new Film();
