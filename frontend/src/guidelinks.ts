// Where F1 opens the guide (board 138, D3): the article for the tab, the
// screen or the Settings section in front, named by its stable ID, never by
// its title. Every ID the UI links to is written here, and a test in Go
// (internal/app/feature/guidetab) holds each to an article of the guide in
// both languages.

import * as set from "./settings";
import { activeTab, type GuidePlace, type TabKind } from "./tabs";
import { at as viewerAt } from "./viewer";

/** The guide's first article, and the one F1 opens in the Guide tab itself: how the window, Help and F1 work. */
export const GUIDE_START = "guide.window";
/** What is new in this version: a line of Help. */
export const GUIDE_WHATS_NEW = "guide.whats-new";
/** The keyboard: the foot of the keyboard help. */
export const GUIDE_KEYS = "guide.keyboard";
/** The first start: Read Getting started. */
export const GUIDE_FIRST = "guide.first-start";

/** The article of each kind of tab. */
const BY_TAB: Readonly<Record<TabKind, string>> = {
  folder: "guide.browsing",
  settings: "guide.settings",
  queue: "guide.queue",
  tags: "guide.tag-manager",
  duplicates: "guide.duplicates",
  review: "guide.review",
  history: "guide.undo",
  filelog: "guide.file-log",
  lookalikes: "guide.look-alikes",
  faces: "guide.faces-view",
  sequences: "guide.finding-sequences",
  tagmatch: "guide.tag-manager",
  batches: "guide.sources",
  descriptions: "guide.descriptions",
  extensions: "guide.extensions-in-use",
  extension: "guide.extensions-in-use",
  similar: "guide.find-similar",
  guide: GUIDE_START,
};

/** The Settings sections with an article of their own; the rest are in A tour of Settings. */
const BY_SECTION: Readonly<Partial<Record<set.Section, string>>> = {
  folders: "guide.library-folders",
  files: "guide.deleting",
  tags: "guide.tag-display",
  models: "guide.models",
  storage: "guide.library-copies",
  language: "guide.language",
  privacy: "guide.privacy",
  assistants: "guide.assistants",
  extensions: "guide.extensions-in-use",
  keyboard: GUIDE_KEYS,
  updates: "guide.updates",
};

/** The article for what is in front: the viewer over a tab, a Settings section, or the tab's own. */
export function guideHere(): GuidePlace {
  const kind = activeTab()?.kind ?? "folder";
  if (viewerAt.value !== null && kind !== "guide") return { id: "guide.viewer" };
  if (kind === "settings") return { id: BY_SECTION[set.section.value] ?? BY_TAB.settings };
  return { id: BY_TAB[kind] };
}
