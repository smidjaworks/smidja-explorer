// The top of the window (board 180, ADR 0022): one row, in the window's
// caption. The mark (its tooltip the app's name), the tabs with a tab's menu,
// its pin and its closes (board 148), the empty part after + that drags the
// window, the pills of the work going on and the Tools menu (board 130) in an
// area of their own at the right, and the window's own buttons. The window has
// no system title bar: the empty parts drag it, and the three buttons are
// marked so that Windows treats them as its own, with the snap layouts on the
// maximise button. The marks are the TitleBar's, in the design system's
// stylesheet.

import type { JSX } from "preact";
import { useEffect } from "preact/hooks";
import * as frame from "../windowframe";
import { run } from "../commands";
import * as drag from "../dragging";
import { t } from "../i18n";
import * as jobs from "../jobs";
import { commandAt } from "../keymap";
import "../tabcommands";
import * as searching from "../searching";
import * as similar from "../similar";
import * as s from "../state";
import * as boot from "../boot";
import * as filtering from "../filtering";
import * as coll from "../collections";
import type { Filter } from "../filter";
import * as views from "../savedviews";
import * as tabmenu from "../tabmenu";
import * as tabs from "../tabs";
import * as extensions from "../extensions";
import { placeTitle, tabPlace } from "../extensionshown";
import { iconOf } from "./ExtensionParts";
import { nameOf } from "./Collections";
import { similarTitle } from "./similarText";
import { Status, Tabs, type IconName, type TabItem, TitleBar, useWindowKey } from "../ui";
import { questionOpen } from "./takesKeys";
import { TransferPill } from "./Transfers";
import { ExchangePill } from "./Exchange";
import { WorkPill } from "./WorkPill";
import { PauseMenu } from "./PauseMenu";
import { ResumeAsk } from "./ResumeAsk";
import { CheckPill } from "./CheckPill";
import { SuggestAsk } from "./SuggestAsk";
import { TabMenu } from "./TabMenu";
import { ToolsMenu } from "./ToolsMenu";
import { TOOL_TITLES } from "./toolTitles";

/** While the search index is first filled and no other background work shows (board 37): how far it is, with the Pause menu. */
function IndexPill(): JSX.Element | null {
  const idx = searching.index.value;
  if (!idx || !searching.building(idx) || jobs.pill(boot.worker.value?.state)) return null;
  return (
    <Status shape="pill" tone="ok" menu={<PauseMenu size="xs" />} onOpen={tabs.openQueue}>
      {t("search.index.pill", { indexed: idx.indexed, files: idx.files })}
    </Status>
  );
}

/** The top of the window: the mark, the tabs, the pills of the work going on, Tools, and the window's buttons, in one row. */
export function WindowStrip(): JSX.Element {
  useWindowKey(onTabKey);
  useEffect(() => frame.follow(), []);
  return (
    <TitleBar
      brand="mark"
      name={t("window.name")}
      aria-label={t("window.label")}
      tabs={<TabRow />}
      minimiseLabel={t("window.minimise")}
      maximiseLabel={t("window.maximise")}
      maximised={frame.maximised.value}
      restoreLabel={t("window.restore")}
      closeLabel={t("window.close")}
      onMinimise={() => void frame.minimise()}
      onMaximise={() => void frame.toggleMaximise()}
      onClose={() => void frame.close()}
    >
      <TransferPill />
      <ExchangePill />
      <BackgroundWork />
      <CheckPill />
      <ResumeAsk />
      <SuggestAsk />
      <IndexPill />
      <ToolsMenu />
    </TitleBar>
  );
}

/** The tabs and +, which shrink, then scroll (ADR 0022), and a tab's menu. */
function TabRow(): JSX.Element {
  return (
    <>
      <Tabs
        items={tabs.tabs.value.map(item)}
        value={tabs.active.value}
        onChange={tabs.activate}
        onClose={tabs.close}
        closeLabel={(name) => t("tabs.close", { name })}
        onNew={tabs.newTab}
        newLabel={t("tabs.new")}
        onMenu={(id, at) => tabmenu.open({ id }, at)}
        pinnedLabel={(name) => t("tabs.pinned", { name })}
        aria-label={t("tabs.label")}
        fit="shrink"
      />
      <TabMenu labelOf={labelOf} />
    </>
  );
}

