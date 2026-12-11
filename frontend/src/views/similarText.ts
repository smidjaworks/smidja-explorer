// The words of find similar (board 25) and the look-alike groups (board
// 11): a search's title and the line under it, the scope's name, and the
// likeness as the list and the toast say it. Go sends numbers and codes;
// every sentence is in the catalogue.

import type { OutsideImage, SimilarBy, SimilarScope } from "../api";
import type { Block } from "../findsimilar";
import { formatNumber, formatPercent, formatTime, t } from "../i18n";
import type { SimilarSearch } from "../similar";

/** Why Find similar cannot run by content, in a sentence; the card's reason is the one a search with an outside image gives too. */
export function offText(block: Block): string {
  if (block === "noCard") return t("similar.off.noCard");
  return t(block === "noModel" ? "similar.off.noModel" : "similar.off.notRead");
}

/** Why an image from outside cannot be searched with (board 72): the card's reason in Find similar's words, or the model the board names. */
export function outsideOffText(block: "noCard" | "noModel"): string {
  return block === "noCard" ? offText("noCard") : t("outside.noModel");
}

/** Why Find similar cannot run by content, in the few words of Alike by's greyed Content (board 221). */
export function offHint(block: Block): string {
  if (block === "noCard") return t("similar.off.hint.noCard");
  return t(block === "noModel" ? "similar.off.hint.noModel" : "similar.off.hint.notRead");
}

/** "Similar to a.jpg", "Like these 6 files", or "Look-alike group of 214 files": the tab's label and the heading. */
export function similarTitle(search: SimilarSearch): string {
  if (search.palette) return t("palette.tab", { name: search.name });
  if (search.face) return t("similar.face.title");
  if (search.saved) return t("similar.tab.one", { name: search.saved.name });
  if (search.outside) return outsideTitle(search.outside);
  if (search.view) return search.view.title;
  if (search.group) return t("similar.tab.group", { count: search.files.length });
  if (search.files.length === 1) return t("similar.tab.one", { name: search.name });
  return t("similar.tab.many", { count: search.files.length });
}

/** The line under the heading: what the order is. */
export function similarBody(search: SimilarSearch): string {
  if (search.palette) return t("palette.body");
  if (search.face) return t("similar.face.body", { name: search.name });
  if (search.saved) return t("similar.body.one");
  if (search.view) return search.view.body;
  if (search.group) return t("similar.body.group");
  if (search.by === "layout")
    return t(search.files.length === 1 ? "similar.layout.body.one" : "similar.layout.body.many");
  return t(search.files.length === 1 ? "similar.body.one" : "similar.body.many");
}

/** "Similar to a pasted image", "Similar to sketch.png" or "Like these 3 images" (board 72). */
export function outsideTitle(img: OutsideImage): string {
  if (img.count > 1) return t("outside.tab.many", { count: img.count });
  if (img.origin === "pasted") return t("outside.tab.pasted");
  return t("similar.tab.one", { name: img.name });
}

/** The line under an outside image's heading: where it came from, its size once read, and that it is not in the library. */
export function outsideBody(img: OutsideImage): string {
  if (img.count > 1) return t("outside.body.many", { count: img.outside });
  if (img.origin === "dropped") return t("outside.body.dropped", { folder: img.from });
  if (img.origin === "chosen") return t("outside.body.chosen", { folder: img.from });
  const time = formatTime(img.atMs);
  if (img.width === 0) return t("outside.body.pasted", { time });
  return t("outside.body.pastedSize", { width: formatNumber(img.width), height: formatNumber(img.height), time });
}

/** A scope as the picker names it: the whole library, the folder, or it and below it. */
export function scopeName(scope: SimilarScope, dirName: string): string {
  if (scope === "folder") return t("similar.scope.folder", { name: dirName });
  if (scope === "below") return t("similar.scope.below", { name: dirName });
  return t("similar.scope.library");
}

/** "{read} of {count} images here are read…": the banner while some of the scope is not read yet. */
export const partlyText = (read: number, inScope: number, by?: SimilarBy): string =>
  t(by === "layout" ? "similar.layout.partly" : "similar.partly", { read: formatNumber(read), count: inScope });

/** A likeness from 0 to 1 as a percentage, such as 88 %. */
export const alikeText = (share: number): string => formatPercent(Math.max(0, share));
