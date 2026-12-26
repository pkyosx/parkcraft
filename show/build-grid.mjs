// The grid world. DEMO=<file.html> makes one file instead that opens anywhere, with invented residents.
import {build} from "esbuild";
import {readFileSync, writeFileSync} from "node:fs";
const demo = process.env.DEMO;
const {outputFiles} = await build({
  entryPoints: [demo ? "src/grid/demo-main.tsx" : "src/grid/main.tsx"], bundle: true, minify: true, format: "iife", target: ["es2022", "safari16"], outfile: "../web/grid.js", legalComments: demo ? "none" : "linked", write: false,
  define: {"process.env.NODE_ENV": '"production"'},
});
if (!demo) for (const {path, contents} of outputFiles) writeFileSync(path, contents);
else {
  const css = readFileSync("../web/grid.css", "utf8").replace(/@font-face.*\n/, "");
  const page = readFileSync("../web/grid.html", "utf8");
  writeFileSync(demo, page.replace(/<link rel="stylesheet".*/, () => `<style>${css}</style>`).replace(/<script defer.*/, () => `<script>${outputFiles[0].text.replaceAll("</script", "<\\/script")}</script>`));
}
