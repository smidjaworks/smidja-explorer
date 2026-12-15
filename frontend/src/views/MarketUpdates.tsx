// Updates in the Extensions tab (boards 210, 226): the updates the
// sources list for what is installed from them, worked out on this
// computer, as Installed's rows: what each asks for that is new, its
// version waiting and Review…, which opens the update review of board 192
// (What changed under a row with release notes); Review all one review of
// them all, and nothing updates without it. An update that waits (a newer
// app, the least level) says why. Up to date lists the rest quietly; the
// daily look is a switch in Extension settings. The only markup written
// here is layout.

import type { JSX } from "preact";
import type { Extension, MarketUpdate } from "../api";
import * as x from "../extensions";
import { formatNumber, formatTime, t } from "../i18n";
import * as m from "../market";
import { install, isInstalling, otherInstalling } from "../marketinstall";
import * as mu from "../marketupdates";
import * as ra from "../marketreviewall";
import { openSettingsAt } from "../tabs";
import { Button, Dialog, EmptyState, ExtensionCard, Heading, TabState, type ActionState } from "../ui";
import { iconOf } from "./ExtensionParts";
import { MarkdownText } from "./MarkdownText";
import { SourceBanners } from "./MarketParts";
import { changesText, levelWord } from "./marketText";
import { ReviewAllDialog } from "./MarketReviewAll";
import { TabFailed } from "./ToolTab";

/** Updates: the switch's state when off, else the rows or that all is up to date. */
export function MarketUpdates(): JSX.Element | null {
  const s = m.state.value;
  if (s === null) return m.stateFailed.value ? <UpdatesUnread /> : null;
  if (!s.on) {
    return (
      <>
        <Heading level={1} title={t("extab.view.updates")} />
        <TabState
          state="empty"
          icon="refresh"
          title={t("market.updates.off")}
          action={t("market.reach")}
          onAction={() => void m.switchMarket(true).then(() => mu.checkUpdates())}
        >
          {t("market.updates.off.body")}
        </TabState>
      </>
    );
  }
  return <UpdatesList />;
}

/** The switch and the sources could not be read: why, and Try again. */
function UpdatesUnread(): JSX.Element {
  return (
    <>
      <Heading level={1} title={t("extab.view.updates")} />
      <TabFailed title={t("market.failed")} error={m.stateFailed.value} onRetry={() => void mu.checkUpdates()} />
    </>
  );
}

export interface UpdatesHeadEndProps {
  /** How many updates are offered: Review all shows for one or more. */
  offered: number;
}

/** The head's end: Review all, then Check now. */
function UpdatesHeadEnd({ offered }: UpdatesHeadEndProps): JSX.Element {
  return (
    <span class="extensions__marks">
      {offered > 0 ? (
        <Button size="sm" busy={ra.reviewAll.value !== null} onClick={() => void ra.startReviewAll()}>
          {t("market.updates.reviewAll")}
        </Button>
      ) : null}
      <Button variant="plain" size="sm" icon="refresh" busy={mu.checking.value} onClick={() => void mu.checkUpdates()}>
        {t("market.updates.check")}
      </Button>
    </span>
  );
}

/** The updates offered, the extensions they are for left out of Up to date. */
function waitingList(): MarketUpdate[] {
  return (mu.updates.value?.updates ?? []).filter((up) => x.byId(up.id)?.version !== up.version); // one updated since drops out
}

/** The head with Review all and Check now, the line of when, the failing sources, the rows, Up to date, and where the daily look is. */
function UpdatesList(): JSX.Element {
  const u = mu.updates.value;
  const failed = mu.failed.value ?? m.stateFailed.value;
  const list = waitingList();
  const sources = u?.read.sources ?? [];
  const at = mu.checkedMs.value;
  const read = at > 0 ? t("market.updates.read", { time: formatTime(at), count: sources.length }) : "";
  return (
    <>
      {failed ? (
        <TabFailed title={t("market.updates.failed")} error={failed} onRetry={() => void mu.checkUpdates()} />
      ) : null}
      <Heading
        level={1}
        title={t("extab.view.updates")}
        {...(list.length > 0 ? { count: formatNumber(list.length) } : {})}
        end={<UpdatesHeadEnd offered={list.filter(mu.offered).length} />}
      >
        {u !== null ? read : ""}
      </Heading>
      <SourceBanners sources={sources} />
      {u !== null ? (
        <UpdatesBody list={list} />
      ) : failed ? null : (
        <TabState state="loading" title={t("market.updates.checking")} />
      )}
      <p class="hint">{t("market.updates.note")}</p>
      <div class="extensions__bar">
        <span class="hint">{t("extab.updates.daily")}</span>
        <Button variant="plain" size="sm" onClick={() => openSettingsAt("extensions")}>
          {t("extab.settings")}
        </Button>
      </div>
      <ReviewAllDialog />
      <UpdateNotesDialog />
    </>
  );
}

