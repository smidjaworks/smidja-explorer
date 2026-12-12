// What the commands of every tab do (commands.ts, scope "tabs"): the tabs
// themselves, the tools' tabs (board 130), Quit (board 33), and undo and
// redo (board 42), and NSFW files shown or hidden (board 233). Apart from tabs.ts, which the screens load: these reach
// the closing of the app and the undo history too.

import * as closing from "./closing";
import { handle } from "./commands";
import * as hiding from "./nsfwhiding";
import * as tabs from "./tabs";
import * as undo from "./undo";

handle("tabs", {
  "tab.new": () => tabs.newTab(),
  "tab.close": () => tabs.closeActive(),
  "tab.next": () => tabs.step(1),
  "tab.previous": () => tabs.step(-1),
  "tab.settings": () => tabs.openSettings(),
  "tab.descriptions": () => tabs.openDescriptions(),
  "tab.queue": () => tabs.openQueue(),
  "tab.review": () => tabs.openReview(),
  "tab.tags": () => tabs.openTags(),
  "tab.duplicates": () => tabs.openDuplicates(),
  "tab.history": () => tabs.openHistory(),
  "tab.extensions": () => tabs.openExtensions(),
  "nsfw.show": hiding.toggle,
  "app.quit": () => void closing.quit(),
  "edit.undo": { run: () => void undo.undo(), enabled: () => undo.next(undo.history.value, true) !== undefined },
  "edit.redo": { run: () => void undo.redo(), enabled: () => undo.next(undo.history.value, false) !== undefined },
});
