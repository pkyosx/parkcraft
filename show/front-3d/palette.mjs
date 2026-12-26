// node front-3d/palette.mjs   takes the colours of the looks from internal/looks/looks.json into src/palette.json, so that nobody types them twice.
import {readFileSync, writeFileSync} from 'node:fs';
const {fields} = JSON.parse(readFileSync(new URL('../../internal/looks/looks.json', import.meta.url), 'utf8')), of = (id) => Object.fromEntries(fields.find((f) => f.id === id).parts.map((p) => [p.id, p.hex])), ids = (id) => fields.find((f) => f.id === id).parts.map((p) => p.id);
writeFileSync(new URL('src/palette.json', import.meta.url), JSON.stringify({skin: of('skin'), hair: of('hair_color'), top: of('top_color'), bottom: of('bottom_color'), kinds: ids('kind'), hairs: ids('hair'), hats: ids('hat')}, null, 1) + '\n');
