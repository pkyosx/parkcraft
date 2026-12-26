import {build} from "esbuild";
await build({entryPoints: ["src/holiday/main.tsx"], bundle: true, minify: true, format: "iife", target: ["es2022", "safari16"], outfile: "../web/postcards.js", legalComments: "none", define: {"process.env.NODE_ENV": '"production"'}});
