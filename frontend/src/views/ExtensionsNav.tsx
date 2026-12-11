// The Extensions tab's own column (board 223): Discover, Installed with
// its count, Updates with the updates waiting as an alert, the sources
// with when each was read under its name (a press shows Discover from that source alone),
// and at its foot Add from a file… and Extension settings. Under 960 px
// it folds into segments over the content (board 227). The only markup
// written here is layout.

import type { JSX } from "preact";
import type { MarketSource } from "../api";
import * as x from "../extensions";
import { showView, VIEWS, waitingUpdates } from "../extensionsview";
import { formatNumber, formatTime, t } from "../i18n";
import * as m from "../market";
import { openExtensions, openSettingsAt, type ExtensionsView } from "../tabs";
import { Heading, SegmentedControl, SidebarRow, type IconName } from "../ui";
import { startAdd } from "./ExtensionsInstalled";
import { sourceStateText } from "./marketText";

const ICONS: Readonly<Record<ExtensionsView, IconName>> = {
  discover: "sparkle",
  installed: "extension",
  updates: "download",
};

/** A view's count: Installed's extensions, Updates' waiting; Discover has none. */
function countOf(view: ExtensionsView): number {
  if (view === "installed") return x.list.value?.extensions.length ?? 0;
  if (view === "updates") return waitingUpdates.value;
  return 0;
}

/** The view in front: Discover, Installed or Updates, an extension's page counted as Installed. */
const current = (): ExtensionsView => (x.shown.value !== null ? "installed" : m.segment.value);

/** The tab's column. */
export function ExtensionsNav(): JSX.Element {
  const sources = m.state.value?.sources ?? [];
  return (
    <nav class="panel extab__nav" aria-label={t("extab.title")}>
      <div class="extab__group">
        {VIEWS.map((view) => (
          <ViewRow key={view} view={view} />
        ))}
      </div>
      {sources.length > 0 ? (
        <div class="extab__group">
          <Heading level={3} title={t("market.sources")} />
          {sources.map((s) => (
            <SourceRow key={s.id} s={s} />
          ))}
        </div>
      ) : null}
      <div class="extab__foot">
        <SidebarRow label={t("extab.addFile")} icon="plus" onClick={() => startAdd("file")} />
        <SidebarRow
          label={t("extab.settings")}
          icon="shield"
          title={t("extab.settings.title")}
          onClick={() => openSettingsAt("extensions")}
        />
      </div>
    </nav>
  );
}

export interface ViewRowProps {
  view: ExtensionsView;
}

/** One view's row with its count; Updates' an alert. */
function ViewRow({ view }: ViewRowProps): JSX.Element {
  const n = countOf(view);
  return (
    <SidebarRow
      label={t(`extab.view.${view}`)}
      icon={ICONS[view]}
      {...(n > 0 ? { count: formatNumber(n), alert: view === "updates" } : {})}
      current={current() === view}
      onClick={() => openExtensions(view)}
    />
  );
}

export interface SourceRowProps {
  s: MarketSource;
}

/** A source, with when it was read or how it stands on a line under its name; a press shows Discover from it alone. */
function SourceRow({ s }: SourceRowProps): JSX.Element {
  const read = s.checkedMs > 0 && s.failed === "";
  const state = sourceStateText(s);
  const chosen = m.segment.value === "discover" && x.shown.value === null && m.query.value.from === s.id;
  return (
    <SidebarRow
      label={s.name}
      icon="cloud"
      detail={read ? t("extab.source.read", { time: formatTime(s.checkedMs) }) : state.label}
      title={read ? state.detail : state.label}
      muted={!s.on || s.status !== "ready"}
      current={chosen}
      onClick={() => {
        m.query.value = { ...m.query.value, from: chosen ? "" : s.id };
        openExtensions("discover");
      }}
    />
  );
}

/** The column folded into segments over the content, under 960 px (board 227). */
export function ExtensionsSegments(): JSX.Element {
  return (
    <SegmentedControl
      aria-label={t("extab.title")}
      fill
      options={VIEWS.map((value) => {
        const n = countOf(value);
        return {
          value,
          label: n > 0 ? t("extab.view.count", { view: t(`extab.view.${value}`), count: n }) : t(`extab.view.${value}`),
        };
      })}
      value={current()}
      onChange={(view) => void showView(view)}
    />
  );
}
