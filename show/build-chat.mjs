import {build} from "esbuild";
await build({entryPoints: ["src/lounge/main.tsx"], bundle: true, minify: true, format: "iife", target: ["es2022", "safari16"], outfile: `${process.env.WEB ?? "../web"}/chat.js`, legalComments: "linked", define: {"process.env.NODE_ENV": '"production"'}});
