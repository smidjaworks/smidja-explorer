// The options of a segmented control whose labels are the catalogue's texts
// under one prefix: `segments(viewModes, "view")` labels "grid" with view.grid.

import { textFor } from "../i18n";
import type { MessageArgs, MessageKey } from "../i18n/catalogue";
import type { SegmentOption } from "../ui";

/** The keys of the catalogue whose text takes no values. */
type PlainKey = { [K in MessageKey]: MessageArgs<K> extends [] ? K : never }[MessageKey];

/** Each value with its label, the text under `prefix.value`. A key the catalogue lacks does not compile. */
export function segments<V extends string, P extends string>(
  values: readonly V[],
  prefix: P & (`${P}.${V}` extends PlainKey ? unknown : never),
): SegmentOption<V>[] {
  return values.map((value) => ({ value, label: textFor(`${prefix}.${value}`) ?? value }));
}
