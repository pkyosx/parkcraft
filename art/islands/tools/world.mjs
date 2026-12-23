// node tools/world.mjs <world.json> <出去的資料夾>
import {build} from 'esbuild';
import fs from 'node:fs';
import path from 'node:path';
import {createRequire} from 'node:module';
const root = path.resolve(import.meta.dirname, '..'), require = createRequire(import.meta.url), out = path.join(root, 'node_modules/.export/world.cjs'), [map, to] = process.argv.slice(2);
await build({entryPoints: [path.join(root, 'tools/world.tsx')], bundle: true, platform: 'node', format: 'cjs', jsx: 'automatic', outfile: out, define: {'process.env.NODE_ENV': '"production"'}});
const {files, seats, clear, tables, weather} = require(out), list = files(JSON.parse(fs.readFileSync(map, 'utf8')));
for (const f of list) { fs.mkdirSync(path.dirname(path.join(to, f.name)), {recursive: true}); fs.writeFileSync(path.join(to, f.name), f.svg); }
fs.writeFileSync(path.join(to, 'cells.json'), JSON.stringify({cells: Object.entries(seats).flatMap(([id, c]) => Object.keys(c).map((q) => `${id}/${q}`)), seats, clear, tables, weather}));
const kb = (q) => (list.filter((f) => f.name.includes(q)).reduce((n, f) => n + f.svg.length, 0) / 1024).toFixed(0);
console.log(list.length, 'files; reversi by day', kb('reversi/') / 3 | 0, 'KB; grounds', kb('ground-'), 'KB');
