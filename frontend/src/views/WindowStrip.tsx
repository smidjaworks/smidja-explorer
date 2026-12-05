// The strip at the top of the window (design boards 10 and 11): the tabs,
// a tab's menu with its pin and its closes (board 148),
// the background work's pill, the Tools menu (board 130), and the window's
// own buttons. The window has
// no system title bar (ADR 0022): the empty part of the strip drags it, and
// the three buttons are marked so that Windows treats them as its own, with
// the snap layouts on the maximise button. The marks are CSS in style.css.

import type { JSX } from "preact";
import * as frame from "../windowframe";
import * as closing from "../closing";
import * as drag from "../dragging";
import { t } from "../i18n";
import * as jobs from "../jobs";
import { tabCommandAt, type TabCommand } from "../keymap";
import * as searching from "../searching";
import * as similar from "../similar";
import * as s from "../state";
import * as coll from "../collections";
import type { Filter } from "../filter";
import * as views from "../savedviews";
import * as tabmenu from "../tabmenu";
import * as tabs from "../tabs";
import * as undo from "../undo";
import { nameOf } from "./Collections";
import { similarTitle } from "./similarText";
import { Icon, Status, Tabs, type TabItem, useWindowKey } from "../ui";
import { questionOpen } from "./takesKeys";
import { TransferPill } from "./Transfers";
import { ExchangePill } from "./Exchange";
import { WorkPill } from "./WorkPill";
import { ResumeAsk } from "./ResumeAsk";
import { CheckPill } from "./CheckPill";
import { SuggestAsk } from "./SuggestAsk";
import { TabMenu } from "./TabMenu";
import { ToolsMenu } from "./ToolsMenu";
import { TOOL_TITLES } from "./toolTitles";

/** While the search index is first filled and no other background work shows (board 37): how far it is, with the pause button. */
function IndexPill(): JSX.Element | null {
  const idx = searching.index.value;
  if (!idx || !searching.building(idx) || jobs.pill(s.worker.value?.state)) return null;
  return (
    <Status shape="pill" tone="ok" action={t("jobs.pause")} onAction={() => void jobs.pause()} onOpen={tabs.openQueue}>
      {t("search.index.pill", { indexed: idx.indexed, files: idx.files })}
    </Status>
  );
}

/** The strip at the top of the window: the tabs, the pills of the work going on, and the window's buttons. */
export function WindowStrip(): JSX.Element {
  useWindowKey(onTabKey);
  return (
    <header class="window-strip">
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
      <span class="window-strip__drag" />
      <TransferPill />
      <ExchangePill />
      <BackgroundWork />
      <CheckPill />
      <ResumeAsk />
      <SuggestAsk />
      <IndexPill />
      <ToolsMenu />
      <WindowButtons />
    </header>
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
  const shown = tab.id === tabs.active.value ? s.filter.value : tab.state?.filter;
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

/** What each tab command does. */
const tabActions: Readonly<Record<TabCommand, () => void>> = {
  "edit.undo": () => void undo.undo(),
  "edit.redo": () => void undo.redo(),
  "tab.new": () => tabs.newTab(),
  "tab.close": () => tabs.closeActive(),
  "tab.settings": () => tabs.openSettings(),
  "tab.descriptions": () => tabs.openDescriptions(),
  "tab.queue": () => tabs.openQueue(),
  "tab.review": () => tabs.openReview(),
  "tab.tags": () => tabs.openTags(),
  "tab.duplicates": () => tabs.openDuplicates(),
  "tab.history": () => tabs.openHistory(),
  "app.quit": () => void closing.quit(),
  "tab.next": () => tabs.step(1),
  "tab.previous": () => tabs.step(-1),
};

/** Ctrl+T, Ctrl+W, Ctrl+Tab, Ctrl+Shift+Tab, the tools' keys (board 130), Ctrl+Q, and Ctrl+Z and Ctrl+Y outside a text field, on every tab, unless a question is asked. */
function onTabKey(event: KeyboardEvent): void {
  if (event.defaultPrevented || questionOpen()) return;
  const command = tabCommandAt(event, event.target);
  if (command === undefined) return;
  event.preventDefault();
  tabActions[command]();
}

/** How far the work is, with its one button, or why it waits; nothing when there is no backlog. */
function BackgroundWork(): JSX.Element | null {
  const pill = jobs.pill(s.worker.value?.state);
  return pill ? <WorkPill pill={pill} /> : null;
}

/** Minimise, maximise and close. A click reaches them through the system, which also shows the snap layouts. */
function WindowButtons(): JSX.Element {
  return (
    <div class="window-strip__buttons">
      <button
        type="button"
        class="window-button window-button--min"
        aria-label={t("window.minimise")}
        onClick={() => void frame.minimise()}
      >
        <Icon name="minimise" />
      </button>
      <button
        type="button"
        class="window-button window-button--max"
        aria-label={t("window.maximise")}
        onClick={() => void frame.toggleMaximise()}
      >
        <Icon name="maximise" />
      </button>
      <button
        type="button"
        class="window-button window-button--close"
        aria-label={t("window.close")}
        onClick={() => void frame.close()}
      >
        <Icon name="close" size={12} />
      </button>
    </div>
  );
}
