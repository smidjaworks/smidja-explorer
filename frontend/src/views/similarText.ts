// The words of find similar (board 25) and the look-alike groups (board
// 11): a search's title and the line under it, the scope's name, and the
// likeness as the list and the toast say it. Go sends numbers and codes;
// every sentence is in the catalogue.

import type { SimilarScope } from "../api";
import { formatNumber, formatPercent, t } from "../i18n";
import type { SimilarSearch } from "../similar";

/** "Similar to a.jpg", "Like these 6 files", or "Look-alike group of 214 files": the tab's label and the heading. */
export function similarTitle(search: SimilarSearch): string {
  if (search.view) return search.view.title;
  if (search.group) return t("similar.tab.group", { count: search.files.length });
  if (search.files.length === 1) return t("similar.tab.one", { name: search.name });
  return t("similar.tab.many", { count: search.files.length });
}

/** The line under the heading: what the order is. */
export function similarBody(search: SimilarSearch): string {
  if (search.view) return search.view.body;
  if (search.group) return t("similar.body.group");
  return t(search.files.length === 1 ? "similar.body.one" : "similar.body.many");
}

/** A scope as the picker names it: the whole library, the folder, or it and below it. */
export function scopeName(scope: SimilarScope, dirName: string): string {
  if (scope === "folder") return t("similar.scope.folder", { name: dirName });
  if (scope === "below") return t("similar.scope.below", { name: dirName });
  return t("similar.scope.library");
}

/** "{read} of {count} images here are read…": the banner while some of the scope is not read yet. */
export const partlyText = (read: number, inScope: number): string =>
  t("similar.partly", { read: formatNumber(read), count: inScope });

/** A likeness from 0 to 1 as a percentage, such as 88 %. */
export const alikeText = (share: number): string => formatPercent(Math.max(0, share));
