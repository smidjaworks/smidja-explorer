// The entry of the UI: the window, and what starts its state.

import * as api from "./api";
import * as closing from "./closing";
import { bootAll, listenAll, readAllAgain, startEarly } from "./live";
import { listenToTopics } from "./liveevents";
import "./liveparts";
import * as pagedrag from "./pagedrag";
import * as state from "./state";
import * as tabs from "./tabs";
import "./tabscreens";

export { App } from "./views/App";

/**
 * Starts the state of the screens. What must be there before Boot answers is named here, in its order; everything
 * that is kept up to date with Go registers itself (live.ts): what it starts before Boot, then, once Boot has
 * answered, how it listens and what it takes from Boot.
 */
export function start(): void {
  closing.listen(); // before Boot, which hands over what was asked before
  pagedrag.install(); // drags inside the page are its own, by the pointer (ADR 0022)
  const booted = state.start(tabs.start); // the tabs of the last run
  startEarly(); // the library's walks, the announcements, the vocabulary and the effects
  // Go sends events only once Boot has been called, so what is read with
  // them is read after it: no change falls between the read and the events.
  void booted.then((boot) => {
    listenAll();
    closing.booted(boot);
    bootAll(boot);
  });
  listenToChanges();
}

/** Listens to the events that say what changed (each told to the parts that follow it, live.ts), and to a missed event of any kind. */
export function listenToChanges(): void {
  listenToTopics();
  api.onMissedEvent(readShownAgain);
}

/** An event was missed (ADR 0019): everything shown is read again, keeping the place in the open folder. Each module says how for itself (live.ts). */
export const readShownAgain = readAllAgain;
