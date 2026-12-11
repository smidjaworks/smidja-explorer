// An extension's versions on its page (board 208): each with its date, its
// own level and its size; Install on a row opens that version's review.

import type { JSX } from "preact";
import type { MarketItemDetails, MarketVersion } from "../api";
import { formatDate, formatNumber, formatSize, t } from "../i18n";
import { install } from "../marketinstall";
import { Heading, Table, TrustMark, type TableColumn, type TableRow } from "../ui";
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

/** The versions' Table; Enter or a double click on one that fits opens its review. */
export function MarketVersions({ i }: MarketVersionsProps): JSX.Element {
  const draw = (v: MarketVersion): TableRow => {
    const level = levelText(v.level, { version: v.version, key: v.key, publisher: i.publisher });
    return {
      key: v.version,
      ...(v.fits ? {} : { muted: true }),
      cells: [
        { text: v.version, mono: true },
        v.publishedMs > 0 ? formatDate(v.publishedMs) : "",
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
        { text: formatSize(v.size), mono: true },
      ],
    };
  };
  return (
    <>
      <Heading level={2} title={t("market.versions")} count={formatNumber(i.versions.length)}>
        {t("market.versions.lead")}
      </Heading>
      <Table
        aria-label={t("market.versions.label")}
        columns={columns()}
        rows={i.versions}
        draw={draw}
        onOpen={(v) => {
          if (v.fits && v.version !== i.installed) void install(i.source, i.name, v.version);
        }}
      />
    </>
  );
}
