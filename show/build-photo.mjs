import {build} from "esbuild";
await build({entryPoints: ["src/world/photo-page.tsx"], bundle: true, minify: true, format: "iife", target: ["es2022", "safari16"], outfile: `${process.env.WEB ?? "../web"}/photo.js`, legalComments: "linked", define: {"process.env.NODE_ENV": '"production"'}});
