// The first visit on a phone: how long until something and until the island is seen, and what is loaded. ./with.sh 50 day 100 node open.mjs [island] [rounds]; STEPS=1 lists when each file is asked for and has come
// The network is a plain mobile one and the processor four times slower. The stand-in server compresses files like the real one.
import {launch} from "./browser.mjs";
const [island = "gate", rounds = "3"] = process.argv.slice(2);
const b = await launch();
const middle = (list) => list.sort((a, b) => a - b)[list.length >> 1];
for (const place of ["", `island/${island}`]) {
  const runs = [];
  for (let n = 0; n < +rounds; n++) {
    const c = await b.newContext({viewport: {width: 390, height: 664}, deviceScaleFactor: 2, hasTouch: true, isMobile: true});
    const g = await c.newPage(), cdp = await c.newCDPSession(g), files = [], paths = new Map(), sent = new Map(), steps = [];
    let zero = 0;
    cdp.on("Network.requestWillBeSent", ({requestId, timestamp, request}) => { zero ||= timestamp; sent.set(requestId, timestamp); });
    cdp.on("Network.responseReceived", ({requestId, response}) => paths.set(requestId, new URL(response.url).pathname));
    cdp.on("Network.loadingFinished", ({requestId, encodedDataLength, timestamp}) => { files.push([paths.get(requestId) ?? "", encodedDataLength]); steps.push(`${Math.round((sent.get(requestId) - zero) * 1000)}-${Math.round((timestamp - zero) * 1000)} ${paths.get(requestId)}`); });
    await cdp.send("Network.enable");
    await cdp.send("Network.emulateNetworkConditions", {offline: false, latency: 80, downloadThroughput: 10e6 / 8, uploadThroughput: 3e6 / 8});
    await cdp.send("Emulation.setCPUThrottlingRate", {rate: 4});
    const from = Date.now();
    await g.goto(`http://127.0.0.1:${process.env.PORT}/${place}`, {waitUntil: "commit"});
    await g.waitForFunction("window.park?.frames > 0", null, {timeout: 60000});
    const first = Date.now() - from;
    await g.waitForFunction(place ? "park.drawn.residents > 0 && !park.drawn.waiting" : "!park.art.loading", null, {timeout: 60000});
    const seen = Date.now() - from;
    await g.waitForTimeout(1500);
    runs.push({first, seen, kb: files.reduce((sum, [, size]) => sum + size, 0) / 1024, files: files.sort((a, b) => b[1] - a[1]).slice(0, 6).map(([path, size]) => `${path} ${Math.round(size / 1024)}`), count: files.length});
    if (process.env.STEPS && !n) console.log(steps.join("\n"));
    await c.close();
  }
  console.log(place || "park", JSON.stringify({first: middle(runs.map(({first}) => first)), seen: middle(runs.map(({seen}) => seen)), kb: Math.round(middle(runs.map(({kb}) => kb))), requests: runs[0].count, largest: runs[0].files}));
}
await b.close();
