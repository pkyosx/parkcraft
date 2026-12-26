// node front-3d/build.mjs   makes web/front-3d/index.html, the 3D front page: one file with everything in it.
import {mkdirSync, readFileSync, writeFileSync} from "node:fs";
import {dirname} from "node:path";
import {fileURLToPath} from "node:url";
import {build} from "esbuild";
const here = (file) => fileURLToPath(new URL(file, import.meta.url)), page = process.argv[2] ?? `${process.env.WEB ?? here("../../web")}/front-3d/index.html`;
const bundle = async (options) => (await build({bundle: true, minify: true, format: "iife", write: false, logLevel: "warning", ...options})).outputFiles[0].text.replaceAll("</script", "<\\/script");
const parts = {
  // The greeting and the bag of a resident.
  MORE: await bundle({entryPoints: [here("more/more-main.tsx")], target: ["es2022", "safari16"], loader: {".css": "text"}, legalComments: "inline", define: {"process.env.NODE_ENV": '"production"'}}),
  // The tune, the sea and their button.
  SOUND: await bundle({entryPoints: [here("../src/front-sound.ts")], target: ["es2022", "safari16"]}),
  MAIN: await bundle({entryPoints: [here("src/main.ts")], target: "es2020", tsconfigRaw: "{}", loader: {".webp": "dataurl"}}),
};
const html = readFileSync(here("src/page.html"), "utf8").replace(/\/\*(MORE|SOUND|MAIN)\*\//g, (_, part) => parts[part]);
mkdirSync(dirname(page), {recursive: true}); writeFileSync(page, html);
