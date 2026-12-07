// Go's events that several parts follow, listened to once: each is handed
// to the parts that registered its topic with live.ts, in the list's order.
// No other module subscribes to them (live.test.ts).

import * as api from "./api";
import { tell } from "./live";

/** Listens to thumbs.ready, tags.changed, counts.changed and sources.changed for every part. */
export function listenToTopics(): void {
  api.onThumbsReady((files, all) => tell("onThumbs", files, all));
  api.onTagsChanged((files, all) => tell("onTags", files, all));
  api.onCountsChanged((change) => tell("onCounts", change));
  api.onSourcesChanged(() => tell("onSources"));
}
