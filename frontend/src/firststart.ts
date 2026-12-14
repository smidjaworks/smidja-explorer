// The first start (board 177): while the boot said no library folder was
// marked and there still is none, the folder view shows a card in place of
// the banner over a folder outside the library. It goes with the first
// library folder; while NSFW files are hidden the only one may be, so it
// does not come back for that.

import { samePath } from "./folderpath";
import * as boot from "./boot";
import * as nsfw from "./nsfwshown";
import * as s from "./state";

/** The card is shown: the first start, and no library folder yet. */
export const shown = (): boolean =>
  boot.info.value?.firstRun === true && (boot.places.value?.library ?? []).length === 0 && nsfw.shown();

/** The open folder is the start folder (Pictures): the card names it. */
export function startName(): string | undefined {
  const here = s.location.value?.dir;
  const start = boot.startDir();
  return here && start && samePath(here.path, start.path) ? here.name : undefined;
}
