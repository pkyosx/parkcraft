// Lets a test import a page: Node leaves out types but does not read JSX, and wants every file name in full.
import {existsSync, readFileSync} from "node:fs";
import {register} from "node:module";
import {fileURLToPath} from "node:url";
import typescript from "typescript";

export function resolve(name, context, next) {
  const ending = name.startsWith(".") && ["", ".ts", ".tsx"].find((ending) => /\.\w+$/.test(name + ending) && existsSync(new URL(name + ending, context.parentURL)));
  return next(name + (ending || ""), context);
}

export function load(url, context, next) {
  if (!url.endsWith(".tsx")) return next(url, context);
  const {JsxEmit, ModuleKind, ScriptTarget} = typescript;
  return {format: "module", shortCircuit: true, source: typescript.transpileModule(readFileSync(fileURLToPath(url), "utf8"), {compilerOptions: {jsx: JsxEmit.React, module: ModuleKind.ESNext, target: ScriptTarget.ES2022}}).outputText};
}

export const readsPages = () => register(import.meta.url);
