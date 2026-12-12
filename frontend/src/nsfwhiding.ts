// Showing files marked NSFW or hiding them (ADR 0079, board 233): the one
// switch, turned by View options, Settings, Ctrl Shift H, the status bar's
// part and the line of an empty view. Go lists nothing hidden, so after a
// change everything is read again; before that, hiding takes what is marked
// off the screen at once. nsfw.ts marks the files and folders.

import { signal } from "@preact/signals";
import * as api from "./api";
import * as boot from "./boot";
import * as library from "./library";
import { live, readAllAgain, tell } from "./live";
import { shown } from "./nsfwshown";
import * as pins from "./pins";
import * as problem from "./problem";
import * as rows from "./rows";
import { updateSettings } from "./settings";
import * as s from "./state";
import * as tabs from "./tabs";
import { UNDER_GAP, type Point } from "./ui/place";
import * as viewer from "./viewer";

/** Where the small window over the status bar's part is open (board 233, 2); null while closed. */
export const about = signal<Point | null>(null);

/** The part was pressed: its window opens over it, or closes. */
export function toggleAbout(button: HTMLElement): void {
  const r = button.getBoundingClientRect();
  about.value = about.value === null ? { x: r.left, y: r.top - UNDER_GAP } : null;
}

export const closeAbout = (): void => void (about.value = null);

let turning = false; // the switch is being turned here, which reads everything again itself

/** Everything marked goes from the screen now: an open viewer on one closes to the grid, and the lists let them go. */
function leaveAtOnce(): void {
  const id = viewer.file();
  if (id !== undefined && (viewer.row(id)?.nsfw ?? "") !== "") viewer.close();
  tell("onHiding", (r) => r.nsfw !== "", true);
}

/** Everything the window lists is read again: the tabs go to folders that are shown first, or back to those they left. */
async function readEverything(): Promise<void> {
  await problem.attempt(async () => {
    await tabs.followMarks();
    readAllAgain();
    tell("onNsfw");
    await Promise.all([boot.reloadRoots(), library.load()]);
  });
}

/** Turns the switch; it shows the new state once Go has it. */
export async function setShown(on: boolean): Promise<void> {
  about.value = null;
  if (on === shown() || turning) return;
  turning = true;
  if (!on) leaveAtOnce();
  try {
    await updateSettings({ showNsfw: on });
    await readEverything();
  } finally {
    turning = false;
  }
}

/** Ctrl Shift H and View options' line. */
export const toggle = (): void => void setShown(!shown());

/** "Show NSFW files" in a toast or the small window, and "Show them" in an empty view. */
export const show = (): void => void setShown(true);

/** The marks changed. Hidden, every list may hold others now; shown, only how the files and folders are drawn. */
function changed(): void {
  if (turning) return;
  if (!shown()) {
    void readEverything();
    return;
  }
  rows.rereadAll();
  s.reloadShown();
  void pins.load();
  void boot.reloadRoots().catch(problem.complain);
  viewer.tagsChanged([], true);
  tell("onMarked");
}

// Kept up to date with Go (live.ts).
live("nsfwhiding", { listen: () => void api.onNsfwChanged(changed) });
