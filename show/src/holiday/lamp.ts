import {toScreen} from "../world/camera";
import type {Camera, View} from "../world/camera";
import {pointIn, unitOf} from "../world/map";
import type {At, Cell, Site, Sky} from "../world/map";
import type {Body} from "../world/paint";
import type {Box} from "../world/room";
import type {Cloud} from "./cloud";
import {buildOf} from "./meet";
import type {Shared} from "./meet";
import {CLOUD_BOX, LAMP, drawShadowScene, drawSign, seenAt, stageAt} from "./shadow";

/** Where the lamp stands. */
export const LIGHTHOUSE = "lighthouse", TOP = "top";
/** Where the sentence is told: beside the lamp, on the side without the cloud. */
const TOLD: At = [140, -150];

const NAMES = {head: "頭", body: "身體", tail: "尾巴"};

type Seen = {camera: Camera; view: View; top: number; now: number; still: boolean};

/** The cloud and the light on it, to be drawn over the things of its row and under the residents. Answers what no text may cover. */
export function paintCloud(c: CanvasRenderingContext2D, {camera, view, top, now, still}: Seen, cloud: Cloud, site: Site, cell: Cell, sky: Sky): Box[] {
  const unit = unitOf(site) * camera.k, stage = stageAt(toScreen(camera, view, pointIn(site, cell, ...LAMP)), unit, top);
  drawShadowScene(c, stage, cloud.shadow, now, sky, still);
  const {lamp: [x, y], cloud: [cx, cy], size} = stage, {left, right, top: high, bottom} = CLOUD_BOX;
  return [
    {x: x - 46 * unit, y: y - 50 * unit, w: 92 * unit, h: 98 * unit, weight: 10},
    {x: cx - left * size, y: cy - high * size, w: (left + right) * size, h: (high + bottom) * size, weight: cloud.shadow ? 10 : 2},
  ];
}

/** Those at the lamp hold up a board, and once the light has turned the page tells what all read. */
export function atLamp(all: Body[], {shadow, raised, missing}: Cloud, site: Site, cells: Map<string, Cell>, now: number, still: boolean): Shared[] {
  const cell = site.id === LIGHTHOUSE && cells.get(TOP);
  if (!cell) return [];
  const shared: Shared[] = [];
  for (const {by, kind} of raised) {
    const body = all.find(({one}) => one.id === by);
    if (!body || body.cell !== TOP || body.posture !== "stand" || body.act || body.plays) continue;
    body.posture = "high";
    const {high} = buildOf(body), side = body.left ? -1 : 1;
    shared.push({row: body.row, x: body.x, y: body.y, front: true, id: `sign ${by}`, shown: 0, text: "", draw: (c) => { c.scale(side, 1); drawSign(c, kind, [high.x, high.y]); }});
  }
  const seen = shadow && seenAt(shadow, now, still);
  const [x, y] = pointIn(site, cell, ...TOLD);
  if (seen?.shadow) shared.push({row: cell.row, x, y, id: shadow!.id, slim: true, shown: seen.shadow, text: shadow!.text});
  else if (missing.length) shared.push({row: cell.row, x, y, id: "missing", shown: 1, text: `雲上的影子還差${missing.map((kind) => NAMES[kind]).join("和")}`});
  return shared;
}
