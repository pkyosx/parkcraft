import type {Game} from "./game";
import * as listed from "./games";

export const GAMES: Record<string, Game> = {...listed};
