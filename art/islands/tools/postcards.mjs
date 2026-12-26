// node tools/postcards.mjs：寫出 web/holiday/<島>-<時段>.svg
import {build} from 'esbuild';
import fs from 'node:fs';
import path from 'node:path';
import {createRequire} from 'node:module';
const root = path.resolve(import.meta.dirname, '..'), out = path.join(root, 'node_modules/.postcards/p.cjs'), to = path.resolve(root, '../../web/holiday');
await build({entryPoints: [path.join(root, 'tools/postcards.tsx')], bundle: true, platform: 'node', format: 'cjs', jsx: 'automatic', outfile: out, define: {'process.env.NODE_ENV': '"production"'}});
fs.mkdirSync(to, {recursive: true});
for (const {name, svg} of createRequire(import.meta.url)(out).cards()) { fs.writeFileSync(path.join(to, name), svg); console.log(name, (svg.length / 1024).toFixed(0) + ' KB'); }
