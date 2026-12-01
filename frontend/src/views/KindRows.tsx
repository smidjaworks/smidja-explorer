// Tags grouped by kind (boards 26 and 39, ADR 0049 §10): a row per kind, in
// the kind order, its label at the left and its chips at the right; a kind
// with nothing is left out, and within a kind the tags are by name. No kind
// has a colour: the label says it. The only markup written here is layout.

import type { ComponentChildren, JSX } from "preact";
import { byKind } from "../kinds";
import { kindGroup } from "./kindText";

export interface KindRowsProps<T> {
  items: readonly T[];
  typeOf: (item: T) => string;
  nameOf: (item: T) => string;
  keyOf: (item: T) => string | number;
  /** One item, as a chip. */
  render: (item: T) => ComponentChildren;
}

/** The items under the label of their kind, in the kind order. */
export function KindRows<T>({ items, typeOf, nameOf, keyOf, render }: KindRowsProps<T>): JSX.Element {
  return (
    <div class="kind-rows">
      {byKind(items, typeOf, nameOf).map((g) => (
        <div key={g.kind} class="kind-rows__row" role="group" aria-label={kindGroup(g.kind)}>
          <span class="kind-rows__label">{kindGroup(g.kind)}</span>
          <div class="tag-list">
            {g.items.map((item) => (
              <span key={keyOf(item)} class="kind-rows__item">
                {render(item)}
              </span>
            ))}
          </div>
        </div>
      ))}
    </div>
  );
}
