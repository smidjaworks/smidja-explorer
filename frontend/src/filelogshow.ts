// Where the chosen entry of the File log leads for a change made outside
// the app (board 155): the file in the browser, selected, or, for a file
// gone, the folder it was in with its missing files shown (board 18).

import * as api from "./api";
import * as missing from "./missing";
import { say } from "./notice";
import * as problem from "./problem";
import { lastPart } from "./folderpath";
import { showInFolder } from "./queuefiles";
import * as tabs from "./tabs";

/** The folder a path is in. */
const folderOf = (p: string): string => p.slice(0, Math.max(0, Math.max(p.lastIndexOf("\\"), p.lastIndexOf("/"))));

/** Where an entry's file is now: where a move put it, else its path. */
const pathOf = (e: api.FileLogEntry): string => (e.to !== "" ? e.to : e.path);

/** Show in the browser: the file's folder in a new tab with the file selected; the toast says when it is no longer there. */
export async function showInBrowser(e: api.FileLogEntry): Promise<void> {
  await problem.attempt(async () => {
    const id = await api.fileLogEntryFile(e.seq);
    if (id === 0) {
      say({ kind: "notThere", count: 1 });
      return;
    }
    await showInFolder(folderOf(pathOf(e)), [id]);
  });
}

/** Show in Missing files: the folder the file was in, in a new tab, with its missing files over it. */
export async function showMissing(e: api.FileLogEntry): Promise<void> {
  const dir = folderOf(pathOf(e));
  if (dir === "") return;
  await problem.attempt(async () => {
    await tabs.openFolder(dir, lastPart(dir));
    missing.show();
  });
}
