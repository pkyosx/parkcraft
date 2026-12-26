import React, {memo} from "react";
import {Person} from "./kit/person";
import type {LookData} from "./kit/person";
import catalog from "../../internal/looks/looks.json";

/** The server only sends what differs from the start of each field. */
export type LookParts = Partial<LookData>;
const START = Object.fromEntries(catalog.fields.map((field) => [field.id, "many" in field ? [] : (field as {start?: string}).start])) as unknown as LookData;
const TOPS = new Map(catalog.fields.find(({id}) => id === "top_color")!.parts.map((part) => [part.id, (part as {hex?: string}).hex!]));
/** The colour of the clothes, which an avatar takes over from its AI. */
export const clothesColor = (parts: LookParts) => TOPS.get(parts.top_color ?? START.top_color) ?? TOPS.get(START.top_color)!;

const full = new WeakMap<LookParts, LookData>();
/** The same parts give the same object, so that nothing is drawn again while walking. */
export function fullLook(parts: LookParts): LookData {
  if (!full.has(parts)) full.set(parts, {...START, ...parts});
  return full.get(parts)!;
}

const HEAD: Record<string, number> = {small: -176, round: -200, tall: -227};
/** Head and shoulders, for cards and name plates. */
export const Portrait = memo(({look, size}: {look: LookParts; size: number}) => (
  <svg className="face" viewBox={`-105 ${(HEAD[look.build ?? ""] ?? -202) - 123} 210 210`} width={size} height={size} aria-hidden="true"><Person look={fullLook(look)} shadow={false} /></svg>
));
