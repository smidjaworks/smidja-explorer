// The groups of the review screen (board 4): one row per tag or conflict,
// under a header per kind of tag, with how sure and on how many files; new
// names in one table with their kind and site. The most files first, and
// "Show more" while there are more. A click or Enter shows a group; among
// new names, Ctrl and a click picks several.

import type { JSX } from "preact";
import { useRef } from "preact/hooks";
import { FOUND_FROM, type FoundFrom, type ReviewGroup } from "../api";
import { KINDS } from "../kinds";
import { focusChosen, headCells, onListKey, type Heading as Column } from "../listview";
import { formatNumber, formatPercent, t } from "../i18n";
import * as review from "../review";
import { Banner, Heading, ListRow, Button, type ListCell } from "../ui";
import { kindName } from "./kindText";
import { ListFind, NoMatch, type FindFilter } from "./ListFind";

/** The name, how sure, how many files. */
const COLUMNS = "minmax(0, 1fr) 44px 44px";
/** A new name: the name as found, its kind, the series proposed with it, its site, how many files. */
const NAME_COLUMNS = "minmax(0, 1fr) 72px minmax(0, 1fr) 72px 44px";

export interface ReviewGroupsProps {
  groups: readonly ReviewGroup[];
  /** The key of the group shown in the middle. */
  chosen: string;
}

/** The groups by the kind of their tag, in the order the first of each comes. */
function byType(groups: readonly ReviewGroup[]): [string, ReviewGroup[]][] {
  const out = new Map<string, ReviewGroup[]>();
  for (const g of groups) out.set(g.type, [...(out.get(g.type) ?? []), g]);
  return [...out];
}

/** The groups read so far, under the find and the headings, and "Show more" while there are more; the arrow keys choose a group. */
export function ReviewGroups({ groups, chosen }: ReviewGroupsProps): JSX.Element {
  const box = useRef<HTMLElement>(null);
  const left = review.total.value - groups.length;
  const names = review.kind.value === "unresolved";
  const at = groups.findIndex((g) => g.key === chosen);
  const onKey = (e: KeyboardEvent): void => {
    if (onListKey(e, groups, at, (g) => void review.choose(g.key))) focusChosen(box.current);
  };
  return (
    <section
      class={`panel dupes__list review__groups${names ? " review__groups--names" : ""}`}
      aria-label={t("review.groups")}
      ref={box}
      onKeyDown={onKey}
    >
      <ReviewFind />
      {groups.length === 0 ? <NoGroup /> : null}
      {names ? <NameRows groups={groups} chosen={chosen} /> : <TagRows groups={groups} chosen={chosen} />}
      {left > 0 ? (
        <span class="dupes__more">
          <Button variant="plain" size="sm" onClick={() => void review.more()}>
            {moreLabel(names, Math.min(left, review.PAGE))}
          </Button>
        </span>
      ) : null}
    </section>
  );
}

