// What Windows is asked to do with a file or a folder: open it with its
// program, show it in Explorer, put paths on the clipboard. A failure shows
// as the window's problem; the promise tells the caller whether it worked.

import * as api from "./api";
import { attempt } from "./problem";

/** Opens a file with the program Windows has for its type. */
export const openFile = (id: number): Promise<boolean> => attempt(() => api.openExternal(id));
/** Shows a file in Explorer, selected in its folder. */
export const revealFile = (id: number): Promise<boolean> => attempt(() => api.reveal(id));
/** Shows a folder in Explorer. */
export const revealDir = (dir: number): Promise<boolean> => attempt(() => api.revealDir(dir));
/** Puts the paths on the clipboard, one per line. */
export const copyPaths = (files: number[], folders: number[]): Promise<boolean> =>
  attempt(() => api.copyPaths(files, folders));
