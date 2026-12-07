// The first lines of every picture's menu (design board 71): Open, Find
// similar ("Find images like these" on several), Like this palette on one
// image (board 80), Show in Explorer, in the same words on every screen; the
// screen's own lines follow after a rule.
// Find similar is disabled with the reason while it cannot run, and left out
// for files that are not images or are gone.

import type * as api from "../api";
import { isCommand, run, type CommandId } from "../commands";
import * as fs from "../findsimilar";
import { t } from "../i18n";
import { paletteOffered } from "../palettelike";
import type { PictureScreen, PictureTarget } from "../picturemenu";
import type { MenuEntry } from "../ui";
import { hintOf } from "../commandtext";
import { tableItem, type LineLook } from "./commandLines";
import { offHint } from "./similarText";

/** What the first lines run: the commands of a picture's menu (commands.ts). */
export type PictureCommand = CommandId<"picture">;

/** Whether a menu's choice is one of the first lines. */
export const isPictureCommand = (value: string): value is PictureCommand => isCommand("picture", value);

/** The keys a screen has for the first lines: a key is written beside a line only where it does that on that screen. */
type PictureKeys = Readonly<Partial<Record<PictureCommand, string | undefined>>>;

/** Each screen's keys for the first lines, from the bindings of its own commands; the import's result has only its Shift+S. */
function keysOn(screen: PictureScreen): PictureKeys {
  if (screen === "similar") {
    return { open: hintOf(screen, "open"), similar: hintOf(screen, "findAgain"), palette: hintOf(screen, "palette") };
  }
  if (screen === "importResult") return { similar: hintOf("picture", "similar") };
  return { open: hintOf(screen, "open"), similar: hintOf(screen, "similar") };
}

/** One of the first lines, with the screen's key for it, or none. */
function firstLine(id: PictureCommand, keys: PictureKeys, look: LineLook = {}): MenuEntry<PictureCommand> {
  return tableItem("picture", id, { hint: keys[id] ?? false, ...look });
}

/** "Like this palette" on one image that is there; none on several, or on a file of another kind (board 80). */
function paletteLine(
  asked: readonly number[],
  rows: readonly api.FileRow[],
  keys: PictureKeys,
): MenuEntry<PictureCommand>[] {
  const row = asked.length === 1 ? rows.find((r) => r.id === asked[0]) : undefined;
  return row && paletteOffered(row) ? [firstLine("palette", keys)] : [];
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
function similarLine(
  asked: readonly number[],
  rows: readonly api.FileRow[],
  keys: PictureKeys,
): MenuEntry<PictureCommand>[] {
  const offer = similarOffer(asked, rows);
  if (!offer) return [];
  if (offer.off !== undefined)
    return [firstLine("similar", keys, { label: offer.label, hint: offer.off, disabled: true })];
  return [firstLine("similar", keys, { label: offer.label })];
}

/**
 * A picture's menu: Open, Find similar, Show in Explorer, then a rule and the
 * screen's own lines, when it has any. files are the files it acts on when
 * the screen may not have all their rows, such as a selection of a whole
 * folder; by default those of the rows. The keys beside the lines are the
 * screen's own for the same.
 */
export function pictureItems<V extends string | number = never>(
  screen: PictureScreen,
  rows: readonly api.FileRow[],
  own: readonly MenuEntry<V>[] = [],
  files: readonly number[] = rows.map((r) => r.id),
): MenuEntry<V | PictureCommand>[] {
  const keys = keysOn(screen);
  const first: MenuEntry<PictureCommand>[] = [
    firstLine("open", keys),
    ...similarLine(files, rows, keys),
    ...paletteLine(files, rows, keys),
    firstLine("reveal", keys),
  ];
  return own.length > 0 ? [...first, "-", ...own] : first;
}

export type { PictureScreen, PictureTarget } from "../picturemenu";

/** Runs one of the first lines on the screen's files. */
export function runPicture(command: PictureCommand, target: PictureTarget): void {
  run("picture", command, target);
}
