// What a picture's colours lead to (boards 79, 80): Like this palette on
// one picture, in find similar's tab, from the viewer, every picture's menu
// and Shift+C; a colour of the viewer's Colours searched in a new browser
// tab, or its code copied.

import * as api from "./api";
import * as colours from "./colours";
import { say } from "./notice";
import { colourTerm } from "./searchterms";
import * as s from "./state";
import { openPalette, openSearchIn } from "./tabs";

/** Whether Like this palette is offered on a file: an image that is there. */
export const paletteOffered = (row: api.FileRow): boolean => row.kind === "image" && !row.missing;

/** The folder a file is in; none when it cannot be read, which leaves the whole library as the scope. */
async function folderOf(file: number): Promise<api.SimilarFolder> {
  try {
    return await api.similarFolder(file);
  } catch {
    return { dir: 0, name: "" };
  }
}

/** Like this palette on the first of the rows that is an image, in a new tab after the active one (board 80); the folder given is the scope's, else the picture's own. */
export async function likePaletteOf(rows: readonly api.FileRow[], folder?: api.SimilarFolder): Promise<void> {
  const row = rows.find(paletteOffered);
  if (!row) return;
  const dir = folder ?? (await folderOf(row.id));
  openPalette({ files: [row.id], name: row.name, dir: dir.dir, dirName: dir.name, rows: [row] });
}

/** The folder of a path: "D:\Refs" of "D:\Refs\a.jpg", "D:\" of a file at the top of a drive; "" for none. */
export function folderPath(path: string): string {
  const cut = path.lastIndexOf("\\");
  if (cut < 0) return "";
  return cut === 2 ? path.slice(0, 3) : path.slice(0, cut);
}

/** A colour of a picture searched (board 79): a new browser tab in the picture's folder, the whole library searched by the colour, best match first. */
export async function searchColourFrom(file: number, hex: string): Promise<void> {
  let path = "";
  if (!(await s.attempt(async () => (path = (await api.detail(file)).path)))) return;
  const dir = folderPath(path);
  if (dir === "") return;
  void colours.remember(hex);
  await openSearchIn(dir, (f) => ({ ...f, text: "", terms: [colourTerm(hex)], scope: "library", bestMatch: true }));
}

/** A colour's code on the clipboard, and a toast that says so. */
export async function copyColour(hex: string): Promise<void> {
  if (await s.attempt(() => api.copyText(hex))) say({ kind: "colourCopied", hex });
}
