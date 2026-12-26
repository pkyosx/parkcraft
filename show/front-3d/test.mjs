// node front-3d/test.mjs   the unit tests of the 3D front page.
import {spawnSync} from "node:child_process";
import {mkdtempSync, readdirSync, rmSync} from "node:fs";
import {tmpdir} from "node:os";
import {join} from "node:path";
import {fileURLToPath} from "node:url";
import {build} from "esbuild";
const src = fileURLToPath(new URL("src", import.meta.url)), out = mkdtempSync(join(tmpdir(), "front-3d-"));
await build({entryPoints: readdirSync(src).filter((file) => file.endsWith(".test.ts")).map((file) => join(src, file)), bundle: true, platform: "node", format: "esm", loader: {".webp": "dataurl"}, outdir: out, outExtension: {".js": ".mjs"}, logLevel: "warning"});
const {status} = spawnSync(process.execPath, ["--test", ...readdirSync(out).map((file) => join(out, file))], {stdio: "inherit"});
rmSync(out, {recursive: true}); process.exit(status ?? 1);
