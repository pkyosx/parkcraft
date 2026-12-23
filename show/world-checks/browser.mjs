import {chromium, webkit} from "playwright-core";
import {readdirSync} from "node:fs";
import {homedir} from "node:os";
import {join} from "node:path";
const cache = join(homedir(), "Library/Caches/ms-playwright");
const deep = (dir) => readdirSync(dir, {withFileTypes: true}).flatMap((item) => item.isDirectory() ? deep(join(dir, item.name)) : [join(dir, item.name)]);
export function launch(args = []) {
  const executablePath = deep(join(cache, "chromium_headless_shell-1260")).find((path) => path.endsWith("/chrome-headless-shell"));
  return chromium.launch({executablePath, args});
}
export {webkit};
