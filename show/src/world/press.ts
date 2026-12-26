import type {Seat} from "./art";
import type {Resident} from "./residents";

export type Press = "reporter" | "editor";
const TITLES: Record<Press, string> = {reporter: "記者", editor: "主編"};
const isPress = (press = ""): press is Press => Object.hasOwn(TITLES, press);
/** Undefined for everybody who is not with the newspaper, and for work that this page does not know. */
export const pressOf = ({press}: Pick<Resident, "press">): string | undefined => isPress(press) ? TITLES[press] : undefined;

/** The first place is the editor's, right before the door of the stand. */
const STAND = [[122, -52], [58, -52], [186, -52], [10, -6], [72, -6], [134, -6], [196, -6]].map(([x, y], n): Seat => ({kind: n ? "press" : "editor", x, y, ...x > 122 && {flip: true}}));
export const pressSeats = (island: string, cell: string): Seat[] => island === "gate" && cell === "wall" ? STAND : [];
/** Set where somebody has a place at the stand. */
export const pressAt = ({press}: Pick<Resident, "press">, island: string, cell: string): Press | null => isPress(press) && pressSeats(island, cell).length ? press : null;
