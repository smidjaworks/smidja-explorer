// The menu of a picture on a screen that had none of its own (design board
// 71): Review, Duplicates, Find images for a tag and the import result. It
// starts with the three lines every picture's menu starts with; a screen's
// own lines follow after a rule. One menu is open at a time, at the pointer.

import { signal } from "@preact/signals";
import type { FileRow, SimilarFolder } from "./api";
import { handle } from "./commands";
import { findSimilarOf } from "./findsimilar";
import { likePaletteOf } from "./palettelike";
import * as shellcalls from "./shellcalls";
import type { MenuEntry, Point } from "./ui";

/** An open picture menu: where, on which files, how the screen opens its file, and the screen's own lines. */
/** The screen a picture's menu is on, by the scope of its keys (commands.ts); the import's result is no scope, and has only Shift+S of its own. */
export type PictureScreen = "similar" | "lookalikes" | "review" | "dupes" | "tagMatch" | "importResult";

export interface PictureMenuOpen {
  at: Point;
  /** The screen it is opened on: the keys beside its first lines are that screen's. */
  screen: PictureScreen;
  rows: readonly FileRow[];
  open: () => void;
  /** The folder of the scope of its Find similar; none for the one the file is in. */
  folder?: SimilarFolder | undefined;
  /** The screen's own lines, after the rule; none for just the three. */
  own?: readonly MenuEntry<string>[];
  /** Runs one of the screen's own lines. */
  onOwn?: (value: string) => void;
  /** Called before Find similar opens its tab: the dialog it was asked from closes. */
  leave?: (() => void) | undefined;
  /** Drawn inside a dialog, which lies over everything else: the dialog draws it. */
  inDialog?: boolean;
}

/** The picture menu that is open; null while none is. */
export const shown = signal<PictureMenuOpen | null>(null);

/** Opens the menu of the files, at the pointer, in place of one that is open. */
export function showMenu(menu: PictureMenuOpen): void {
  if (menu.rows.length > 0) shown.value = menu;
}

/** Closes the menu. */
export function closeMenu(): void {
  shown.value = null;
}

/** What a screen gives the first lines of a picture's menu: its files, how it opens its file, and the folder of the scope when it has one open. */
export interface PictureTarget {
  rows: readonly FileRow[];
  open: () => void;
  folder?: SimilarFolder | undefined;
  /** Called before Find similar opens its tab: a dialog it was asked from closes. */
  leave?: (() => void) | undefined;
}

handle("picture", {
  open: ({ open }) => open(),
  similar: ({ rows, folder, leave }) => {
    leave?.();
    void findSimilarOf(rows, folder);
  },
  palette: ({ rows, folder, leave }) => {
    leave?.();
    void likePaletteOf(rows, folder);
  },
  reveal: ({ rows }) => {
    const first = rows[0];
    if (first) void shellcalls.revealFile(first.id);
  },
});
