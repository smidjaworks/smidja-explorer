// The groups of the review screen (board 4): one row per tag or conflict,
// under a header per kind of tag, with how sure and on how many files; new
// names in one table with their kind and site. The most files first, and
// "Show more" while there are more. Both lists are Tables (board 68). A
// click, Space or Enter shows a group; among new names, Ctrl and a click or
// Ctrl+Space picks several.

import type { JSX } from "preact";
import type { ReviewGroup, ReviewKind } from "../api";
import { kindOrder } from "../kinds";
import { formatList, formatNumber, formatPercent, t } from "../i18n";
import * as review from "../review";
import { Banner, Table, type ListCell, type SortDir, type TableColumn, type TableEmpty, type TableRow } from "../ui";
import { kindName } from "./kindText";
import { ListFind, type FindFilter } from "./ListFind";
import { ShowMore } from "./ShowMore";
import { foundFromOptions } from "./sourceText";

export interface ReviewGroupsProps {
  groups: readonly ReviewGroup[];
  /** The key of the group shown in the middle. */
  chosen: string;
}

/** The groups by the kind of their tag, each kind where its first group comes. */
function byType(groups: readonly ReviewGroup[]): ReviewGroup[][] {
  const out = new Map<string, ReviewGroup[]>();
  for (const g of groups) out.set(g.type, [...(out.get(g.type) ?? []), g]);
  return [...out.values()];
}

/** The groups read so far, under the find and the header, and "Show more" while there are more. */
export function ReviewGroups({ groups, chosen }: ReviewGroupsProps): JSX.Element {
  const left = review.total.value - groups.length;
  const names = review.kind.value === "unresolved";
  return (
    <section
      class={`panel tool__side dupes__list review__groups${names ? " review__groups--names" : ""}`}
      aria-label={t("review.groups")}
    >
      <Arrived />
      <ReviewFind />
      {names ? <NameTable groups={groups} chosen={chosen} /> : <TagTable groups={groups} chosen={chosen} />}
      <ShowMore
        left={left}
        page={review.PAGE}
        label={(count) => moreLabel(names, count)}
        onMore={() => void review.more()}
      />
    </section>
  );
}

/** "40 new suggestions since this list was read." of the kind shown, by kind. */
const arrivedText: Readonly<Record<ReviewKind, (count: number) => string>> = {
  suggested: (count) => t("review.arrived.suggested", { count }),
  unsure: (count) => t("review.arrived.unsure", { count }),
  conflict: (count) => t("review.arrived.conflict", { count }),
  unresolved: (count) => t("review.arrived.unresolved", { count }),
  recheck: (count) => t("review.arrived.recheck", { count }),
};

/** While the list holds still: how many of the kind shown arrived since it was read, and "Show them" (board 4, round C). */
function Arrived(): JSX.Element | null {
  const count = review.arrived.value;
  if (count === 0) return null;
  return (
    <Banner action={t("review.arrived.show", { count })} onAction={() => void review.showArrived()}>
      {arrivedText[review.kind.value](count)}
    </Banner>
  );
}

/** The find over the groups, with the Kind, Site and Found from filters. */
function ReviewFind(): JSX.Element {
  return (
    <ListFind
      scope="review"
      label={review.kind.value === "unresolved" ? t("review.find.names") : t("review.find")}
      text={review.findShown()}
      onText={review.findText}
      filters={reviewFilters()}
    />
  );
}

/** The Kind, Site and Found from filters of the kind shown (no Site for suggestions, which have none of their own). */
function reviewFilters(): FindFilter[] {
  const f = review.filtersShown();
  const filters: FindFilter[] = [
    {
      label: t("review.filter.kind"),
      value: f.type,
      options: [
        { value: "", label: t("review.filter.anyKind") },
        ...kindOrder().map((k) => ({ value: k, label: kindName(k) })),
      ],
      onChange: (v) => void review.setFilter("type", v),
    },
  ];
  if (review.kind.value !== "suggested") filters.push(siteFilter(f.site));
  filters.push({
    label: t("review.filter.from"),
    value: f.from,
    options: foundFromOptions(review.sources.value, f.from),
    onChange: (v) => void review.setFilter("from", v),
  });
  return filters;
}

/** The Site filter: the sites files came from, by their own names. */
function siteFilter(value: string): FindFilter {
  const known = review.sites.value.filter((x) => x.name !== "");
  return {
    label: t("review.filter.site"),
    value,
    options: [
      { value: "", label: t("review.filter.anySite") },
      ...known.map((x) => ({ value: x.site, label: x.name })),
    ],
    onChange: (v) => void review.setFilter("site", v),
  };
}

/** The filters on, each by the words of its button: Found from "Tagger: PixAI v0.9". */
function filtersOn(): string[] {
  return reviewFilters().flatMap((f) => {
    const on = f.value === "" ? undefined : f.options.find((o) => o.value === f.value);
    return on ? [t("review.noMatch.filter", { label: f.label, value: on.label })] : [];
  });
}

/**
 * Nothing the find and the filters keep (board 4, round C): the title says
 * what was looked for, the find's sentence shows only when something is
 * typed, the filters on are named, and the one button clears what is to
 * blame, the find first.
 */
