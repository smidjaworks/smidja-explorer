// What a picture's colours lead to (boards 79, 80): Like this palette on
// one picture, in find similar's tab, from the viewer, every picture's menu
// and Shift+C; a colour of the viewer's Colours searched in a new browser
// tab, or its code copied.

import * as api from "./api";
import * as colours from "./colours";
import { folderPathOf, similarFolderOf } from "./filefolder";
import { offered } from "./findsimilar";
import { say } from "./notice";
import { colourTerm } from "./searchterms";
import * as problem from "./problem";
import { openPalette, openSearchIn } from "./tabs";

/** Like this palette on the first of the rows that is an image, in a new tab after the active one (board 80); the folder given is the scope's, else the picture's own. */
export async function likePaletteOf(rows: readonly api.FileRow[], folder?: api.SimilarFolder): Promise<void> {
  const row = rows.find(offered);
  if (!row) return;
  const dir = folder ?? (await similarFolderOf(row.id));
  openPalette({ files: [row.id], name: row.name, dir: dir.dir, dirName: dir.name, rows: [row] });
}

/** A colour of a picture searched (board 79): a new browser tab in the picture's folder, the whole library searched by the colour, best match first. */
export async function searchColourFrom(file: number, hex: string): Promise<void> {
  const dir = await folderPathOf(file);
  if (dir === "") return;
  void colours.remember(hex);
  await openSearchIn(dir, (f) => ({ ...f, text: "", terms: [colourTerm(hex)], scope: "library", bestMatch: true }));
}

/** A colour's code on the clipboard, and a toast that says so. */
export async function copyColour(hex: string): Promise<void> {
  if (await problem.attempt(() => api.copyText(hex))) say({ kind: "colourCopied", hex });
}
