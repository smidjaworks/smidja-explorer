// The sort of a Table kept by the view that draws it, for a list whose
// order is not kept in the settings (those use listview's listState).

import { useState } from "preact/hooks";
import type { SortDir, TableSort } from "./tableSort";

/**
 * The sort of a Table, starting at `start`, and the Table's `onSort`: a
 * press on a column of `keys` sorts by it; one on any other column, such as
 * the actions', changes nothing.
 */
export function useTableSort<K extends string>(
  start: TableSort<K>,
  keys: readonly K[],
): [TableSort<K>, (key: string, dir: SortDir) => void] {
  const [sort, setSort] = useState<TableSort<K>>(start);
  const onSort = (key: string, dir: SortDir): void => {
    const known = keys.find((k) => k === key);
    if (known !== undefined) setSort({ key: known, dir });
  };
  return [sort, onSort];
}