function noGroup(): TableEmpty {
  const text = review.findShown().trim();
  const on = filtersOn();
  const count = on.length;
  const filters = formatList(on);
  if (text === "")
    return {
      title: t("review.noMatch.filters"),
      ...(count > 0 ? { body: t("review.noMatch.on", { count, filters }) } : {}),
      action: t("review.noMatch.clearFilters"),
    };
  return {
    title: noMatchTitle(text),
    body: count > 0 ? t("review.noMatch.bodyOn", { count, filters }) : t("review.noMatch.body"),
    action: t("list.clearFind"),
  };
}

/** The empty list's button: the find goes first, then the filters. */
const clearToBlame = (): void => (review.findShown().trim() !== "" ? review.findText("") : void review.clearFilters());

/** "Show 40 more tags", or names. */
const moreLabel = (names: boolean, count: number): string =>
  names ? t("review.more.names", { count }) : t("review.more", { count });

/** The cells of a group's row: its name, how sure, how many files; a new name's kind and site too. */
export function groupCells(g: ReviewGroup): readonly (string | ListCell)[] {
  const files: ListCell = { text: formatNumber(g.files), mono: true };
  const name = review.groupName(g);
  if (g.kind === "unresolved")
    return [name, kindCell(g), g.series?.[0] ?? "", g.siteName || t("review.site.none"), files];
  return [name, { text: formatPercent(g.score), mono: true }, files];
}

export interface GroupTableProps {
  groups: readonly ReviewGroup[];
  /** The key of the group shown in the middle. */
  chosen: string;
}

/** A group as a row: chosen, or picked with the others among new names. */
const groupRow = (g: ReviewGroup, group?: TableRow["group"]): TableRow => ({
  key: g.key,
  cells: groupCells(g),
  ...(review.picked.value.has(g.key) ? { selected: true } : {}),
  ...(group ? { group } : {}),
});

/** A click, Space, Enter or the arrows show a group; Ctrl and a click or Ctrl+Space picks a new name too. */
const showGroup = (g: ReviewGroup, adding = false): void => void review.choose(g.key, adding);

/** A press on a header sorts the list, and the groups are read again in its order. */
function sortBy<K extends string>(list: { press: (key: K, dir: SortDir) => void }): (key: K, dir: SortDir) => void {
  return (key: K, dir: SortDir): void => {
    list.press(key, dir);
    void review.relist();
  };
}

/** A count's column: at the right in count type, most first. */
const COUNT = { width: "var(--column-count)", align: "end", mono: true, sortable: true, first: "descending" } as const;

/** A new name's columns: all but the series sort; the files at the right. */
const nameColumns = (): TableColumn<review.NameSort | "series">[] => [
  { key: "name", label: t("review.names.head.name"), width: "minmax(0, 1fr)", sortable: true },
  { key: "type", label: t("review.names.head.kind"), width: "var(--column-short)", sortable: true },
  { key: "series", label: t("review.names.head.series"), width: "minmax(0, 1fr)" },
  { key: "site", label: t("review.names.head.site"), width: "var(--column-short)", sortable: true },
  { key: "files", label: t("review.names.head.files"), ...COUNT },
];

/** The new names in one table, the census's note over it. */
function NameTable({ groups, chosen }: GroupTableProps): JSX.Element {
  const waiting = review.counts.value.waiting;
  const sort = sortBy(review.nameList);
  return (
    <>
      {waiting > 0 ? (
        <Banner title={t("review.waiting", { count: waiting })}>
          {t("review.waitingBody", { count: review.CENSUS_MIN })}
        </Banner>
      ) : null}
      <Table
        aria-label={t("review.kind.names")}
        columns={nameColumns()}
        rows={groups}
        draw={(g) => groupRow(g)}
        sort={review.nameList.sort.value}
        onSort={(key, dir) => {
          if (key !== "series") sort(key, dir);
        }}
        chosen={chosen}
        onChoose={showGroup}
        onPick={(picked) => review.pickRun(picked.map((g) => g.key))}
        onOpen={(g) => showGroup(g)}
        empty={noGroup()}
        onEmptyAction={clearToBlame}
      />
    </>
  );
}

/** A new name's kind in the list, as board 4 draws it: the kind alone; who stated or guessed it is in the panel. */
const kindCell = (g: ReviewGroup): string => kindName(g.type);

/** The groups of tags' columns: the tag, how sure, how many files. */
const tagColumns = (): TableColumn<review.GroupSort>[] => [
  { key: "name", label: t("review.head.tag"), width: "minmax(0, 1fr)", sortable: true },
  { key: "score", label: t("review.head.score"), ...COUNT },
  { key: "files", label: t("review.head.files"), ...COUNT },
];

/** The groups of tags under one header, each kind of tag under its heading with its count, sorted within it. */
function TagTable({ groups, chosen }: GroupTableProps): JSX.Element {
  const kinds = byType(groups);
  const rows = kinds.flat();
  const count = new Map(kinds.map((list) => [list[0]?.type ?? "", formatNumber(list.length)]));
  return (
    <Table
      aria-label={t("review.groups")}
      columns={tagColumns()}
      rows={rows}
      draw={(g) => groupRow(g, { key: g.type, title: kindName(g.type), count: count.get(g.type) ?? "" })}
      sort={review.tagList.sort.value}
      onSort={sortBy(review.tagList)}
      chosen={chosen}
      onChoose={showGroup}
      onOpen={(g) => showGroup(g)}
      empty={noGroup()}
      onEmptyAction={clearToBlame}
    />
  );
}

/** "No tag matches "xyz"", or name among the new names. */
const noMatchTitle = (text: string): string =>
  review.kind.value === "unresolved" ? t("review.noMatch.names", { text }) : t("review.noMatch", { text });
