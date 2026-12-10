// The Tools menu at the right of the window strip (board 130): every tool
// that opens in a tab of its own, by its tab's title, with its key; the one
// way to each, whatever the sidebar shows. Choosing one opens its tab, or
// goes to it when it is open, as every other way in does. After them, the
// missing files (over a folder tab), Extensions › with each extension's tab
// place and Manage extensions… (board 197), the Models section of the
// settings, and the keyboard help.

import type { JSX } from "preact";
import { run, type CommandId } from "../commands";
import { hintOf } from "../commandtext";
import { t } from "../i18n";
import * as x from "../extensions";
import { placesIn, placeTitle, type PlaceOf } from "../extensionshown";
import * as keyhelp from "../keyhelp";
import * as missing from "../missing";
import "../tabcommands";
import * as tabs from "../tabs";
import { MenuButton, type MenuEntry, type MenuSubmenu } from "../ui";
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

/** What the menu chooses: a tool, an extension's tab place by its tab's path, or the extensions' page. */
export type ToolChoice = Tool | "manageExtensions" | `ext:${string}`;

/** The extensions' tab places the menu lists, each with its tab's place and aim and the path its value names. */
function tabPlaces(): { at: PlaceOf; on: tabs.ExtensionTabOf; path: string }[] {
  return placesIn(x.list.value?.extensions ?? [], x.allOn.value, "tab").map((at) => {
    const on = { extension: at.e.id, place: at.place.id, aim: "" };
    return { at, on, path: tabs.extensionTabPath(on) };
  });
}

/** Opens the extension's tab place the menu's value names. */
function openPlace(path: string): void {
  const found = tabPlaces().find((p) => p.path === path);
  if (found) tabs.openExtensionTab(found.on, placeTitle(found.at.place));
}

/** Whether a choice is one of the app's tools. */
const isTool = (choice: ToolChoice): choice is Tool => Object.hasOwn(OPEN, choice);

/** Opens a tool's tab, an extension's tab, or Settings › Extensions. */
function open(choice: ToolChoice): void {
  if (choice === "manageExtensions") tabs.openSettingsAt("extensions");
  else if (isTool(choice)) {
    const how = OPEN[choice];
    if (typeof how === "string") run("tabs", how);
    else how();
  } else openPlace(choice.slice("ext:".length));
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
export const ORDER: readonly (Tool | "extensions" | "-")[] = [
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
  "extensions",
  "models",
  "settings",
  "-",
  "keys",
];

/** Extensions ›: each extension's tab place by its title, its extension's name as the hint, then Manage extensions…; the one in front drawn active. */
function extensionItems(): MenuSubmenu<ToolChoice> {
  const front = tabs.activeTab();
  const places = tabPlaces().map(({ at: { e, place }, path }): MenuEntry<ToolChoice> => {
    const active = front?.kind === "extension" && front.path === path;
    return { value: `ext:${path}`, label: placeTitle(place), hint: x.nameOf(e), active };
  });
  const manage: MenuEntry<ToolChoice> = { value: "manageExtensions", label: t("tools.manageExtensions") };
  return { label: t("tools.extensions"), items: places.length > 0 ? [...places, "-", manage] : [manage] };
}

/** The menu's items, each with its key when it has one; the tool whose tab is in front is drawn active. */
export function toolItems(): MenuEntry<ToolChoice>[] {
  const front = tabs.activeTab()?.kind;
  return ORDER.map((tool): MenuEntry<ToolChoice> => {
    if (tool === "-") return "-";
    if (tool === "extensions") return extensionItems();
    const key = keyOf(tool);
    return { value: tool, label: titleOf(tool), ...(key ? { hint: key } : {}), active: tool === front };
  });
}

/** Tools ›: every tool's tab, from anywhere. */
export function ToolsMenu(): JSX.Element {
  return (
    <div class="title-bar__tools">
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
