import type { JSX } from "preact";
import type { ButtonProps } from "../../Button";
import type { BlockEnv } from "../env";
import type { ActionItem } from "../types";
import { ActionButton, type Presser } from "./ActionButton";

export interface RowActionsProps {
  items: readonly ActionItem[];
  env: BlockEnv;
  /** The row's id: sent as {"item"}, and what tells its busy state from another row's. */
  on: string;
  /** The block's presser: a confirm is asked outside the rows. */
  presser: Presser;
  /** Default sm. */
  size?: ButtonProps["size"];
}

/** Stops a click at the actions, so the row under them is not chosen or opened. */
const keep = (event: Event): void => event.stopPropagation();

/** A row's action buttons (a list's, a table's icon actions): each sends {"item"}; their clicks stay out of the row. */
export function RowActions({ items, env, on, presser, size = "sm" }: RowActionsProps): JSX.Element {
  return (
    <span class="xb-row" onClick={keep} onDblClick={keep}>
      {items.map((a) => (
        <ActionButton key={a.id} item={a} env={env} values={{ item: on }} on={on} size={size} presser={presser} />
      ))}
    </span>
  );
}
