// Settings › Extensions › Updates (board 210): the updates the sources
// list for what is installed from them, worked out on this computer, with
// what changes in each (and, a press away, the release notes of every
// version since the installed one); each row's Review… opens the update review of
// board 192, Review all one review of them all, and nothing updates
// without it. An update that waits (a newer app, the least level) says
// why. The daily check's switch under them. The only markup written here
// is layout.

import type { JSX } from "preact";
import type { MarketUpdate } from "../api";
import * as x from "../extensions";
import { formatNumber, formatTime, t } from "../i18n";
import * as m from "../market";
import { install, isInstalling } from "../marketinstall";
import * as mu from "../marketupdates";
import * as ra from "../marketreviewall";
import {
  Button,
  Dialog,
  EmptyState,
  ExtensionIcon,
  Heading,
  SettingRow,
  Status,
  Switch,
  Table,
  TabState,
  TrustMark,
  type ListCell,
  type TableColumn,
  type TableRow,
} from "../ui";
import { iconOf } from "./ExtensionParts";
import { MarkdownText } from "./MarkdownText";
import { SourceBanners } from "./MarketParts";
import { changesText, levelText, levelWord } from "./marketText";
import { ReviewAllDialog } from "./MarketReviewAll";
import { RefusedBanner } from "./RefusedBanner";

/** Updates: the switch's state when off, else the table or that all is up to date. */
export function MarketUpdates(): JSX.Element | null {
  const s = m.state.value;
  if (s === null) return null;
  if (!s.on) {
    return (
      <TabState
        state="empty"
        icon="refresh"
        title={t("market.updates.off")}
        action={t("market.reach")}
        onAction={() => void m.switchMarket(true).then(() => mu.checkUpdates())}
      >
        {t("market.updates.off.body")}
      </TabState>
    );
  }
  return <UpdatesList />;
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

/** The daily check (off by default): once a day while the app runs and the marketplace is on. */
function DailySwitch(): JSX.Element {
  return (
    <SettingRow
      title={t("market.daily")}
      hint={t("market.daily.hint")}
      controlId="market-daily"
      control={<Switch checked={m.state.value?.daily ?? false} onChange={(next) => void mu.setDaily(next)} />}
    />
  );
}

/** The head with Review all and Check now, the failing sources, the table or its empty state, and the daily check. */
function UpdatesList(): JSX.Element {
  const u = mu.updates.value;
  const list = (u?.updates ?? []).filter((up) => x.byId(up.id)?.version !== up.version); // one updated since drops out
  const sources = u?.read.sources ?? [];
  const at = mu.checkedMs.value;
  const read = at > 0 ? t("market.updates.read", { time: formatTime(at), count: sources.length }) : "";
  const check = <UpdatesHeadEnd offered={list.filter(mu.offered).length} />;
  return (
    <div class="settings__part">
      <RefusedBanner title={t("market.refused")} error={m.refused.value} onDismiss={m.dismiss} />
      <Heading level={2} title={t("market.segment.updates")} count={formatNumber(list.length)} end={check}>
        {u !== null ? read : ""}
      </Heading>
      <SourceBanners sources={sources} />
      {u === null ? (
        <TabState state="loading" title={t("market.updates.checking")} />
      ) : list.length === 0 ? (
        <EmptyState plain icon="check" title={t("market.updates.none")}>
          {read}
        </EmptyState>
      ) : (
        <UpdatesTable list={list} />
      )}
      <p class="hint">{t("market.updates.note")}</p>
      <DailySwitch />
      <ReviewAllDialog />
      <UpdateNotesDialog />
    </div>
  );
}

type Column = "name" | "from" | "to" | "level" | "what" | "act";

const columns = (): readonly TableColumn<Column>[] => [
  { key: "name", label: t("ext.col.name"), width: "minmax(0, 1fr)" },
  { key: "from", label: t("market.updates.col.installed"), width: "8ch", mono: true },
  { key: "to", label: t("market.updates.col.new"), width: "8ch", mono: true },
  { key: "level", label: t("market.updates.col.level"), width: "minmax(0, 1.1fr)" },
  { key: "what", label: t("market.updates.col.what"), width: "minmax(0, 1.6fr)" },
  { key: "act", label: "", width: "14ch", align: "end" },
];

export interface UpdateActProps {
  u: MarketUpdate;
}

/** Review…, or why the update waits: a newer smidja explorer, or the least level (board 211). */
function UpdateAct({ u }: UpdateActProps): JSX.Element {
  if (u.waits === "app") {
    return (
      <Status tone="warn" detail={t("market.updates.waitsApp.detail", { version: u.version, requires: u.requires })}>
        {t("market.updates.waitsApp")}
      </Status>
    );
  }
  if (u.waits === "level") {
    const least = levelWord(x.list.value?.minLevel ?? "any");
    return (
      <Status
        tone="warn"
        detail={t("market.updates.waitsLevel.detail", { version: u.version, level: levelWord(u.level), least })}
      >
        {t("market.updates.waitsLevel")}
      </Status>
    );
  }
  return (
    <Button size="sm" busy={isInstalling(u.source, u.name)} onClick={() => void install(u.source, u.name, u.version)}>
      {t("market.updates.review")}
    </Button>
  );
}

export interface UpdateNameProps {
  u: MarketUpdate;
}

/** The name and mark of an installed extension, as Installed shows it. */
function UpdateName({ u }: UpdateNameProps): JSX.Element {
  const e = x.byId(u.id);
  return (
    <span class="extensions__name">
      <ExtensionIcon {...(e ? { name: iconOf(e) } : {})} />
      {e ? x.nameOf(e) : x.ownText(u.title, u.id)}
    </span>
  );
}

export interface UpdatesTableProps {
  list: readonly MarketUpdate[];
}

/** What changes: the permissions asked anew in warn, else nothing new asked; and a new key; then What changed when there are notes. */
const changesCell = (u: MarketUpdate): ListCell => ({
  text: u.notes.length > 0 ? <UpdateChanges u={u} /> : changesText(u),
  ...(u.asksMore.length > 0 ? { tone: "warn" as const } : {}),
});

/** The changes in words, and What changed, which opens the release notes since the installed version. */
function UpdateChanges({ u }: UpdateActProps): JSX.Element {
  return (
    <span class="extensions__marks">
      <span>{changesText(u)}</span>
      <Button variant="plain" size="sm" onClick={() => (mu.notesOpen.value = u)}>
        {t("market.updates.notes")}
      </Button>
    </span>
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

/** One row per update; Review… opens its review. */
function UpdatesTable({ list }: UpdatesTableProps): JSX.Element {
  const draw = (u: MarketUpdate): TableRow => {
    const e = x.byId(u.id);
    const level = levelText(u.level, {
      version: u.version,
      key: e?.signer ?? "",
      publisher: e?.publisher ?? { id: "", name: "" },
    });
    return {
      key: u.id,
      cells: [
        { text: <UpdateName u={u} /> },
        { text: u.installed, mono: true },
        { text: u.version, mono: true },
        {
          text: (
            <TrustMark
              level={level.level}
              label={level.label}
              title={level.title}
              detail={level.detail}
              mono={level.level === "signed"}
            />
          ),
        },
        changesCell(u),
        { text: <UpdateAct u={u} /> },
      ],
    };
  };
  return (
    <Table
      aria-label={t("market.segment.updates")}
      columns={columns()}
      rows={list}
      draw={draw}
      onOpen={(u) => {
        if (mu.offered(u)) void install(u.source, u.name, u.version);
      }}
    />
  );
}
