// What the screens say of a picture shown in place of a file the worker
// does not decode (design board 81, ADR 0056): the File part's row Shown,
// the folded summary's last word, the note on a small preview, the kind
// and the tile's tooltip. Said once, in the panel; never on the stage.

import * as api from "./api";
import { formatNumber, t, textFor } from "./i18n";

/** What the viewer is told of the picture it shows: a source code, empty for a file the worker read, and its size. */
export type StandIn = api.FileDetail["standIn"];

/** Whether a file of a format read through its embedded preview turned out to carry none (board 81, rule 6), or the extension that draws its format has no picture of it, yet or at all (board 249). */
export const hasNoPreview = (r: Pick<api.FileRow, "thumbFailed" | "undrawn">): boolean =>
  r.undrawn !== "" || r.thumbFailed === api.THUMB_NO_PREVIEW;

/** Why the extension that draws a file's format has no picture of it (api.UndrawnWaiting, ...). */
export type Undrawn = "waiting" | "none" | "unreadable";

/** The row's reason; undefined for a file with its picture, or of a format no extension draws. */
export const undrawnOf = (r: Pick<api.FileRow, "undrawn">): Undrawn | undefined =>
  (["waiting", "none", "unreadable"] as const).find((u) => u === r.undrawn);

/** Why a file has no embedded preview, in its format's words, by the adapter Go named (StandIn.adapter). */
export const noPreviewText = (adapter: string): string => textFor(`standin.none.${adapter}`) ?? t("standin.none.other");

/** A preview shorter than this on its long side is small: the PSD thumbnail at 160, older raws at 256 to 570. */
export const SMALL_SIDE = 512;

/** Whether the picture shown stands in for the file. */
export const isStandIn = (s: StandIn | undefined): s is StandIn => s !== undefined && s.source !== "";

/** The size the picture loaded with, when that is the file's own: a stand-in's is the preview's, never told as the original's (board 81, rule 4). */
export const loadedSize = <T>(r: Pick<api.FileRow, "standIn">, loaded: T): T | undefined =>
  r.standIn === "" ? loaded : undefined;

/** Whether a stand-in is small: under 512 pixels on its long side. */
export const isSmall = (s: StandIn): boolean => Math.max(s.width, s.height) < SMALL_SIDE;

const size = (s: StandIn): { width: string; height: string } => ({
  width: formatNumber(s.width),
  height: formatNumber(s.height),
});

/** The source of a picture an extension made. */
export const BY_EXTENSION = "extension";

/** The row Shown: the source in its own words, with `maker`, the extension's name, for one's picture, and the preview's size. */
export const shownText = (s: StandIn, maker: string): string =>
  s.source === BY_EXTENSION
    ? t("standin.shown.extension", { name: maker, ...size(s) })
    : (textFor(`standin.shown.${s.source}`, size(s)) ?? t("standin.shown.other", size(s)));

/** The last word of the folded File part: "preview", or "small preview". */
export const summaryWord = (s: StandIn): string => t(isSmall(s) ? "standin.summary.small" : "standin.summary");

/** Why a small preview is small and what helps, in the source's words. */
export function smallText(s: StandIn): string {
  const side = { size: formatNumber(Math.max(s.width, s.height)) };
  return textFor(`standin.small.${s.source}`, side) ?? t("standin.small.other", side);
}
