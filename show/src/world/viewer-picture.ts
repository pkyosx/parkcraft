import {Art} from "./art";
import {closeTo, freeOf, levelOf, widen, withWhole} from "./camera";
import {Chatter} from "./chatter";
import {Decorations} from "./christmas";
import {paintFireworks, showAt} from "./fireworks";
import type {Rect, Sky} from "./map";
import {paint} from "./paint";
import type {Scene} from "./paint";
import {PICTURE} from "./photo-layout";
import type {Line} from "./residents";
import {Sprites} from "./sprites";
import {Magic} from "./summons";

/** After this long a picture that has not come is left out. */
const PATIENCE = 15000;

/** Shows an island as soon as it is there, instead of letting it come up slowly. */
class Whole extends Art {
  override arrival(island: string, cells: string[], sky: Sky, now: number) { return super.arrival(island, cells, sky, now) ? 1 : 0; }
}

/** Keeps saying what is said aloud at one moment. */
class Lasting extends Chatter {
  private readonly lines: ReturnType<Chatter["aloud"]>;
  constructor(from: Chatter) { super(); this.lines = from.aloud(); }
  override now(_: Line[], __: number, far: (by: string) => number | null, room: (line: Line, at?: number) => number | null) {
    return this.lines.filter(({line, at}) => far(line.by) !== null && room(line, at) !== null).map((one) => ({...one, from: -Infinity, until: Infinity}));
  }
}

/** Paints the moment of `scene` once more, in the shape of a photo and with all of the map that `panels` leave free; from far away, only as much sea as the open islands need. `people` are those on the screen; nobody of them is cut off above or below. Nothing that belongs to the map on the screen is changed. */
export async function pictureOf(scene: Scene, panels: Rect[], people: {x: number; y: number; size: number}[] = []) {
  let wake = () => {};
  const ready = () => wake(), {w, h} = PICTURE;
  const art = new Whole(ready).share(scene.art), sprites = new Sprites(ready, [1.5, 2, 2.5]), christmas = scene.christmas && new Decorations(ready).share(scene.christmas);
  const canvas = Object.assign(document.createElement("canvas"), {width: w, height: h}), c = canvas.getContext("2d")!;
  const free = freeOf(scene.view, scene.top, panels), islands = scene.park.sites.filter(({open}) => open).map(({box}) => box);
  const far = levelOf(scene.camera.k, scene.steps) === "park", area = far ? closeTo(islands, scene.camera, scene.view, free) : withWhole(free, people, scene.view);
  const {camera, view} = widen(scene.camera, scene.view, area, w / h, far && area !== free), show = showAt(scene.overview, scene.now);
  const moment: Scene = {
    ...scene, camera, view, top: 0, panels: [], art, christmas, magic: new Magic(ready).share(scene.magic), chatter: new Lasting(scene.chatter), kept: new Map(scene.kept),
    places: scene.places.copy(), others: new Map([...scene.others].map(([id, crowd]) => [id, {...crowd, places: crowd.places.copy()}])),
    lights: () => { if (show !== null) paintFireworks(c, view, 0, scene.overview.sky, show, scene.still); },
  };
  const turn = () => new Promise<void>((done) => { const timer = setTimeout(done, 120); wake = () => { clearTimeout(timer); setTimeout(done); }; });
  const draw = () => paint(c, sprites, w / view.w, moment), start = performance.now(), late = () => performance.now() - start > PATIENCE;
  const comes = () => Boolean(art.loading || sprites.busy || christmas?.loading || moment.magic.loading);
  // An island that has just come is drawn only in the next turn.
  let drawn = draw(), whole = 0;
  while (whole < 2 && !late()) {
    // The sprites give up what is not drawn for longer.
    const painted = performance.now();
    do await turn(); while (comes() && performance.now() - painted < 1000 && !late());
    drawn = draw();
    whole = drawn.waiting || comes() ? 0 : whole + 1;
  }
  if (drawn.waiting) throw new Error("the island did not come");
  return {canvas, camera, view, drawn};
}
