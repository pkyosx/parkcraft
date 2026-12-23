// Large pictures of whole islands, to look at every cell. node islands.mjs <name> <island...>
import {launch} from "./browser.mjs";
const [name, ...islands] = process.argv.slice(2);
const b = await launch();
const g = await (await b.newContext({viewport: {width: 1800, height: 1150}})).newPage();
g.on("pageerror", (e) => console.log("error", e.message));
await g.goto(`http://127.0.0.1:${process.env.PORT}/`);
await g.waitForFunction("window.park?.camera && !park.art.loading");
await g.screenshot({path: `shots/${name}-park.png`});
for (const island of islands) {
  if (await g.evaluate((island) => park.data.overview.islands.find(({id}) => id === island)?.closed, island)) throw new Error(`${island} is closed: set OPEN=${island}`);
  await g.evaluate((island) => { park.go({island, zone: 1}); park.flying = null; park.camera = park.goal({island, zone: 1}); }, island);
  await g.waitForFunction("park.level === 'island' && park.drawn.residents > 0 && !park.sprites.working && !park.art.loading", null, {timeout: 45000}).catch(async (error) => { console.log("stuck", await g.evaluate("JSON.stringify({level: park.level, focus: park.focus, residents: park.drawn.residents, waiting: park.drawn.waiting, sprites: park.sprites.working, loading: park.art.loading, frames: park.frames, problem: park.data.problem})")); throw error; });
  await g.waitForTimeout(2500);
  await g.screenshot({path: `shots/${name}-${island}.png`});
}
await b.close();
