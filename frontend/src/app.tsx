// The entry of the UI: the window, and what starts its state.

import * as api from "./api";
import * as batchlist from "./batchlist";
import * as closing from "./closing";
import * as datafolder from "./datafolder";
import * as dupes from "./duplicates";
import * as filemodels from "./filemodels";
import * as filesource from "./filesource";
import * as integrity from "./integrity";
import * as library from "./library";
import { listenAll, readAllAgain } from "./live";
import "./liveparts";
import * as medium from "./medium";
import * as metadata from "./metadata";
import * as pagedrag from "./pagedrag";
import * as personfaces from "./personfaces";
import * as review from "./review";
import * as rows from "./rows";
import * as savedviews from "./savedviews";
import * as sources from "./sources";
import * as state from "./state";
import * as suggestions from "./suggestions";
import * as tabs from "./tabs";
import "./tabscreens";
import * as tagging from "./tagging";
import * as tagman from "./tagmanager";
import * as tiles from "./tilesize";
import * as viewer from "./viewer";
import { watchScreenRatio } from "./ui/screenRatio";

export { App } from "./views/App";

/**
 * Starts the state of the screens. What must be there before Boot answers is named here, in its order; everything
 * that is kept up to date with Go registers itself (live.ts) and starts once Boot has answered.
 */
export function start(): void {
  closing.listen(); // before Boot, which hands over what was asked before
  pagedrag.install(); // drags inside the page are its own, by the pointer (ADR 0022)
  const booted = state.start(tabs.start); // the tabs of the last run
  library.start(); // the library's walks
  // Go sends events only once Boot has been called, so what is read with
  // them is read after it: no change falls between the read and the events.
  void booted.then(listenAll);
  void booted.then(closing.booted);
  void booted.then(metadata.startPanel);
  void booted.then(tiles.startSize);
  watchScreenRatio(); // the grids and the viewer follow the window to a monitor of another scaling (board 136)
  void datafolder.announce(); // how a move of the data folder went
  void integrity.announce();
  void tagging.readVocabulary();
  tagging.start();
  medium.start();
  metadata.start(); // a file with a place is asked again whether it is a photo (board 149)
  listenToChanges();
}

/** Listens to the events that say what changed: stored thumbnails, changed tags, changed sources, and a missed event of any kind. */
export function listenToChanges(): void {
  api.onThumbsReady((files, all) => {
    rows.thumbsReady(files, all);
    metadata.thumbsReady(files, all);
  });
  api.onTagsChanged((files, all) => {
    void tagging.changedElsewhere(files, all);
    viewer.tagsChanged(files, all);
    suggestions.tagsChanged(files, all);
    filemodels.tagsChanged(files, all);
    personfaces.tagsChanged();
    if (all && tabs.tagsShown()) void tagman.load(); // its uses follow counts.changed
    if (tabs.duplicatesShown() && dupes.shows(files, all)) void dupes.load();
    review.tagsChanged(files, all);
    savedviews.tagsChanged();
  });
  api.onCountsChanged(countsChanged);
  api.onSourcesChanged(() => {
    void sources.changed();
    filesource.changed();
    if (tabs.batchesShown()) void batchlist.load();
  });
  api.onMissedEvent(readShownAgain);
}

/** Go's counts changed (counts.changed, ADR 0051): the review counts move the viewer's suggestions, the sites come with their values, and the tag list's uses, Tags in this view and the tag manager are read again, which returns what Go holds at once. */
function countsChanged(change: api.CountsChange): void {
  if (change.review) suggestions.countsChanged();
  if (change.sites) sources.sitesCame(change.sites);
  if (change.tagUses) void tagging.readVocabulary();
  if (change.inView) void tagging.readInView();
  if ((change.tagUses || change.suggested) && tabs.tagsShown()) void tagman.load();
}

/** An event was missed (ADR 0019): everything shown is read again, keeping the place in the open folder. Each module says how for itself (live.ts). */
export const readShownAgain = readAllAgain;
