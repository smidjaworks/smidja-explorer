// The date groups of the open folder (board 30): which there are, the
// switch that shows them, and what a header and Ctrl+Up and Ctrl+Down do.
// The groups are cut by dategroups.ts; this module connects them to the
// state. The positions here count through the files; the selection counts
// through the entries, folders first.

import { computed } from "@preact/signals";
import { dateGroups, groupStart, type DateGroup } from "./dategroups";
import * as ord from "./order";
import * as sel from "./selection";
import { updateSettings } from "./settings";
import * as s from "./state";
import * as boot from "./boot";
import * as sorting from "./sorting";
import * as filtering from "./filtering";

/** A date group with its files, cut from the list once for every drawing of it. */
export interface FileGroup extends DateGroup {
  files: readonly number[];
}

/** The switch "Groups": on until the owner turns it off, for every folder and tab. */
export const groupsOn = (): boolean => boot.info.value?.settings?.dateGroups ?? true;

/** The open folder can be grouped: its first key is a date, and no search orders it by best match. The switch shows only then. */
export const canGroup = (): boolean =>
  ord.isDate(ord.firstShownKey(sorting.order.value, filtering.filter.value.bestMatch, sorting.yourOrder()));

/** Stores the switch; the groups follow once the Go side has it. */
export async function setGroupsOn(on: boolean): Promise<void> {
  await updateSettings({ dateGroups: on });
}

/**
 * The groups of the open folder's files, newest first or oldest first as it
 * is sorted; null when they are not shown. Today is when the list was last
 * cut: a list kept open past midnight keeps its groups until it is listed again.
 */
export const groups = computed<readonly FileGroup[] | null>(() => {
  if (!groupsOn() || !canGroup()) return null;
  const list = s.ids.value;
  const at = s.times.value;
  if (at.size === 0) return null;
  const cut = dateGroups(list.length, (i) => at.get(list[i] ?? -1) ?? 0, new Date());
  return cut.map((g) => ({ ...g, files: list.slice(g.start, g.start + g.count) }));
});

/** A click on a group's header selects its files; with Ctrl they join the selection. */
export function selectGroup(group: DateGroup, add: boolean): void {
  const first = s.dirs().length + group.start;
  const last = first + group.count - 1;
  s.selection.value = add ? sel.addSpan(s.selection.value, first, last) : sel.span(first, last);
}

/** Ctrl+Up (-1) and Ctrl+Down (1): the cursor goes to the first file of the group before or after. */
export function stepGroup(by: -1 | 1): void {
  const shown = groups.value;
  if (!shown) return;
  const folders = s.dirs().length;
  const to = groupStart(shown, s.selection.value.cursor - folders, by);
  if (to !== undefined) s.selection.value = sel.moveTo(s.selection.value, folders + to);
}
