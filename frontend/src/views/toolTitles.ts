// The title of each tool's tab, shared by the window strip's tabs and its
// Tools menu (board 130), so a tool is named the same in both.

import { t } from "../i18n";
import type { ToolKind } from "../tabs";
import { shownNameOf } from "../tagging";
import * as tagmatch from "../tagmatch";

/** The title of each tool's tab; Images for a tag names its tag. */
export const TOOL_TITLES: Readonly<Record<ToolKind, () => string>> = {
  settings: () => t("settings.title"),
  queue: () => t("queue.title"),
  tags: () => t("tagman.title"),
  duplicates: () => t("dupes.title"),
  review: () => t("review.title"),
  history: () => t("history.title"),
  filelog: () => t("filelog.title"),
  batches: () => t("batches.title"),
  descriptions: () => t("descriptions.title"),
  tagmatch: () => t("tagmatch.tab", { name: shownNameOf(tagmatch.tag.value) }),
  lookalikes: () => t("lookalikes.tab"),
  faces: () => t("faceview.title"),
  sequences: () => t("sequences.title"),
  extensions: () => t("extab.title"),
  guide: () => t("guide.title"),
};
