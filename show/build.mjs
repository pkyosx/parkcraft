import {build} from "esbuild";
// The server has no island yet; FULL=1 builds it in, for serve.py only.
const full = !!process.env.FULL;
await build({
  entryPoints: ["src/show.tsx"], bundle: true, minify: true, format: "iife", target: ["es2022", "safari16"], outfile: full ? "full/show.js" : "../web/show.js", legalComments: "linked",
  define: {"process.env.NODE_ENV": '"production"', ISLANDS: full ? '["reversi"]' : "[]"},
});
