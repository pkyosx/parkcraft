import {fileOf} from "./photo-layout";
import type {Photo} from "./photo-layout";

export const touch = matchMedia("(pointer: coarse)").matches;
export type Developed = {file: File; url: string};

export async function develop(canvas: HTMLCanvasElement, photo: Pick<Photo, "place" | "day">): Promise<Developed> {
  const blob = await new Promise<Blob>((done, fail) => canvas.toBlob((made) => made ? done(made) : fail(new Error("no image")), "image/png"));
  return {file: new File([blob], fileOf(photo), {type: "image/png"}), url: URL.createObjectURL(blob)};
}

export const download = ({file, url}: Developed) => Object.assign(document.createElement("a"), {href: url, download: file.name}).click();
