// The Tools menu at the right of the window strip (board 130): every tool
// that opens in a tab of its own, by its tab's title, with its key; the one
// way to each, whatever the sidebar shows. Choosing one opens its tab, or
// goes to it when it is open, as every other way in does. After them, the
// missing files (over a folder tab), the Models section of the settings, and
// the keyboard help.

import type { JSX } from "preact";
import { run, type CommandId } from "../commands";
import { hintOf } from "../commandtext";
import { t } from "../i18n";
import * as keyhelp from "../keyhelp";
import * as missing from "../missing";
import "../tabcommands";
import * as tabs from "../tabs";
import { MenuButton, type MenuEntry } from "../ui";
import { TOOL_TITLES } from "./toolTitles";

/** The tools the menu lists: every tool but Images for a tag, which belongs to one tag; the missing files, the models and the keyboard help, which have no tab of their own. */
export type Tool = Exclude<tabs.ToolKind, "tagmatch"> | "missing" | "models" | "keys";

/** The missing files, over the last folder tab: they are shown over a folder (board 18). */
async function openMissing(): Promise<void> {
  await tabs.toFolderTab();
  missing.show();
}

/** How each tool opens: on its first page, as from the sidebar. Those with a key are the tabs' commands (commands.ts). */
const OPEN: Readonly<Record<Tool, CommandId<"tabs"> | (() => void)>> = {
  review: "tab.review",
  tags: "tab.tags",
  duplicates: "tab.duplicates",
  lookalikes: tabs.openLookalikes,
  faces: () => tabs.openFaces(),
  sequences: tabs.openSequences,
  batches: tabs.openBatches,
  descriptions: "tab.descriptions",
  queue: "tab.queue",
  history: "tab.history",
  filelog: () => tabs.openFileLog(),
  missing: () => void openMissing(),
  models: tabs.openModels,
  settings: "tab.settings",
  keys: keyhelp.show,
};

/** Opens a tool's tab. */
function open(tool: Tool): void {
  const how = OPEN[tool];
  if (typeof how === "string") run("tabs", how);
  else how();
}

/** The key of a tool that has one, from its command's binding. */
function keyOf(tool: Tool): string | undefined {
  if (tool === "keys") return hintOf("keysHelp", "toggle");
  const how = OPEN[tool];
  return typeof how === "string" ? hintOf("tabs", how) : undefined;
}

/** A line's name: a tab's title, or the name the missing files, the models and the help have elsewhere. */
function titleOf(tool: Tool): string {
  if (tool === "missing") return t("missing.label");
  if (tool === "models") return t("settings.section.models");
  if (tool === "keys") return t("tools.keys");
  return TOOL_TITLES[tool]();
}

/** The menu's order: the tools of sorting the library, then of the work and what was done, then Settings. */
export const ORDER: readonly (Tool | "-")[] = [
  "review",
  "descriptions",
  "tags",
  "duplicates",
  "lookalikes",
  "faces",
  "sequences",
  "batches",
  "-",
  "queue",
  "history",
  "filelog",
  "missing",
  "-",
  "models",
  "settings",
  "-",
  "keys",
];

/** The menu's items, each with its key when it has one; the tool whose tab is in front is drawn active. */
export function toolItems(): MenuEntry<Tool>[] {
  const front = tabs.activeTab()?.kind;
  return ORDER.map((tool): MenuEntry<Tool> => {
    if (tool === "-") return "-";
    const key = keyOf(tool);
    return { value: tool, label: titleOf(tool), ...(key ? { hint: key } : {}), active: tool === front };
  });
}

/** Tools ›: every tool's tab, from anywhere. */
export function ToolsMenu(): JSX.Element {
  return (
    <div class="window-strip__tools">
      <MenuButton
        label={t("tools.menu")}
        items={toolItems()}
        onSelect={open}
        size="sm"
        align="end"
        menuLabel={t("tools.menuLabel")}
      />
    </div>
  );
}
