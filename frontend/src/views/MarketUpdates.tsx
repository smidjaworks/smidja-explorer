// Settings › Extensions › Updates (board 210): the updates the sources
// list for what is installed from them, worked out on this computer; each
// row's Review… opens the update review of board 192, nothing updates
// without it. The only markup written here is layout.

import type { JSX } from "preact";
import type { MarketUpdate } from "../api";
import * as x from "../extensions";
import { formatNumber, formatTime, t } from "../i18n";
import * as m from "../market";
import { install, isInstalling } from "../marketinstall";
import * as mu from "../marketupdates";
import {
  Button,
  EmptyState,
  ExtensionIcon,
  Heading,
  Table,
  TabState,
  TrustMark,
  type TableColumn,
  type TableRow,
} from "../ui";
import { iconOf } from "./ExtensionParts";
import { SourceBanners } from "./MarketParts";
import { levelText } from "./marketText";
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

/** The head with Check now, the failing sources, and the table or its empty state. */
function UpdatesList(): JSX.Element {
  const u = mu.updates.value;
  const list = (u?.updates ?? []).filter((up) => x.byId(up.id)?.version !== up.version); // one updated since drops out
  const sources = u?.read.sources ?? [];
  const read = t("market.updates.read", { time: formatTime(mu.checkedMs.value), count: sources.length });
  const check = (
    <Button variant="plain" size="sm" icon="refresh" busy={mu.checking.value} onClick={() => void mu.checkUpdates()}>
      {t("market.updates.check")}
    </Button>
  );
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
    </div>
  );
}

type Column = "name" | "from" | "to" | "level" | "act";

const columns = (): readonly TableColumn<Column>[] => [
  { key: "name", label: t("ext.col.name"), width: "minmax(0, 1fr)" },
  { key: "from", label: t("market.updates.col.installed"), width: "10ch", mono: true },
  { key: "to", label: t("market.updates.col.new"), width: "10ch", mono: true },
  { key: "level", label: t("market.updates.col.level"), width: "minmax(0, 1.1fr)" },
  { key: "act", label: "", width: "12ch", align: "end" },
];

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
        {
          text: (
            <Button
              size="sm"
              busy={isInstalling(u.source, u.name)}
              onClick={() => void install(u.source, u.name, u.version)}
            >
              {t("market.updates.review")}
            </Button>
          ),
        },
      ],
    };
  };
  return (
    <Table
      aria-label={t("market.segment.updates")}
      columns={columns()}
      rows={list}
      draw={draw}
      onOpen={(u) => void install(u.source, u.name, u.version)}
    />
  );
}