/** A tab as the strip draws it. A folder's tab takes files dragged in from Explorer. */
function item(tab: tabs.Tab): TabItem<number> {
  const pinned = tab.pinned === true;
  if (tab.kind === "extension") {
    const ext = extensionTab(tab);
    return { value: tab.id, label: ext?.title ?? tab.name, pinned, icon: ext?.icon ?? "extension" };
  }
  const label = labelOf(tab);
  const path = folderOf(tab);
  if (!path) return { value: tab.id, label, pinned };
  const dest = { name: label };
  return {
    value: tab.id,
    label,
    pinned,
    drop: {
      attributes: drag.dropTarget({ path }),
      onDragOver: (e) => drag.over(e, dest),
      onDragLeave: drag.leave,
      onDrop: (e) => drag.drop(e, dest),
    },
  };
}

/** The collection's or the saved view's name a folder tab lists, if any. */
function tabNamedBy(tab: tabs.Tab): string | undefined {
  if (tab.kind !== "folder") return undefined;
  const shown = tab.id === tabs.active.value ? filtering.filter.value : tab.state?.filter;
  return shown ? namedBy(shown) : undefined;
}

/** The folder a tab shows; the open folder's for the active tab, none for a tool, a collection or a view. */
function folderOf(tab: tabs.Tab): string {
  if (tab.kind !== "folder" || tabNamedBy(tab) !== undefined) return "";
  const loc = tab.id === tabs.active.value ? s.location.value : null;
  return loc ? loc.dir.path : tab.path;
}

/** The name of the collection or the saved view a filter lists, if any (board 40). */
function namedBy(f: Filter): string | undefined {
  const c = f.collection !== 0 ? coll.byId(f.collection) : undefined;
  if (c) return nameOf(c);
  return f.savedView !== 0 ? views.list.value.find((v) => v.id === f.savedView)?.name : undefined;
}

/** An extension's tab: its place's title and the extension's icon (board 197); undefined for another tab, or one whose extension the list lacks. */
function extensionTab(tab: tabs.Tab): { title: string; icon: IconName } | undefined {
  const on = tabs.extensionTabOf(tab);
  const found = on ? tabPlace(extensions.list.value?.extensions ?? [], on) : undefined;
  return found ? { title: placeTitle(found.place), icon: iconOf(found.e) } : undefined;
}

/** What a tab of find similar shows (board 25); undefined for any other. */
function similarLabel(tab: tabs.Tab): string | undefined {
  if (tab.kind !== "similar") return undefined;
  const search = similar.searchOf(tab.id);
  return search ? similarTitle(search) : t("tabs.starting");
}

/** What a tab shows: the tool's title, the search's, the collection's or the view's name, or the folder's name; the open folder's for the active tab. */
function labelOf(tab: tabs.Tab): string {
  if (tab.kind === "extension") return extensionTab(tab)?.title ?? tab.name;
  if (tab.kind !== "folder" && tab.kind !== "similar") return TOOL_TITLES[tab.kind]();
  const tool = similarLabel(tab);
  if (tool !== undefined) return tool;
  const named = tabNamedBy(tab);
  if (named !== undefined) return named;
  const loc = tab.id === tabs.active.value ? s.location.value : null;
  const name = loc ? loc.dir.name || loc.dir.path : tab.name || tab.path;
  return name || t("tabs.starting");
}

/** Ctrl+T, Ctrl+W, Ctrl+Tab, Ctrl+Shift+Tab, the tools' keys (board 130), Ctrl+Q, and Ctrl+Z and Ctrl+Y outside a text field, on every tab, unless a question is asked. */
function onTabKey(event: KeyboardEvent): void {
  if (event.defaultPrevented || questionOpen()) return;
  const command = commandAt("tabs", event, event.target);
  if (command === undefined) return;
  event.preventDefault();
  run("tabs", command);
}

/** How far the work is, with its one button, or why it waits; nothing when there is no backlog. */
function BackgroundWork(): JSX.Element | null {
  const pill = jobs.pill(boot.worker.value?.state);
  return pill ? <WorkPill pill={pill} /> : null;
}
