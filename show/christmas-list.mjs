// Writes down which Christmas pictures there are, so that pages ask for no others. Run it after adding or removing any.
import {readdirSync, writeFileSync} from "node:fs";
const root = new URL("../web/art/xmas/", import.meta.url);
const names = readdirSync(root, {recursive: true}).filter((name) => name.endsWith(".svg")).map((name) => name.slice(0, -4)).sort();
writeFileSync(new URL("list.json", root), JSON.stringify(names) + "\n");
console.log(names.length, "pictures");
