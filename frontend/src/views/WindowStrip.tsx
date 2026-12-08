// The top of the window (board 180, ADR 0022): the title bar, with the mark
// and the name, the pills of the work going on, the Tools menu (board 130)
// and the window's own buttons; under it the row of the tabs, with a tab's
// menu, its pin and its closes (board 148). The window has no system title
// bar: the title bar's name and empty part and the tab row's empty part drag
// it, and the three buttons are marked so that Windows treats them as its
// own, with the snap layouts on the maximise button. The marks are CSS: the
// TitleBar's in the design system's stylesheet, the tab row's in style.css.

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
import { nameOf } from "./Collections";
import { similarTitle } from "./similarText";
import { brandAt, Status, Tabs, type TabItem, TitleBar, useWindowKey } from "../ui";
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

/** The top of the window: the title bar, then the row of the tabs. */
export function WindowStrip(): JSX.Element {
  useWindowKey(onTabKey);
  useEffect(() => frame.follow(), []);
  return (
    <>
      <WindowBar />
      <TabRow />
    </>
  );
}

/** The title bar: the mark and the name, the pills of the work going on, Tools, and the window's buttons. */
function WindowBar(): JSX.Element {
  return (
    <TitleBar
      brand={brandAt(frame.width.value)}
      name={t("window.name")}
      aria-label={t("window.label")}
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

/** The row of the tabs, the whole width; its empty part drags the window too. */
function TabRow(): JSX.Element {
  return (
    <div class="tab-row">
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
      <span class="tab-row__drag" />
    </div>
  );
}

/** A tab as the strip draws it. A folder's tab takes files dragged in from Explorer. */
function item(tab: tabs.Tab): TabItem<number> {
  const label = labelOf(tab);
  const path = folderOf(tab);
  const pinned = tab.pinned === true;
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

/** What a tab of find similar shows (board 25); undefined for any other. */
function similarLabel(tab: tabs.Tab): string | undefined {
  if (tab.kind !== "similar") return undefined;
  const search = similar.searchOf(tab.id);
  return search ? similarTitle(search) : t("tabs.starting");
}

/** What a tab shows: the tool's title, the search's, the collection's or the view's name, or the folder's name; the open folder's for the active tab. */
function labelOf(tab: tabs.Tab): string {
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
