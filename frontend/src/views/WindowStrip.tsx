// The strip at the top of the window (design boards 10 and 11): the tabs,
// the background work's pill, and the window's own buttons. The window has
// no system title bar (ADR 0022): the empty part of the strip drags it, and
// the three buttons are marked so that Windows treats them as its own, with
// the snap layouts on the maximise button. The marks are CSS in style.css.

import type { JSX } from "preact";
import * as api from "../api";
import * as closing from "../closing";
import * as drag from "../dragging";
import { heldText, stoppedText } from "../holds";
import { t } from "../i18n";
import * as jobs from "../jobs";
import { tabCommandAt } from "../keymap";
import * as searching from "../searching";
import * as similar from "../similar";
import * as s from "../state";
import * as coll from "../collections";
import type { Filter } from "../filter";
import * as views from "../savedviews";
import * as tabs from "../tabs";
import * as undo from "../undo";
import { nameOf } from "./Collections";
import * as tagmatch from "../tagmatch";
import { tagName } from "./reviewText";
import { similarTitle } from "./similarText";
import { Icon, Status, Tabs, type TabItem, useWindowKey } from "../ui";
import { questionOpen } from "./takesKeys";
import { TransferPill } from "./Transfers";
import { ExchangePill } from "./Exchange";
import { isModelPill, ModelPill, withPaused } from "./ModelPill";
import { ResumeAsk } from "./ResumeAsk";
import { CheckPill } from "./CheckPill";
import { SuggestAsk } from "./SuggestAsk";
import * as resume from "../resumenow";

/** The strip: the tabs, the drag area, the pill and the window buttons. */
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
        aria-label={t("tabs.label")}
      />
      <span class="window-strip__drag" />
      <TransferPill />
      <ExchangePill />
      <BackgroundWork />
      <CheckPill />
      <ResumeAsk />
      <SuggestAsk />
      <IndexPill />
      <WindowButtons />
    </header>
  );
}

/** A tab as the strip draws it. A folder's tab takes files dragged in from Explorer. */
function item(tab: tabs.Tab): TabItem<number> {
  const label = labelOf(tab);
  const path = folderOf(tab);
  if (!path) return { value: tab.id, label };
  const dest = { name: label };
  return {
    value: tab.id,
    label,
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

/** What a tab of find similar or of a look-alike group shows (boards 25 and 11), or of the look-alikes; undefined for any other. */
function similarLabel(tab: tabs.Tab): string | undefined {
  if (tab.kind === "lookalikes") return t("lookalikes.tab");
  if (tab.kind !== "similar") return undefined;
  const search = similar.searchOf(tab.id);
  return search ? similarTitle(search) : t("tabs.starting");
}

/** What a tab shows: the tool's title, the collection's or the view's name, or the folder's name; the open folder's for the active tab. */
function labelOf(tab: tabs.Tab): string {
  if (tab.kind === "settings") return t("settings.title");
  if (tab.kind === "queue") return t("queue.title");
  if (tab.kind === "tags") return t("tagman.title");
  if (tab.kind === "duplicates") return t("dupes.title");
  if (tab.kind === "review") return t("review.title");
  if (tab.kind === "history") return t("history.title");
  if (tab.kind === "filelog") return t("filelog.title");
  if (tab.kind === "batches") return t("batches.title");
  if (tab.kind === "tagmatch") return t("tagmatch.tab", { name: tagName(tagmatch.tag.value) });
  if (tab.kind === "models") return t("models.title");
  if (tab.kind === "compare") return t("compare.tab");
  const tool = similarLabel(tab);
  if (tool !== undefined) return tool;
  const named = tabNamedBy(tab);
  if (named !== undefined) return named;
  const loc = tab.id === tabs.active.value ? s.location.value : null;
  const name = loc ? loc.dir.name || loc.dir.path : tab.name || tab.path;
  return name || t("tabs.starting");
}

/** Ctrl+T, Ctrl+W, Ctrl+Tab, Ctrl+Shift+Tab, Ctrl+, and Ctrl+Q, and Ctrl+Z and Ctrl+Y outside a text field, on every tab, unless a question is asked. */
function onTabKey(event: KeyboardEvent): void {
  if (event.defaultPrevented || questionOpen()) return;
  const command = tabCommandAt(event, event.target);
  if (command === undefined) return;
  event.preventDefault();
  if (command === "edit.undo") void undo.undo();
  else if (command === "edit.redo") void undo.redo();
  else if (command === "tab.new") tabs.newTab();
  else if (command === "tab.close") tabs.closeActive();
  else if (command === "tab.settings") tabs.openSettings();
  else if (command === "app.quit") void closing.quit();
  else tabs.step(command === "tab.next" ? 1 : -1);
}

/** How far the thumbnails are, with the pause button, or why they wait; nothing when there is no backlog. */
function BackgroundWork(): JSX.Element | null {
  const pill = jobs.pill(s.worker.value?.state);
  if (!pill) return null;
  if (isModelPill(pill)) return <ModelPill pill={pill} />;
  if (pill.kind === "stopped") {
    const text = stoppedText(pill.stop);
    // A worker that gave up has nothing paused to show: a dot, not the pause sign.
    return pill.stop === "worker" ? (
      <Status shape="pill" tone="danger" onOpen={tabs.openQueue}>
        {text}
      </Status>
    ) : (
      <Status shape="pill" tone="danger" icon="pause" onOpen={tabs.openQueue}>
        {text}
      </Status>
    );
  }
  if (pill.kind === "paused") {
    return (
      <Status
        shape="pill"
        tone="warn"
        icon="pause"
        action={t("jobs.resume")}
        onAction={() => void jobs.resume()}
        onOpen={tabs.openQueue}
      >
        {heldText("user_pause")}
      </Status>
    );
  }
  if (pill.kind === "failed") {
    return (
      <Status shape="pill" tone="danger" onOpen={tabs.openQueue}>
        {t("jobs.failed", { count: pill.count })}
      </Status>
    );
  }
  if (pill.kind === "held") {
    // On battery the pill offers Run now, which asks first (board 61, rule 10).
    return pill.reason === "battery" ? (
      <Status
        shape="pill"
        tone="warn"
        icon="pause"
        action={t("work.runNow")}
        onAction={() => void resume.runNow()}
        onOpen={tabs.openQueue}
      >
        {heldText(pill.reason)}
      </Status>
    ) : (
      <Status shape="pill" tone="warn" icon="pause" onOpen={tabs.openQueue}>
        {heldText(pill.reason)}
      </Status>
    );
  }
  return (
    <Status shape="pill" tone="ok" action={t("jobs.pause")} onAction={() => void jobs.pause()} onOpen={tabs.openQueue}>
      {withPaused(t("jobs.thumbnails", { done: pill.done, total: pill.total }))}
    </Status>
  );
}

/** Minimise, maximise and close. A click reaches them through the system, which also shows the snap layouts. */
function WindowButtons(): JSX.Element {
  return (
    <div class="window-strip__buttons">
      <button
        type="button"
        class="window-button window-button--min"
        aria-label={t("window.minimise")}
        onClick={() => void api.minimiseWindow()}
      >
        <span class="window-button__min" />
      </button>
      <button
        type="button"
        class="window-button window-button--max"
        aria-label={t("window.maximise")}
        onClick={() => void api.toggleMaximiseWindow()}
      >
        <span class="window-button__max" />
      </button>
      <button
        type="button"
        class="window-button window-button--close"
        aria-label={t("window.close")}
        onClick={() => void api.closeWindow()}
      >
        <Icon name="close" size={12} />
      </button>
    </div>
  );
}
