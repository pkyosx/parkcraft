import {chromium, webkit} from "playwright-core";
import {readdirSync} from "node:fs";
import {homedir} from "node:os";
import {join} from "node:path";
const cache = join(homedir(), "Library/Caches/ms-playwright");
const deep = (dir) => readdirSync(dir, {withFileTypes: true}).flatMap((item) => item.isDirectory() ? deep(join(dir, item.name)) : [join(dir, item.name)]);
/** ENGINE=webkit takes the core of Safari; PLAYWRIGHT is then a Playwright that fits the installed one. */
export async function launch(args = []) {
  if (process.env.ENGINE === "webkit") return (process.env.PLAYWRIGHT ? (await import(process.env.PLAYWRIGHT)).webkit : webkit).launch();
  const executablePath = deep(join(cache, "chromium_headless_shell-1260")).find((path) => path.endsWith("/chrome-headless-shell"));
  return chromium.launch({executablePath, args});
}
export {webkit};
