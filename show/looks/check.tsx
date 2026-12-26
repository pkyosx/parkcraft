import React from "react";
import {renderToStaticMarkup} from "react-dom/server";
import {Person} from "../src/kit/person";
import type {LookData} from "../src/kit/person";
import {fullLook} from "../src/face";
import {GRASS, looksOf} from "../src/look";
import type {Player} from "../src/feed";
import catalog from "../../internal/looks/looks.json";

/** Every part of the list is drawn, each in its own way, and nothing but the list gets into the picture. */
const draw = (look: object) => renderToStaticMarkup(<Person look={fullLook(look as Partial<LookData>)} />);
const problems: string[] = [];
for (const field of catalog.fields) {
  if (field.id === "sex" || field.id === "outfit") continue;
  const around: object[] = field.id === "hair_color" ? [{hair: "long"}] : [{}, {kind: "robot"}, {kind: "cat", build: "round"}];
  for (const rest of around) {
    if (field.id in rest) continue;
    const seen = new Map<string, string>();
    for (const {id} of field.parts) {
      const markup = draw({...rest, [field.id]: "many" in field ? [id] : id});
      if (/NaN|undefined|null/.test(markup)) problems.push(`${field.id} ${id}: broken shape`);
      if (seen.has(markup)) problems.push(`${field.id}: ${id} looks like ${seen.get(markup)} with ${JSON.stringify(rest)}`);
      seen.set(markup, id);
      if (markup !== draw({...rest, [field.id]: "many" in field ? [id] : id})) problems.push(`${field.id} ${id}: drawn differently the second time`);
    }
  }
}
const evil = `"><script>alert(1)</script>`;
const bad = draw({...Object.fromEntries(catalog.fields.map(({id}) => [id, evil])), marks: [evil, "freckles"]});
if (bad.includes("script") || bad.includes("alert")) problems.push("a foreign text got into the picture");
const apart = (a: string, b: string) => [1, 3, 5].reduce((sum, at) => sum + Math.abs(parseInt(a.slice(at, at + 2), 16) - parseInt(b.slice(at, at + 2), 16)), 0);
const teams = ["football-rush", "football-wall", "football-passer", "football-rounds"].map((id) => ({id, house: true}) as Player);
const guests = catalog.fields.find(({id}) => id === "top_color")!.parts.map(({id}) => ({id: `guest-${id}`, author: {id, name: id, look: {top_color: id}}}) as unknown as Player);
for (const home of teams) for (const other of [...teams.filter((team) => team !== home), ...guests]) for (const match of [[home, other], [other, home]]) {
  const [a, b] = looksOf(match), house = match[0] === home ? a : b;
  if (apart(a.color, b.color) < 150) problems.push(`${home.id} against ${other.id}: shirts ${a.color} and ${b.color} look alike`);
  if (GRASS.includes(house.color)) problems.push(`${home.id} against ${other.id}: nobody sees ${house.color} on the grass`);
}
if (problems.length) { console.error(problems.join("\n")); process.exit(1); }
console.log("all parts are drawn, and football teams can be told apart");
