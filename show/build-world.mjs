import {build} from "esbuild";
await build({
  entryPoints: ["src/world/main.tsx"], bundle: true, minify: true, format: "iife", target: ["es2022", "safari16"], outfile: `${process.env.WEB ?? "../web"}/world.js`, legalComments: "linked",
  define: {"process.env.NODE_ENV": '"production"'},
});
