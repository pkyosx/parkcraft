// Screenshots of every level, desktop then phone, in one browser. The server decides the time of day.
import {launch} from "./browser.mjs";
const [name] = process.argv.slice(2), port = process.env.PORT;
const b = await launch();
for (const [kind, viewport, deviceScaleFactor] of [["wide", {width: 1280, height: 800}, 1], ["phone", {width: 390, height: 760}, 2]]) {
  const g = await (await b.newContext({viewport, deviceScaleFactor})).newPage();
  g.on("pageerror", (e) => console.log("error", e.message));
  await g.goto(`http://127.0.0.1:${port}/`);
  const shot = async (level) => {
    await g.waitForFunction((level) => window.park?.camera && park.level === level && !park.flying && !park.sprites.working && !park.art.loading && (level === "park" || park.drawn.residents > 0), level);
    await g.waitForTimeout(350);
    await g.screenshot({path: `shots/${name}-${kind}-${level}.png`});
  };
  await shot("park");
  await g.evaluate("park.go({island: 'reversi', zone: 1})"); await shot("island");
  await g.evaluate("park.go({island: 'reversi', zone: 1, cell: 'beach'})"); await shot("cell");
  await g.context().close();
}
await b.close();
