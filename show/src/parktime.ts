/** What the server tells of the clock of the park: its time, how many real minutes a day has there, and how long after midnight in Taiwan a day begins. */
export type ParkTime = {clock: string; day_minutes: number; shift_minutes: number};
/** The park goes by the time in Taiwan. */
export const REAL: ParkTime = {clock: "", day_minutes: 1440, shift_minutes: 0};

const MINUTE = 60000, DAY = 1440 * MINUTE;
const told = (ms: number) => [Math.floor(ms / (60 * MINUTE)), Math.floor(ms / MINUTE) % 60].map((part) => String(part).padStart(2, "0")).join(":");
/** Since midnight in Taiwan, which is 8 hours ahead. */
const today = (now: number) => (now + 8 * 60 * MINUTE) % DAY;

/** The time of day in the park, in milliseconds since its midnight. */
export const parkClock = (now: number, {day_minutes: day, shift_minutes: shift}: ParkTime) => (today(now) - shift * MINUTE + DAY) % (day * MINUTE) * 1440 / day;

/** The time in the park and in Taiwan, as one text; only that in Taiwan while both are the same. */
export function timesAt(now: number, park: ParkTime, brief = false): string {
  const real = `${brief ? "台灣" : "台灣時間"} ${told(today(now))}`;
  return park.day_minutes === 1440 ? real : `樂園 ${told(parkClock(now, park))}・${real}`;
}
