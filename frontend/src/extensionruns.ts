// Running an extension's command (step 3.1, board 195): a line of
// "Extensions ›" starts it on the files picked or the folder the menu is
// on; it goes on in the background, on the Queue, where Cancel stops it.
// When it ends, the toast says how (board 195, 5, 6 and 9), and what the
// tool's last answer asked to open is opened.

import * as api from "./api";
import * as ext from "./extensioncommands";
import { ownText } from "./extensionlist";
import { live } from "./live";
import { say } from "./notice";
import * as problem from "./problem";
import * as searchfield from "./searchfield";
import * as viewer from "./viewer";

/** What a command runs on: the files picked, or the folder a menu is on. */
export interface RunOn {
  files?: readonly number[];
  folder?: number;
  search?: string;
}

/** Runs the command a line of "Extensions ›" names; a refusal shows as the window's problem. */
export async function runPick(pick: ext.ExtensionPick, on: RunOn): Promise<void> {
  const c = ext.pickedCommand(pick);
  if (!c) return;
  await problem.attempt(async () => {
    await api.runExtensionCommand({
      extension: c.extension,
      command: c.id,
      files: on.files ?? [],
      folder: on.folder ?? 0,
      search: on.search ?? "",
    });
  });
  void ext.load();
}

/** Cancel on a run's line of the Queue: the run of an extension's command stops. */
export function cancel(extension: string, command: string): void {
  void problem.attempt(() => api.cancelExtensionCommand(extension, command));
}

/** What the tool's last answer asked to open: a search in the tab shown, or a file in the viewer. */
function openAsked(ran: api.ExtensionRan): void {
  if (ran.state !== "done") return;
  if (ran.openSearch !== "") {
    searchfield.typeText(ran.openSearch);
    searchfield.enter();
  } else if (ran.openFile !== 0) viewer.openInItsFolder(ran.openFile);
}

/** A run ended: the commands read again, the toast, what it asked to open. */
function ended(ran: api.ExtensionRan): void {
  const c = ext.find(ext.keyOf(ran.extension, ran.command));
  say({
    kind: "extensionRan",
    ran,
    extension: c ? ownText(c.extensionName) : ran.extension,
    command: c ? ownText(c.label) : ran.command,
  });
  openAsked(ran);
  void ext.load();
}

live("extensionruns", {
  listen: () => {
    api.onExtensionRan(ended);
    void ext.load();
  },
  readAgain: () => void ext.load(),
});
