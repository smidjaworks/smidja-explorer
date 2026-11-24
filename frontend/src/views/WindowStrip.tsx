// The strip at the top of the window (design boards 10 and 11): the tabs,
// the background work's pill, and the window's own buttons. The window has
// no system title bar (ADR 0022): the empty part of the strip drags it, and
// the three buttons are marked so that Windows treats them as its own, with
// the snap layouts on the maximise button. The marks are CSS in style.css.

import type { JSX } from "preact";
import * as api from "../api";
import { t } from "../i18n";
import * as jobs from "../jobs";
import * as set from "../settings";
import * as s from "../state";
import { Icon, StatusPill, Tabs } from "../ui";

/** The strip: the tabs, the drag area, the pill and the window buttons. */
export function WindowStrip(): JSX.Element {
  return (
    <header class="window-strip">
      <Tabs items={[{ value: 0, label: tabLabel() }]} value={0} aria-label={t("tabs.label")} />
      <span class="window-strip__drag" />
      <BackgroundWork />
      <WindowButtons />
    </header>
  );
}

/** What the one tab shows: the screen over the browser, or the open folder. */
function tabLabel(): string {
  if (set.open.value) return t("settings.title");
  const loc = s.location.value;
  if (!loc) return t("tabs.starting");
  return loc.dir.name || loc.dir.path;
}

/** How far the thumbnails are, with the pause button, or the owner's pause; nothing when there is no backlog. */
function BackgroundWork(): JSX.Element | null {
  const pill = jobs.pill();
  if (!pill) return null;
  if (pill.kind === "paused") {
    return (
      <StatusPill tone="warn" icon="pause" action={t("jobs.resume")} onAction={() => void jobs.resume()}>
        {t("jobs.paused")}
      </StatusPill>
    );
  }
  return (
    <StatusPill tone="ok" action={t("jobs.pause")} onAction={() => void jobs.pause()}>
      {t("jobs.thumbnails", { done: pill.done, total: pill.total })}
    </StatusPill>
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
