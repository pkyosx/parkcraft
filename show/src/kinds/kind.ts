import type {Event} from "../feed";

/** How one kind of key moment is told. Each game lists its own in a file here, named after the game. */
export type Kind = {
  /** What the octopus says, for viewers who do not know the rules. Games whose lines take turns choose them by themselves, with `lineFor`. */
  line?: (event: Event, names: string[]) => string;
  /** Its name on the timeline and in the recap. Kinds without one appear in neither. */
  title?: string;
  /** Which moments a recap picks first: from 3 for a nice move to 12 for one that ends the match. */
  weight?: number;
  /** The whole table reacts, so all of it stays in view. */
  shared?: boolean;
  /** About more than one player, so all of it stays in view, but only one reacts. */
  whole?: boolean;
  /** Only understood from three moves before it on, not from the one before. */
  led?: boolean;
};
export type Kinds = {[kind: string]: Kind};

export const nameOf = ({moment}: Event, names: string[]) => names[moment!.seat - 1];
