import type {Island} from './island';
import {onsen} from './onsen';
import {football} from './football';
import {armies} from './armies';
/** Islands that appear nowhere on the page: no land, no sign, no boats. Without its name here an island is back with everything it has. */
export const HIDDEN = ['armies', 'bluff'];
export const NEW: Island[] = [onsen, football, armies].filter((q) => q && !HIDDEN.includes(q.isle.id));
