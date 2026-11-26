// The groups of the review screen (board 4): one row per tag, conflict or
// new name, under a header per kind of tag, the most files first, and
// "Show more" while there are more. A click or Enter shows a group; among
// new names, Ctrl and a click picks several.

import type { JSX } from "preact";
import type { ReviewGroup } from "../api";
import { formatNumber, t } from "../i18n";
import * as review from "../review";
import { GroupHeader, ListRow, Button } from "../ui";
import { kindName } from "./TagField";

/** The name, how many files. Every row shares them. */
const COLUMNS = "minmax(0, 1fr) 56px";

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
  return (
    <section class="panel dupes__list review__groups" aria-label={t("review.groups")}>
      {byType(groups).map(([type, list]) => (
        <TypeRows key={type} type={type} groups={list} chosen={chosen} />
      ))}
      {left > 0 ? (
        <span class="dupes__more">
          <Button variant="plain" size="sm" onClick={() => void review.more()}>
            {t("review.more", { count: Math.min(left, review.PAGE) })}
          </Button>
        </span>
      ) : null}
    </section>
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

/** One group: its name and how many files. A click or Enter shows it; Ctrl and a click picks a new name too. */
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
      <ListRow columns={COLUMNS} cells={[name, { text: formatNumber(group.files), mono: true }]} selected={selected} />
    </div>
  );
}
