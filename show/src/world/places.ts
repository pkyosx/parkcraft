import type {Seat} from "./art";
import type {Doing} from "./residents";

const stand = (list: [number, number][]): Seat[] => list.map(([x, y]) => ({kind: "stand", x, y}));
/** Two rows, half a person apart, so that nobody hides a face. */
export const STANDING = stand([[-168, -16], [158, -9], [-92, -7], [102, -20], [-30, -18], [38, -8], [-134, -70], [128, -66], [-62, -62], [70, -72], [4, -66], [-196, -78]]);

const suits = ({kind}: Seat, doing: Doing) => kind === "skate" ? doing === "stand" || doing === "walk" ? 0 : 9 : kind === "sled" ? doing === "sit" ? 0 : doing === "stand" ? 1 : 9 : kind === "stand" ? 1 : kind === "play" ? doing === "playing" ? 0 : 9 : doing === "sit" || doing === "rest" ? 0 : 9;

/** Gives everybody in a zone a place of their own in each cell, kept until they leave it. */
export class Places {
  private held = new Map<string, {seat: Seat; doing: Doing}>();
  private taken = new Set<Seat>();
  private asked = new Set<string>();
  private readonly seatsOf: (cell: string) => Seat[] | undefined;
  constructor(seatsOf: (cell: string) => Seat[] | undefined) { this.seatsOf = seatsOf; }

  /** No place is left when this answers null; the page then only counts the resident. */
  of(id: string, cell: string, doing: Doing): Seat | null {
    const key = `${id}|${cell}`;
    this.asked.add(key);
    const had = this.held.get(key);
    if (had && (had.doing === doing || doing === "walk")) return had.seat;
    const own = this.seatsOf(cell) ?? STANDING;
    const free = own.filter((seat) => (seat === had?.seat || !this.taken.has(seat)) && suits(seat, doing) < 9);
    const best = Math.min(...free.map((seat) => suits(seat, doing)));
    const seat = free.find((one) => one === had?.seat && suits(one, doing) === best) ?? free.find((one) => suits(one, doing) === best);
    if (had) this.taken.delete(had.seat);
    if (!seat) { this.held.delete(key); return null; }
    this.taken.add(seat);
    this.held.set(key, {seat, doing});
    return seat;
  }

  /** Called after everybody has been asked about: the places of the others are free again. */
  settle() {
    for (const [key, {seat}] of this.held) if (!this.asked.has(key)) { this.held.delete(key); this.taken.delete(seat); }
    this.asked.clear();
  }
}
