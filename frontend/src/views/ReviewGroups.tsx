// The groups of the review screen (board 4): one row per tag or conflict,
// under a header per kind of tag, with how sure and on how many files; new
// names in one table with their kind and site. The most files first, and
// "Show more" while there are more. A click or Enter shows a group; among
// new names, Ctrl and a click picks several.

import type { JSX } from "preact";
import type { ReviewGroup } from "../api";
import { formatNumber, formatPercent, t } from "../i18n";
import * as review from "../review";
import { Banner, GroupHeader, ListRow, Button, type ListCell } from "../ui";
import { kindName } from "./kindText";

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

/** The groups read so far, and "Show more" while there are more. */
export function ReviewGroups({ groups, chosen }: ReviewGroupsProps): JSX.Element {
  const left = review.total.value - groups.length;
  const names = groups[0]?.kind === "unresolved";
  return (
    <section
      class={`panel dupes__list review__groups${names ? " review__groups--names" : ""}`}
      aria-label={t("review.groups")}
    >
      {names ? (
        <NameRows groups={groups} chosen={chosen} />
      ) : (
        byType(groups).map(([type, list]) => <TypeRows key={type} type={type} groups={list} chosen={chosen} />)
      )}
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
  const head = [
    t("review.names.head.name"),
    t("review.names.head.kind"),
    t("review.names.head.series"),
    t("review.names.head.site"),
    t("review.names.head.files"),
  ];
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
        <GroupRow key={g.key} group={g} selected={g.key === chosen || review.picked.value.has(g.key)} />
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
      <GroupHeader name={name} count={formatNumber(groups.length)} sticky />
      {groups.map((g) => (
        <GroupRow key={g.key} group={g} selected={g.key === chosen || review.picked.value.has(g.key)} />
      ))}
    </div>
  );
}

export interface GroupRowProps {
  group: ReviewGroup;
  selected: boolean;
}

/** One group: its name, how sure and how many files. A click or Enter shows it; Ctrl and a click picks a new name too. */
function GroupRow({ group, selected }: GroupRowProps): JSX.Element {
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
      tabIndex={0}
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
