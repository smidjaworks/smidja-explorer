// The UI's calls to Go: search with an image from outside the library (ADR 0055, board 72).
// Only the files of this folder talk to Go (ADR 0019).

import { SimilarOutside as SimilarOutsideEvent } from "../../bindings/events";
import type { OutsideImage as OutsideImageDTO, OutsideSaved } from "../../bindings/reflib/internal/api/models";
import * as OutsideService from "../../bindings/reflib/internal/app/feature/outside/outsideservice";
import { on } from "./internal";
import type { Stoppable } from "./core";
import { similarOf } from "./internal";
import type { Similar, SimilarScope } from "./similar";

export type { OutsideSaved };
/** How an outside image came: pasted, dropped on the search field or its button, or chosen with the dialog. */
export type OutsideOrigin = "pasted" | "dropped" | "chosen";
/** An image, or several, held in Go's memory to search with, while its tab is open. */
export interface OutsideImage extends Omit<OutsideImageDTO, "files" | "origin"> {
  origin: OutsideOrigin;
  files: number[];
}
/** A drop on the search field: the image held, or the reason nothing was, with its values. */
export interface OutsideDrop {
  image: OutsideImage;
  reason: string;
  values: Record<string, string>;
}
const outsideOf = (img: OutsideImageDTO): OutsideImage => ({
  ...img,
  origin: img.origin === "dropped" || img.origin === "chosen" ? img.origin : "pasted",
  files: img.files ?? [],
});
/** "" when an image can be searched with, else the reason: no_embedder. */
export const outsideReady = (): Promise<string> => OutsideService.OutsideReady();
/** Holds the picture on the clipboard: no_picture when there is none. */
export const pasteImage = (): Promise<OutsideImage> => OutsideService.PasteImage().then(outsideOf);
/** Asks for an image with the system's dialog; its ID is 0 when cancelled. */
export const chooseImage = (title: string, filter: string): Promise<OutsideImage> =>
  OutsideService.ChooseImage(title, filter).then(outsideOf);
/** Has the worker read the image held: its pictures and its vectors; cannot_read when it cannot. */
export const readOutside = (id: number): Promise<OutsideImage> => OutsideService.ReadOutside(id).then(outsideOf);
/** The best 200 files like the image held, in a scope as find similar's. */
export const findSimilarOutside = (q: { id: number; scope: SimilarScope; dir: number }): Stoppable<Similar> =>
  OutsideService.FindSimilarOutside({ id: q.id, scope: q.scope, dir: q.dir, limit: 0 }).then(similarOf);
/** Writes the one image held into a folder the owner picks, a pasted one as name.png; an empty path when cancelled. */
export const saveOutside = (id: number, title: string, name: string): Promise<OutsideSaved> =>
  OutsideService.SaveOutside(id, title, name);
/** Lets the image go: its tab was closed. */
export const forgetOutside = (id: number): Promise<void> => OutsideService.ForgetOutside(id);
/** Calls back on every drop on the search field (similar.outside). */
export const onOutsideDropped = (fn: (d: OutsideDrop) => void): (() => void) =>
  on(SimilarOutsideEvent, (d) => fn({ image: outsideOf(d.image), reason: d.reason, values: cleanValues(d.values) }));
/** A small picture of the image held, the nth of those not in the library. */
export const outsidePictureUrl = (id: number, n: number): string => `/outside/${id}/${n}`;
const cleanValues = (values: { [_ in string]?: string } | null): Record<string, string> => {
  const out: Record<string, string> = {};
  for (const [k, v] of Object.entries(values ?? {})) if (v !== undefined) out[k] = v;
  return out;
};
