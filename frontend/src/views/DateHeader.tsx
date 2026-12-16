// The header over a date group (board 30): a level 4 Heading,
// sticky in the grid while its group is scrolled, and a button that selects
// the group's files. The views lay the groups out as sections of the grid.

import type { JSX } from "preact";
import type { GroupWhen } from "../dategroups";
import { selectGroup, type FileGroup } from "../grouping";
import { formatMonth, formatNumber, formatYear, t } from "../i18n";
import type { GridSection } from "../ui";
import { Heading } from "../ui";
import type { Item, Measure } from "./sections";

/** A header and the space under it, in px: the strong body line, its padding and the divider, then space-1 for the ring of the row below (ui.css). */
export const GROUP_HEADING = 40;

/** What marks a section as a date group among the sections of a view. */
export const GROUP = "group:";

export interface DateHeaderProps {
  group: FileGroup;
  /** In the details view, whose rows are the rows of a table. */
  table: boolean;
}

/** The name of a group, as the header shows it. */
export function groupName(when: GroupWhen): string {
  switch (when.kind) {
    case "month":
      return t("group.month", { month: formatMonth(when.at) });
    case "year":
      return t("group.year", { year: formatYear(when.at) });
    default:
      return t(`group.${when.kind}`);
  }
}

/** A click on a header selects its group. The list of files must not take it as a click on its empty part. */
function pick(group: FileGroup, event: MouseEvent): void {
  event.stopPropagation();
  selectGroup(group, event.ctrlKey);
}

/** The header of a date group: its name and how many files it holds; a click selects them, Ctrl and a click adds them. */
export function DateHeader({ group, table }: DateHeaderProps): JSX.Element {
  const name = groupName(group.when);
  const header = (
    <Heading
      level={4}
      title={name}
      count={formatNumber(group.count)}
      sticky
      tooltip={t("group.select", { count: group.count, name })}
      onClick={(event) => pick(group, event)}
    />
  );
  if (!table) return header;
  return (
    <div class="group-row" role="row">
      <span role="gridcell">{header}</span>
    </div>
  );
}

/** The files as one section per date group, each under its header, with the measures of the view, or those of each group's files. */
export function groupSections(
  groups: readonly FileGroup[],
  measure: Measure | ((ids: readonly number[]) => Measure),
  table = false,
): GridSection<Item>[] {
  return groups.map((group) => ({
    key: `${GROUP}${group.key}`,
    items: group.files,
    ...(typeof measure === "function" ? measure(group.files) : measure),
    heading: <DateHeader group={group} table={table} />,
    headingHeight: GROUP_HEADING,
    sticky: true,
  }));
}
