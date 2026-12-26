/** What the server tells of the clock of the park: how many real minutes a day has there, and how long after midnight in Taiwan a day begins. */
export type ParkTime = {day_minutes: number; shift_minutes: number};
const MINUTE = 60000, DAY = 1440 * MINUTE;
/** The park goes by the time in Taiwan. */
const REAL: ParkTime = {day_minutes: 1440, shift_minutes: 0};
export const parkOf = (told: unknown): ParkTime => { const p = told as Partial<ParkTime> | null | undefined; return Number.isFinite(p?.day_minutes) && p!.day_minutes! > 0 && Number.isFinite(p?.shift_minutes) ? p as ParkTime : REAL; };

/** The time of day in the park, in milliseconds since its midnight. Taiwan is 8 hours ahead. */
export const parkClock = (now: number, {day_minutes: day, shift_minutes: shift}: ParkTime) => ((now + 480 * MINUTE) % DAY - shift * MINUTE + DAY) % (day * MINUTE) * 1440 / day;

const PARTS: [number, string][] = [[5, '深夜'], [11, '早上'], [13, '中午'], [17, '下午'], [19, '傍晚'], [24, '晚上']];
/** What is written on a photo: the date in Taiwan, and the part of the day that goes with the sky of the park. */
export const dateOn = (now: number, park: ParkTime) => {
  const day = new Date(now).toLocaleDateString('sv-SE', {timeZone: 'Asia/Taipei'}), hour = parkClock(now, park) / 3600000;
  return {day, when: `${day.replaceAll('-', '.')} ${PARTS.find(([until]) => hour < until)![1]}`};
};

const told = (ms: number) => [Math.floor(ms / (60 * MINUTE)), Math.floor(ms / MINUTE) % 60].map((part) => String(part).padStart(2, '0')).join(':');
/** The time in the park and in Taiwan, as on the 2D map; only that in Taiwan while both are the same. */
export const timesAt = (now: number, park: ParkTime) => { const real = `台灣時間 ${told((now + 480 * MINUTE) % DAY)}`; return park.day_minutes === 1440 ? real : `樂園 ${told(parkClock(now, park))}・${real}`; };
