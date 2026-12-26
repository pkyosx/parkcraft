import type {Sky} from "./map";
import {isBath} from "./bath.ts";
import {dutyOf} from "./staff.ts";
import {DOING} from "./residents.ts";
import type {Pose, Resident} from "./residents";

type Shift = Record<Sky, Record<string, string>>;
/** What the staff are busy with, by post, by the time of day and by the place where they are. Written by those who write their days. */
const SHIFTS: Record<string, Shift> = {
  pier: {
    day: {"gate/pier": "替下船的旅客指路", "gate/arch": "在拱門接第一次來的", "gate/plaza": "帶新旅客認識廣場"},
    dusk: {"gate/pier": "揮手送今天的船班", "gate/arch": "回答旅客的問題", "gate/plaza": "記下今天來了幾位"},
    night: {"gate/plaza": "寫明天的接待清單", "gate/juice": "休息中，等等回崗位", "gate/arch": "替晚到的旅客指路"},
  },
  night: {
    day: {"gate/luggage": "替午睡的旅客蓋毯子", "gate/plaza": "曬今晚要用的毯子", "lighthouse/hammock": "補吊床邊的毯子"},
    dusk: {"gate/plaza": "把曬好的毯子收回", "gate/luggage": "把毯子一條條摺好", "lighthouse/hammock": "檢查吊床綁牢沒有"},
    night: {"gate/luggage": "守夜，替旅客蓋毯子", "gate/plaza": "看誰需要一條毯子", "lighthouse/hammock": "巡吊床，補蓋毯子"},
  },
  prosecutor: {
    day: {"gate/plaza": "整理公事包的文件", "gate/wall": "讀留言牆找線索", "gate/arch": "替旅客說明規則"},
    dusk: {"gate/wall": "重讀今天的留言", "gate/breeze": "沿步道巡一圈", "gate/plaza": "寫今天的值勤紀錄"},
    night: {"gate/arch": "站夜崗，看著門口", "gate/wall": "再核對一次留言", "gate/breeze": "休息中，等等回崗位"},
  },
  judge: {
    day: {"gate/belltower": "慢慢讀法院的規則", "gate/breeze": "再讀一遍同一條規則", "gate/juice": "替旅客慢慢解說法院"},
    dusk: {"gate/breeze": "想規則有沒有漏寫", "gate/belltower": "把文件排好再排一次", "gate/juice": "聽旅客說今天的事"},
    night: {"gate/belltower": "把規則再看最後一遍", "gate/breeze": "休息中，等等回崗位", "gate/plaza": "慢慢巡一圈看看大家"},
  },
};
/** Goes anywhere, so there is no list for it. It may be on the island without going on patrol. */
const PATROL = "在島上走走";

/** What stands below the name of somebody on the staff: nothing once it is offline, and except for the police nothing on the way or where there is nothing to do. */
export function busyWith(one: Pick<Resident, "post" | "asleep">, place: string, sky: Sky, walks: boolean): string | null {
  if (one.asleep || !dutyOf(one)) return null;
  if (one.post === "police") return PATROL;
  return walks ? null : SHIFTS[one.post!]?.[sky][place] ?? null;
}

/** The same for a list, where everybody does something. */
export const doingAt = (one: Pick<Resident, "post" | "asleep">, doing: Pose["do"], place: string, sky: Sky): string =>
  (doing === "playing" || doing === "inside" || isBath(doing) ? null : busyWith(one, place, sky, doing === "walk")) ?? DOING[doing];