export interface UpdatesBodyProps {
  list: readonly MarketUpdate[];
}

/** The rows waiting, or that every one is up to date; then Up to date. */
function UpdatesBody({ list }: UpdatesBodyProps): JSX.Element {
  const waiting = new Set(list.map((u) => u.id));
  const rest = (x.list.value?.extensions ?? []).filter((e) => !waiting.has(e.id));
  return (
    <>
      {list.length === 0 ? (
        <EmptyState plain icon="check" title={t("market.updates.none")} />
      ) : (
        <div class="extab__rows" role="list" aria-label={t("extab.view.updates")}>
          {list.map((u) => (
            <div key={u.id} role="listitem" class="extab__update">
              <UpdateRow u={u} />
              {u.notes.length > 0 ? (
                <Button variant="plain" size="xs" onClick={() => (mu.notesOpen.value = u)}>
                  {t("market.updates.notes")}
                </Button>
              ) : null}
            </div>
          ))}
        </div>
      )}
      {rest.length > 0 && list.length > 0 ? <UpToDate list={rest} /> : null}
    </>
  );
}

export interface UpdateRowProps {
  u: MarketUpdate;
}

/** Review…, or off with why: the update waits for a newer smidja explorer or the least level (board 211), or another package is on its way. */
function reviewState(u: MarketUpdate): ActionState {
  if (u.waits === "app") {
    return {
      disabled: true,
      reason: t("market.updates.waitsApp.detail", { version: u.version, requires: u.requires }),
    };
  }
  if (u.waits === "level") {
    const least = levelWord(x.list.value?.minLevel ?? "any");
    return {
      disabled: true,
      reason: t("market.updates.waitsLevel.detail", { version: u.version, level: levelWord(u.level), least }),
    };
  }
  if (otherInstalling(u.source, u.name)) return { disabled: true, reason: t("market.oneAtATime") };
  return { busy: isInstalling(u.source, u.name) };
}

/** One update as Installed's row: what changes, its version waiting (or why it waits), Review…. */
function UpdateRow({ u }: UpdateRowProps): JSX.Element {
  const e = x.byId(u.id);
  const name = e ? x.nameOf(e) : x.ownText(u.title, u.id);
  const waits =
    u.waits === "app" ? t("market.updates.waitsApp") : u.waits === "level" ? t("market.updates.waitsLevel") : "";
  return (
    <ExtensionCard
      layout="list"
      name={name}
      {...(e && e.publisher.name !== "" ? { publisher: e.publisher.name } : {})}
      version={u.installed}
      {...(e ? { icon: iconOf(e) } : {})}
      summary={changesText(u)}
      state={waits !== "" ? "below" : "update"}
      stateLabel={waits !== "" ? waits : t("extab.row.waiting", { version: u.version })}
      action={t("market.updates.review")}
      actionState={reviewState(u)}
      onAction={() => void install(u.source, u.name, u.version)}
      onOpen={() => x.open(u.id)}
    />
  );
}

export interface UpToDateProps {
  list: readonly Extension[];
}

/** The extensions with no update, quietly: so the page is never only a sentence. */
function UpToDate({ list }: UpToDateProps): JSX.Element {
  return (
    <div class="settings__part">
      <Heading level={4} title={t("extab.upToDate")} count={formatNumber(list.length)} />
      <div class="extab__rows" role="list" aria-label={t("extab.upToDate")}>
        {list.map((e) => (
          <div key={e.id} role="listitem">
            <ExtensionCard
              layout="list"
              name={x.nameOf(e)}
              {...(e.publisher.name !== "" ? { publisher: e.publisher.name } : {})}
              version={e.version}
              icon={iconOf(e)}
              onOpen={() => x.open(e.id)}
            />
          </div>
        ))}
      </div>
    </div>
  );
}

/** The release notes of each version after the installed one, highest first; Close or Escape closes it. */
function UpdateNotesDialog(): JSX.Element | null {
  const u = mu.notesOpen.value;
  if (u === null) return null;
  const close = (): void => {
    mu.notesOpen.value = null;
  };
  const e = x.byId(u.id);
  const name = e ? x.nameOf(e) : x.ownText(u.title, u.id);
  return (
    <Dialog
      title={t("market.updates.notes.title", { name, installed: u.installed, version: u.version })}
      cancel={t("market.updates.notes.close")}
      onCancel={close}
      width={640}
    >
      {u.notes.map((n) => (
        <div key={n.version} class="settings__part">
          <Heading level={3} title={n.version} />
          <MarkdownText markdown={n.notes} />
        </div>
      ))}
    </Dialog>
  );
}
