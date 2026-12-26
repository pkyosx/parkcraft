// node build-front-sound.mjs FILE   the sound of the 3D front page, which takes it into its one file
import {build} from "esbuild";
await build({entryPoints: ["src/front-sound.ts"], bundle: true, minify: true, format: "iife", target: ["es2022", "safari16"], outfile: process.argv[2]});
