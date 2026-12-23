// An extension's versions on its page (board 208): each with its date, its
// own level and its size, and those its source revoked with the reason and
// when (board 211); Install on a row opens that version's review. Under
// them, What changed: each version's release notes, the one offered open.

import type { JSX } from "preact";
import type { MarketItemDetails, MarketVersion } from "../api";
import { formatDate, formatNumber, formatSize, t } from "../i18n";
import { install, installing } from "../marketinstall";
import { isTaken } from "../marketstate";
import { Disclosure, Heading, Table, TrustMark, type TableColumn, type TableRow } from "../ui";
import { MarkdownText } from "./MarkdownText";
import { levelText } from "./marketText";

type Column = "version" | "date" | "level" | "size";

const columns = (): readonly TableColumn<Column>[] => [
  { key: "version", label: t("market.version.version"), width: "10ch", mono: true },
  { key: "date", label: t("market.version.date"), width: "12ch" },
  { key: "level", label: t("market.version.level"), width: "minmax(0, 1.2fr)" },
  { key: "size", label: t("market.version.size"), width: "9ch", align: "end", mono: true },
];

export interface MarketVersionsProps {
  i: MarketItemDetails;
}

export interface VersionLevelProps {
  v: MarketVersion;
  i: MarketItemDetails;
}

/** A version's level: its own, or Revoked with the source's reason (board 211); below the least level, said in its title. */
function VersionLevel({ v, i }: VersionLevelProps): JSX.Element {
  if (v.revoked !== "") {
    return <TrustMark level="revoked" label={t("ext.trust.revoked")} title={v.revoked} detail={v.revoked} />;
  }
  const level = levelText(v.level, { version: v.version, key: v.key, publisher: i.publisher });
  return (
    <TrustMark
      level={level.level}
      label={level.label}
      title={v.belowLevel ? t("market.version.belowLevel") : level.title}
      detail={level.detail}
      mono={level.level === "signed"}
    />
  );
}

/** Whether a version can be reviewed from its row: it fits, is listed, is not the one installed and not below the least level, and no other publisher's extension has its ID. */
const reviewable = (v: MarketVersion, i: MarketItemDetails): boolean =>
  v.fits && v.revoked === "" && !v.belowLevel && v.version !== i.installed && !isTaken(i);

/** The versions' Table; Enter or a double click on one that can be reviewed opens its review; a revoked one shows its reason. */
export function MarketVersions({ i }: MarketVersionsProps): JSX.Element {
  const draw = (v: MarketVersion): TableRow => {
    const when = v.revoked !== "" ? v.revokedMs : v.publishedMs;
    return {
      key: v.version,
      ...(v.fits && v.revoked === "" ? {} : { muted: true }),
      ...(v.revoked !== "" ? { tone: "danger" as const } : {}),
      cells: [
        { text: v.version, mono: true },
        when > 0 ? formatDate(when) : "",
        { text: <VersionLevel v={v} i={i} /> },
        { text: v.size > 0 ? formatSize(v.size) : "", mono: true },
      ],
    };
  };
  return (
    <>
      <Heading level={2} title={t("market.versions")} count={formatNumber(i.versions.length)}>
        {t("market.versions.lead")}
      </Heading>
      {installing.value !== null ? <p class="hint">{t("market.oneAtATime")}</p> : null}
      <Table
        aria-label={t("market.versions.label")}
        columns={columns()}
        rows={i.versions}
        draw={draw}
        onOpen={(v) => {
          if (reviewable(v, i) && installing.value === null) void install(i.source, i.name, v.version);
        }}
      />
      <VersionNotes i={i} />
    </>
  );
}

/** What changed: one fold per version with release notes, highest first, the one offered open; nothing when none has any. */
function VersionNotes({ i }: MarketVersionsProps): JSX.Element | null {
  const noted = i.versions.filter((v) => v.notes !== "");
  if (noted.length === 0) return null;
  return (
    <>
      <Heading level={2} title={t("market.versions.notes")} count={formatNumber(noted.length)} />
      {noted.map((v) => (
        <Disclosure
          key={v.version}
          level={3}
          look="panel"
          title={v.version}
          summary={v.publishedMs > 0 ? formatDate(v.publishedMs) : ""}
          defaultOpen={v.version === i.version}
        >
          <MarkdownText markdown={v.notes} />
        </Disclosure>
      ))}
    </>
  );
}
