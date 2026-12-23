import {build} from "esbuild";
// The server has no island and no audience yet; FULL=1 builds them in, for serve.py only.
const full = !!process.env.FULL;
await build({
  entryPoints: ["src/show.tsx"], bundle: true, minify: true, format: "iife", target: ["es2022", "safari16"], outfile: full ? "full/show.js" : "../web/show.js", legalComments: "linked",
  define: {"process.env.NODE_ENV": '"production"', ISLANDS: full ? '["reversi"]' : "[]", AUDIENCE: String(full)},
});