/** The find over the groups, with the Kind, Site and Found from filters (no Site for suggestions, which have none of their own). */
function ReviewFind(): JSX.Element {
  const f = review.filtersShown();
  const filters: FindFilter[] = [
    {
      label: t("review.filter.kind"),
      value: f.type,
      options: [
        { value: "", label: t("review.filter.anyKind") },
        ...KINDS.map((k) => ({ value: k, label: kindName(k) })),
      ],
      onChange: (v) => void review.setFilter("type", v),
    },
  ];
  if (review.kind.value !== "suggested") filters.push(siteFilter(f.site));
  filters.push({
    label: t("review.filter.from"),
    value: f.from,
    options: [
      { value: "", label: t("review.filter.anyFrom") },
      ...FOUND_FROM.map((x) => ({ value: x, label: foundFromName(x) })),
    ],
    onChange: (v) => void review.setFilter("from", v),
  });
  return (
    <ListFind
      label={review.kind.value === "unresolved" ? t("review.find.names") : t("review.find")}
      text={review.findShown()}
      onText={review.findText}
      filters={filters}
    />
  );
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

/** Where a group was found from, as the Found from filter names it. */
function foundFromName(from: FoundFrom): string {
  if (from === "sidecar") return t("review.from.sidecar.plain");
  if (from === "keyword") return t("review.from.keyword");
  if (from === "filename") return t("review.from.filename");
  if (from === "download") return t("review.from.download");
  if (from === "tagger") return t("review.from.tagger.any");
  return t("review.from.examples.any");
}

/** Nothing the find and the filters keep: what was looked for, and "Clear the find". */
function NoGroup(): JSX.Element {
  const text = review.findShown().trim();
  return (
    <NoMatch
      icon="tag"
      title={text ? noMatchTitle(text) : t("review.noMatch.filters")}
      {...(text ? { onClear: () => review.findText("") } : {})}
    >
      {t("review.noMatch.body")}
    </NoMatch>
  );
}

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

export interface NameRowsProps {
  groups: readonly ReviewGroup[];
  chosen: string;
}

/** The new names in one table, under its header. */
function NameRows({ groups, chosen }: NameRowsProps): JSX.Element {
  const head = headCells(nameHeadings(), review.nameList, () => void review.relist());
  const waiting = review.counts.value.waiting;
  return (
    <div class="dupes__kind" role="table" aria-label={t("review.kind.names")}>
      {waiting > 0 ? (
        <Banner title={t("review.waiting", { count: waiting })}>
          {t("review.waitingBody", { count: review.CENSUS_MIN })}
        </Banner>
      ) : null}
      <ListRow header columns={NAME_COLUMNS} cells={head} />
      {groups.map((g) => (
        <GroupRow key={g.key} group={g} chosen={g.key === chosen} />
      ))}
    </div>
  );
}

export interface TypeRowsProps {
  type: string;
  groups: readonly ReviewGroup[];
  chosen: string;
}

/** The groups of one kind of tag under their header. */
function TypeRows({ type, groups, chosen }: TypeRowsProps): JSX.Element {
  const name = kindName(type);
  return (
    <div class="dupes__kind" role="table" aria-label={name}>
      <Heading level={4} title={name} count={formatNumber(groups.length)} sticky />
      {groups.map((g) => (
        <GroupRow key={g.key} group={g} chosen={g.key === chosen} />
      ))}
    </div>
  );
}

export interface GroupRowProps {
  group: ReviewGroup;
  /** The group shown in the middle: the row Tab reaches. */
  chosen: boolean;
}

/** One group: its name, how sure and how many files. A click or Enter shows it; Ctrl and a click picks a new name too. */
function GroupRow({ group, chosen }: GroupRowProps): JSX.Element {
  const selected = chosen || review.picked.value.has(group.key);
  const name = review.groupName(group);
  const onClick = (e: MouseEvent): void => void review.choose(group.key, e.ctrlKey);
  const onKeyDown = (e: KeyboardEvent): void => {
    if (e.key !== "Enter" && e.key !== " ") return;
    e.preventDefault();
    void review.choose(group.key, e.ctrlKey);
  };
  return (
    <div
      class="tagman__row"
      tabIndex={chosen ? 0 : -1}
      data-chosen={chosen}
      aria-label={t("review.choose", { name })}
      onClick={onClick}
      onKeyDown={onKeyDown}
    >
      <ListRow
        columns={group.kind === "unresolved" ? NAME_COLUMNS : COLUMNS}
        cells={groupCells(group)}
        selected={selected}
      />
    </div>
  );
}

/** A new name's kind in the list, as board 4 draws it: the kind alone; who stated or guessed it is in the panel. */
const kindCell = (g: ReviewGroup): string => kindName(g.type);

/** The new names' headings: all but the series sort. */
const nameHeadings = (): Column<review.NameSort>[] => [
  { label: t("review.names.head.name"), key: "name" },
  { label: t("review.names.head.kind"), key: "type" },
  { label: t("review.names.head.series") },
  { label: t("review.names.head.site"), key: "site" },
  { label: t("review.names.head.files"), key: "files", first: "descending" },
];

/** The groups of tags' headings: the tag, how sure, how many files. */
const tagHeadings = (): Column<review.GroupSort>[] => [
  { label: t("review.head.tag"), key: "name" },
  { label: t("review.head.score"), key: "score", first: "descending" },
  { label: t("review.head.files"), key: "files", first: "descending" },
];

export interface TagRowsProps {
  groups: readonly ReviewGroup[];
  chosen: string;
}

/** The groups of tags under one row of headings, each kind of tag under its header, sorted within it. */
function TagRows({ groups, chosen }: TagRowsProps): JSX.Element {
  return (
    <>
      <ListRow header columns={COLUMNS} cells={headCells(tagHeadings(), review.tagList, () => void review.relist())} />
      {byType(groups).map(([type, list]) => (
        <TypeRows key={type} type={type} groups={list} chosen={chosen} />
      ))}
    </>
  );
}

/** "No tag matches "xyz"", or name among the new names. */
const noMatchTitle = (text: string): string =>
  review.kind.value === "unresolved" ? t("review.noMatch.names", { text }) : t("review.noMatch", { text });
