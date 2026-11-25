// The entry of the UI: the window, and what starts its state.

import * as api from "./api";
import * as datafolder from "./datafolder";
import * as jobs from "./jobs";
import * as library from "./library";
import * as missing from "./missing";
import * as state from "./state";
import * as tabs from "./tabs";
import * as tagging from "./tagging";
import * as transfers from "./transfers";
import * as viewer from "./viewer";

export { App } from "./views/App";

/** Starts the state of the screens with the tabs of the last run, the listening to the library's walks, the missing files and the background work, the tags, and how a move of the data folder went. */
export function start(): void {
  state.start(tabs.start);
  library.start();
  jobs.start();
  transfers.listen();
  missing.listen();
  void datafolder.announce();
  void tagging.readVocabulary();
  tagging.start();
  listenToChanges();
}

/** Listens to the events that say what changed: stored thumbnails, changed tags, and a missed event of either kind. */
export function listenToChanges(): void {
  api.onThumbsReady(state.thumbsReady);
  api.onTagsChanged((files, all) => {
    void tagging.changedElsewhere(files, all);
    viewer.tagsChanged(files, all);
  });
  api.onMissedEvent(readShownAgain);
}

/** An event was missed (ADR 0019): everything shown is read again, keeping the place in the open folder. */
export function readShownAgain(): void {
  state.reloadShown();
  state.thumbsReady([], true);
  void tagging.changedElsewhere([], true);
  viewer.tagsChanged([], true);
  void missing.refresh();
}
