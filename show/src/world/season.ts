import type {Sky} from "./map";

const HOUR = 3600000;
/** Which picture of the park is shown. Without the decorations, a night that began on 24 or 25 December in Taiwan still has one with snow. */
export function pictureOf(sky: Sky, now: number, decorated = false): Sky | `${Sky}-xmas` | "christmas" {
  if (decorated) return `${sky}-xmas`;
  // Taiwan is 8 hours ahead, and a night belongs to the day before until 6 in the morning.
  const day = new Date(now + (8 - 6) * HOUR);
  return sky === "night" && day.getUTCMonth() === 11 && [24, 25].includes(day.getUTCDate()) ? "christmas" : sky;
}
