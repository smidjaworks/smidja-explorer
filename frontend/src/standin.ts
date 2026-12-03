// What the screens say of a picture shown in place of a file the worker
// does not decode (design board 81, ADR 0056): the File part's row Shown,
// the folded summary's last word, the note on a small preview, the kind
// and the tile's tooltip. Said once, in the panel; never on the stage.

import type * as api from "./api";
import { formatNumber, t, textFor } from "./i18n";

/** What the viewer is told of the picture it shows: a source code, empty for a file the worker read, and its size. */
export type StandIn = api.FileDetail["standIn"];

/** A preview shorter than this on its long side is small: the PSD thumbnail at 160, older raws at 256 to 570. */
export const SMALL_SIDE = 512;

/** Whether the picture shown stands in for the file. */
export const isStandIn = (s: StandIn | undefined): s is StandIn => s !== undefined && s.source !== "";

/** Whether a stand-in is small: under 512 pixels on its long side. */
export const isSmall = (s: StandIn): boolean => Math.max(s.width, s.height) < SMALL_SIDE;

const size = (s: StandIn): { width: string; height: string } => ({
  width: formatNumber(s.width),
  height: formatNumber(s.height),
});

/** The row Shown: the source in its own words, and the preview's size. */
export const shownText = (s: StandIn): string =>
  textFor(`standin.shown.${s.source}`, size(s)) ?? t("standin.shown.other", size(s));

/** The last word of the folded File part: "preview", or "small preview". */
export const summaryWord = (s: StandIn): string => t(isSmall(s) ? "standin.summary.small" : "standin.summary");

/** Why a small preview is small and what helps, in the source's words. */
export function smallText(s: StandIn): string {
  const side = { size: formatNumber(Math.max(s.width, s.height)) };
  return textFor(`standin.small.${s.source}`, side) ?? t("standin.small.other", side);
}
