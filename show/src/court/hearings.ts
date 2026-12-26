export type Line = {who: string; text: string; at: number};
export type Result = {outcome: string; /** Only for `guilty`. */ name?: string; /** Null waits for those who run the park. */ until?: number | null};
export type Side = "guilty" | "not_guilty";
/** What viewers think. The numbers come with the verdict. */
export type Opinions = {open: boolean; guilty?: number; not_guilty?: number; few?: boolean};
/** Every time is in Unix seconds, by the clock of the server. */
export type Hearing = {
  case: string; step: string; starts: number; ends: number; place: {island: string; cell: string; zone: number; name: string}; moved: number;
  rule?: string; lines?: Line[] | null; result?: Result | null; opinions?: Opinions | null; reason?: string;
};
export type Hearings = {now: number; hearings: Hearing[] | null; /** Over for a while, and their numbers have just come. */ decided?: Hearing[] | null};

/** The row of progress. A step that is not in it is only told as being heard. */
export const ROW: readonly (readonly [string, string])[] = [["scheduled", "等開庭"], ["charge", "說明案件"], ["judging", "法官考慮"], ["result", "宣布結果"]];
const HEARD = "審理中";
const OUTCOMES = new Map([["guilty", "有違規"], ["not_guilty", "沒有違規"], ["overturned", "已還清白"]]);
export const SIDES: readonly (readonly [Side, string])[] = [["guilty", "有違規"], ["not_guilty", "沒有違規"]];
const REASONS = new Map([["owner", "這件案子交給園方決定。"], ["closed", "法庭關閉了，這件案子不公開審理。"], ["free", "這件案子不用審了。"]]);
const SPEAKERS = new Map([["prosecutor", "檢察官"], ["defendant", "被告"], ["judge", "法官"]]);

export const speaker = (who: string) => SPEAKERS.get(who) ?? "現場";
export const reasonOf = ({reason}: Hearing) => REASONS.get(reason ?? "") ?? "";

export function headline({step, ends, result}: Hearing, now: number): string {
  if (step === "scheduled") return ends > now ? "等待開庭" : "馬上開庭";
  if (step === "charge") return "檢察官說明中";
  if (step === "judging") return ends > now ? "法官考慮中" : HEARD;
  if (step === "result") return OUTCOMES.get(result?.outcome ?? "") ?? "結果宣布了";
  return step === "cancelled" ? "取消開庭" : HEARD;
}

function span(seconds: number): string {
  const [hours, minutes] = [Math.floor(seconds / 3600), Math.floor(seconds / 60) % 60];
  return hours ? `${hours} 小時 ${minutes} 分` : minutes ? `${minutes} 分 ${seconds % 60} 秒` : `${seconds} 秒`;
}
const COUNTED = new Map([["scheduled", "再過"], ["charge", "這一步還有"], ["judging", "最多還有"]]);
/** Nothing once the time is up, and for a step that has no known end. */
export function countdown({step, ends}: Hearing, now: number): {says: string; left: string} | null {
  const says = COUNTED.get(step), seconds = Math.ceil(ends - now);
  return says && seconds > 0 ? {says, left: span(seconds)} : null;
}

const over = ({step}: Hearing) => step === "result" || step === "cancelled";
const SOON = 15;
/** Whether something can change at any moment. */
export const pressing = (one: Hearing, now: number) => one.step === "scheduled" ? one.starts - now <= SOON : !over(one);
/** What is going on comes first. What is over goes when its time is up, even if nobody answers. */
export const listed = (all: Hearing[], now: number) => all.filter((one) => !over(one) || one.ends > now).sort((a, b) => Number(pressing(b, now)) - Number(pressing(a, now)));

/** What is told about the opinions once nobody can give one any more. Nothing if they were closed before the verdict. */
export function tally({step, opinions, result}: Hearing): string[] {
  if (step !== "result" || !opinions || opinions.open) return [];
  const {few, guilty, not_guilty} = opinions, counted = guilty !== undefined && not_guilty !== undefined;
  if (!few && !counted) return ["稍後公布人數。"];
  return [few ? "猜的人太少，不公布人數。" : `${result?.outcome === "overturned" ? "改判以前猜的：" : ""}猜有違規 ${guilty} 人，猜沒有違規 ${not_guilty} 人。`, "觀眾猜的不影響判決。"];
}

const DATE = new Intl.DateTimeFormat("zh-TW", {timeZone: "Asia/Taipei", month: "numeric", day: "numeric", hour: "2-digit", minute: "2-digit", hourCycle: "h23"});
export const date = (seconds: number) => DATE.format(new Date(seconds * 1000));

/** How far the server is ahead of a clock of ours that never jumps. It tells whole seconds, so the greatest difference is the nearest, and a countdown never goes back up. */
export function aheadOf(before: number | null, now: number, clock: number): number {
  const ahead = now - clock;
  return before !== null && before >= ahead && before - ahead < 2 ? before : ahead;
}
