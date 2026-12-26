import {build} from "esbuild";
await build({
  entryPoints: ["src/world/main.tsx"], bundle: true, minify: true, format: "iife", target: ["es2022", "safari16"], outfile: `${process.env.WEB ?? "../web"}/world.js`, legalComments: "linked",
  define: {"process.env.NODE_ENV": '"production"'},
});
// The console has its own small file, because it is served on another port.
await build({
  entryPoints: ["src/world/console-map.tsx"], bundle: true, minify: true, format: "iife", target: ["es2022", "safari16"], outfile: `${process.env.ADMIN ?? "../admin"}/people-map.js`, legalComments: "linked",
  define: {"process.env.NODE_ENV": '"production"'},
});
