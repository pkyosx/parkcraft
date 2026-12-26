import {build} from "esbuild";
import {readFileSync} from "node:fs";
const {islands} = JSON.parse(readFileSync("../internal/world/world.json", "utf8"));
await build({entryPoints: ["src/paper/main.tsx"], bundle: true, minify: true, format: "iife", target: ["es2022", "safari16"], outfile: "../web/paper.js", legalComments: "none", define: {"process.env.NODE_ENV": '"production"', ISLAND_NAMES: JSON.stringify(Object.fromEntries(islands.map(({id, name}) => [id, name])))}});
