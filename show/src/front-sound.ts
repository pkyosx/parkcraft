import {ICON, NAME, SAID, audio} from "./audio.ts";
import {tunes} from "./tunes.ts";

/** For the 3D front page, which is not made with React: the tune of the first island, the sea, and what its button does. */
Object.assign(window, {
  frontSound: {
    button(button: HTMLButtonElement) {
      const show = () => {
        const state = audio.state();
        button.className = `sound ${state}`;
        button.title = SAID[state];
        button.setAttribute("aria-label", SAID[state]);
        button.setAttribute("aria-pressed", String(state === "on"));
        const size = state === "on" ? 24 : 20;
        button.innerHTML = `<span style="display:grid;justify-items:center;gap:1px;font-size:11px;line-height:1.1;font-weight:700;pointer-events:none"><svg viewBox="0 0 24 24" width="${size}" height="${size}" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="${ICON[state === "on" ? "on" : "off"]}"/></svg>${state === "on" ? "" : NAME}</span>`;
      };
      audio.subscribe(show);
      button.addEventListener("click", audio.toggle);
      show();
    },
    set: (christmas: boolean, sky: "day" | "dusk" | "night") => tunes.set(christmas, sky),
  },
});
