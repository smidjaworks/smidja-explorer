// The entry of the UI: the window, and what starts its state.

import * as animations from "./animations";
import * as api from "./api";
import * as batchlist from "./batchlist";
import * as closing from "./closing";
import * as copyup from "./copyup";
import * as collections from "./collections";
import * as datafolder from "./datafolder";
import * as describing from "./describing";
import * as faces from "./faces";
import * as personfaces from "./personfaces";
import * as dv from "./descriptionsview";
import * as suggesting from "./suggesting";
import * as dupes from "./duplicates";
import * as copies from "./copies";
import * as exchange from "./exchange";
import * as filedrag from "./filedrag";
import * as filelog from "./filelog";
import * as filemodels from "./filemodels";
import * as findsimilar from "./findsimilar";
import * as folderimport from "./folderimport";
import * as filesource from "./filesource";
import * as integrity from "./integrity";
import * as jobs from "./jobs";
import * as queuelines from "./queuelines";
import * as library from "./library";
import * as lookalikes from "./lookalikes";
import * as seqlist from "./seqlist";
import * as outside from "./outside";
import * as medium from "./medium";
import * as metadata from "./metadata";
import * as missing from "./missing";
import * as modelwork from "./modelwork";
import * as photorules from "./photorules";
import * as tagscoring from "./tagscoring";
import * as models from "./models";
import * as pins from "./pins";
import * as review from "./review";
import * as savedviews from "./savedviews";
import * as palettes from "./palettes";
import * as searching from "./searching";
import * as sequences from "./sequences";
import * as sources from "./sources";
import * as state from "./state";
import * as suggestions from "./suggestions";
import * as tabs from "./tabs";
import * as tagging from "./tagging";
import * as tagman from "./tagmanager";
import * as tiles from "./tilesize";
import * as transfers from "./transfers";
import * as undo from "./undo";
import * as updates from "./updates";
import * as viewer from "./viewer";

export { App } from "./views/App";

/** Starts the state of the screens with the tabs of the last run, the size of the tiles, the listening to the library's walks, the missing files and the background work, the tags, how a move of the data folder went, and the tray's text and questions. */
export function start(): void {
  closing.listen(); // before Boot, which hands over what was asked before
  const booted = state.start(tabs.start);
  library.start();
  // Go sends events only once Boot has been called, so what is read with
  // them is read after it: no change falls between the read and the events.
  void booted.then(listenToWork);
  void booted.then(closing.booted);
  void booted.then(metadata.startPanel);
  void booted.then(tiles.startSize);
  void datafolder.announce();
  void integrity.announce();
  void tagging.readVocabulary();
  tagging.start();
  medium.start();
  metadata.start(); // a file with a place is asked again whether it is a photo (board 149)
  listenToChanges();
}

/** Reads the background work, the transfers, the missing files, the count of duplicates, the review counts, the pins, the sites and batches, the search index and the export or import, and listens to their events. */
function listenToWork(): void {
  jobs.start();
  queuelines.start(); // every line of the Queue and the passes that ended (board 6)
  updates.start(); // the app's updates, and how an install went (board 120)
  transfers.listen();
  missing.listen();
  dupes.listen(tabs.duplicatesShown);
  lookalikes.listen();
  filedrag.listen(); // files dragged in from Explorer, which Go takes for the web view (boards 23, 72)
  outside.listen(); // a drop on the search field, and whether an image can be searched with (board 72)
  review.listen();
  pins.start();
  animations.watchMotion(); // the system's reduced motion keeps the tiles still (board 150)
  void sources.load();
  searching.listen();
  palettes.listen(); // the palette job's steps: the viewer's colours and the colour search's banner (boards 78, 79)
  collections.listen();
  savedviews.listen();
  undo.listen();
  exchange.listen();
  filelog.listen();
  copyup.listen();
  folderimport.listen(transfers.wasWatched);
  // Phase 4 (WP11b): the models' backlog, the photo tagger's folder rules, how tags are scored
  modelwork.start();
  personfaces.listen(); // a person tag's face and what waits for it in Review (board 146, section 6)
  faces.listen(); // a picture that waits for the face models is read again as they move on (board 147)
  describing.listen(); // the viewer's description, read again when it is written (board 83)
  dv.listen(tabs.descriptionsShown); // the Descriptions tab, and the count of its row in the sidebar (board 96)
  suggesting.listen(); // the description model's checks: the pill and the toast when they run out (board 91)
  photorules.listen();
  void photorules.load();
  void tagscoring.load();
  models.listen();
  findsimilar.listen();
  sequences.listen(); // the steps on the tiles, the viewer's strip and part (board 117)
  seqlist.listen(tabs.sequencesShown); // the Sequences tab, and the count of its row in the sidebar (board 125)
}

/** Listens to the events that say what changed: stored thumbnails, changed tags, changed sources, and a missed event of any kind. */
export function listenToChanges(): void {
  api.onThumbsReady((files, all) => {
    state.thumbsReady(files, all);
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

/** An event was missed (ADR 0019): everything shown is read again, keeping the place in the open folder. */
export function readShownAgain(): void {
  state.reloadShown();
  state.thumbsReady([], true);
  metadata.thumbsReady([], true);
  void tagging.changedElsewhere([], true);
  viewer.tagsChanged([], true);
  suggestions.tagsChanged([], true);
  filemodels.tagsChanged([], true);
  sequences.changed([], true);
  if (tabs.tagsShown()) void tagman.load();
  if (tabs.duplicatesShown()) void dupes.load();
  dupes.recountSoon();
  review.missed();
  void missing.refresh();
  void pins.load();
  void sources.load();
  filesource.changed();
  void collections.load();
  void savedviews.load();
  void undo.load();
  void modelwork.load();
  void photorules.load();
  void tagscoring.load();
  void models.load();
  findsimilar.forget();
  lookalikes.changed();
  void seqlist.recount();
  if (tabs.sequencesShown()) void seqlist.load();
  if (tabs.batchesShown()) void batchlist.load();
  void updates.read();
  copies.reread();
  exchange.reread();
}
