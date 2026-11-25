// The entry of the UI: the window, and what starts its state.

import * as datafolder from "./datafolder";
import * as jobs from "./jobs";
import * as library from "./library";
import * as missing from "./missing";
import * as state from "./state";
import * as tabs from "./tabs";
import * as tagging from "./tagging";
import * as transfers from "./transfers";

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
}
