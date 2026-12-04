// The first lines of every picture's menu (design board 71): Open, Find
// similar ("Find images like these" on several), Like this palette on one
// image (board 80), Show in Explorer, in the same words on every screen; the
// screen's own lines follow after a rule.
// Find similar is disabled with the reason while it cannot run, and left out
// for files that are not images or are gone.

import * as api from "../api";
import * as fs from "../findsimilar";
import { t } from "../i18n";
import { likePaletteOf, paletteOffered } from "../palettelike";
import * as s from "../state";
import type { MenuEntry } from "../ui";
import { offHint } from "./similarText";

/** What the first lines run. */
export type PictureCommand = "open" | "similar" | "palette" | "reveal";

/** Whether a menu's choice is one of the first lines. */
export const isPictureCommand = (value: string): value is PictureCommand =>
  value === "open" || value === "similar" || value === "palette" || value === "reveal";

/** "Like this palette" on one image that is there; none on several, or on a file of another kind (board 80). */
function paletteLine(asked: readonly number[], rows: readonly api.FileRow[]): MenuEntry<PictureCommand>[] {
  const row = asked.length === 1 ? rows.find((r) => r.id === asked[0]) : undefined;
  if (!row || !paletteOffered(row)) return [];
  return [{ value: "palette", label: t("action.likePalette"), hint: t("key.palette") }];
}

/** Find similar as the menu and the selection bar offer it: its label by the images among the files, and why it cannot run (the reason) while it cannot. */
export interface SimilarOffer {
  label: string;
  /** Why it cannot run now; undefined while it can. */
  off: string | undefined;
}

/** "Find similar" on one image, "Find images like these" on several; with the reason while it cannot run; null for files that are not images. */
export function similarOffer(asked: readonly number[], rows: readonly api.FileRow[]): SimilarOffer | null {
  const files = fs.findable(asked, rows);
  if (files.length === 0) return null;
  const block = fs.blockOf(files);
  return {
    label: t(files.length > 1 ? "action.findLikeThese" : "action.findSimilar"),
    off: block ? offHint(block) : undefined,
  };
}

/** Find similar as a line of the menu: disabled with the reason as its hint while it cannot run; none for files that are not images. */
function similarLine(asked: readonly number[], rows: readonly api.FileRow[]): MenuEntry<PictureCommand>[] {
  const offer = similarOffer(asked, rows);
  if (!offer) return [];
  if (offer.off !== undefined) return [{ value: "similar", label: offer.label, hint: offer.off, disabled: true }];
  return [{ value: "similar", label: offer.label, hint: t("key.similar") }];
}

/**
 * A picture's menu: Open, Find similar, Show in Explorer, then a rule and the
 * screen's own lines, when it has any. files are the files it acts on when
 * the screen may not have all their rows, such as a selection of a whole
 * folder; by default those of the rows.
 */
export function pictureItems<V extends string | number = never>(
  rows: readonly api.FileRow[],
  own: readonly MenuEntry<V>[] = [],
  files: readonly number[] = rows.map((r) => r.id),
): MenuEntry<V | PictureCommand>[] {
  const first: MenuEntry<PictureCommand>[] = [
    { value: "open", label: t("action.open"), hint: t("key.open") },
    ...similarLine(files, rows),
    ...paletteLine(files, rows),
    { value: "reveal", label: t("action.reveal") },
  ];
  return own.length > 0 ? [...first, "-", ...own] : first;
}

/** What a screen gives the first lines: how it opens its file, and the folder of the scope when it has one open. */
export interface PictureTarget {
  rows: readonly api.FileRow[];
  open: () => void;
  folder?: api.SimilarFolder | undefined;
  /** Called before Find similar opens its tab: a dialog it was asked from closes. */
  leave?: (() => void) | undefined;
}

/** Runs one of the first lines on the screen's files. */
export function runPicture(command: PictureCommand, { rows, open, folder, leave }: PictureTarget): void {
  if (command === "open") open();
  else if (command === "similar") {
    leave?.();
    void fs.findSimilarOf(rows, folder);
  } else if (command === "palette") {
    leave?.();
    void likePaletteOf(rows, folder);
  } else {
    const first = rows[0];
    if (first) void s.revealFile(first.id);
  }
}
