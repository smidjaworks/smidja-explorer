// The Tools menu at the right of the window strip (board 130): every tool
// that opens in a tab of its own, by its tab's title, with its key; the one
// way to each, whatever the sidebar shows. Choosing one opens its tab, or
// goes to it when it is open, as every other way in does.

import type { JSX } from "preact";
import { t } from "../i18n";
import * as tabs from "../tabs";
import { MenuButton, type MenuEntry } from "../ui";
import { TOOL_TITLES } from "./toolTitles";

/** The tools the menu lists: every tool but Images for a tag, which belongs to one tag. */
export type Tool = Exclude<tabs.ToolKind, "tagmatch">;

/** How each tool opens: on its first page, as from the sidebar. */
const OPEN: Readonly<Record<Tool, () => void>> = {
  review: tabs.openReview,
  tags: () => tabs.openTags(),
  duplicates: tabs.openDuplicates,
  lookalikes: tabs.openLookalikes,
  sequences: tabs.openSequences,
  batches: tabs.openBatches,
  descriptions: () => tabs.openDescriptions(),
  queue: tabs.openQueue,
  history: tabs.openHistory,
  filelog: () => tabs.openFileLog(),
  settings: tabs.openSettings,
};

/** The key of each tool that has one, as the keyboard help writes it (board 13). */
const KEYS: Readonly<Partial<Record<Tool, () => string>>> = {
  review: () => t("key.review"),
  tags: () => t("key.tags"),
  duplicates: () => t("key.duplicates"),
  descriptions: () => t("key.descriptions"),
  queue: () => t("key.queue"),
  history: () => t("key.history"),
  settings: () => t("key.settings"),
};

/** The menu's order: the tools of sorting the library, then of the work and what was done, then Settings. */
export const ORDER: readonly (Tool | "-")[] = [
  "review",
  "tags",
  "duplicates",
  "lookalikes",
  "sequences",
  "batches",
  "descriptions",
  "-",
  "queue",
  "history",
  "filelog",
  "-",
  "settings",
];

/** The menu's items, each with its key when it has one; the tool whose tab is in front is drawn active. */
export function toolItems(): MenuEntry<Tool>[] {
  const front = tabs.activeTab()?.kind;
  return ORDER.map((tool): MenuEntry<Tool> => {
    if (tool === "-") return "-";
    const key = KEYS[tool]?.();
    return { value: tool, label: TOOL_TITLES[tool](), ...(key ? { hint: key } : {}), active: tool === front };
  });
}

/** Tools ›: every tool's tab, from anywhere. */
export function ToolsMenu(): JSX.Element {
  return (
    <div class="window-strip__tools">
      <MenuButton
        label={t("tools.menu")}
        items={toolItems()}
        onSelect={(tool: Tool) => OPEN[tool]()}
        size="sm"
        align="end"
        menuLabel={t("tools.menuLabel")}
      />
    </div>
  );
}
