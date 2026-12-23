import type {Sky} from "./map";

export type Moment = {island: string; zone: number; cell: string; sky: Sky; /** Seconds, 0 when the visitor wants less motion. */ time: number; still: boolean};
/**
 * Draws in the units of the cell art: the origin is the middle of the lower edge of the cell, which is
 * 425 wide and 235 deep, and up is negative. Leave the canvas as it was found.
 */
export type Draw = (canvas: CanvasRenderingContext2D, moment: Moment) => void;
/** Something for a while in one cell, such as a campfire: `behind` the residents or `front` of them. */
export type Overlay = {behind?: Draw; front?: Draw};
export type Overlays = (island: string, zone: number, cell: string) => Overlay | null;
