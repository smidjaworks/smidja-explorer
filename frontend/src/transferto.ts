// Copy to… and Move to… of the selection bar (board 169): the system's
// folder dialog asks where, then the copy or move runs as a drop on that
// folder would, through the one transfer (board 23).

import * as api from "./api";
import { t } from "./i18n";
import * as problem from "./problem";
import { start, type Items } from "./transfers";

/** Asks for a folder and copies or moves the items into it; nothing when the dialog is closed. */
export async function transferTo(op: "copy" | "move", items: Items): Promise<void> {
  try {
    const path = await api.pickFolder(t(op === "copy" ? "selection.copyTo.title" : "selection.moveTo.title"));
    if (path === "") return;
    await start(op, items, await api.dirAt(path));
  } catch (err) {
    problem.complain(err);
  }
}
