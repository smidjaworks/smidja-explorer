import type { JSX } from "preact";
import { useState } from "preact/hooks";
import { t } from "../../../i18n";
import { Button, type ActionState, type ButtonProps } from "../../Button";
import { Dialog } from "../../Dialog";
import { isIconName } from "../../Icon";
import type { BlockEnv } from "../env";
import { pressKey, type Values } from "../host";
import type { ActionItem } from "../types";

/** The Button variant of an action item's variant: secondary is the system's quiet button. */
export function variantOf(item: ActionItem): NonNullable<ButtonProps["variant"]> {
  if (item.variant === "primary" || item.variant === "danger" || item.variant === "plain") return item.variant;
  return "quiet";
}

/** The action a list's or a table's row sends when it is chosen (a click, a double click, Enter): the block's choose, as an item. */
export function chooseItem(block: { choose?: string }): ActionItem | undefined {
  return block.choose === undefined ? undefined : { id: block.choose, label: "" };
}

/** What a component's own button takes of an action item: disabled with its why, busy while it waits. */
export function actionState(item: ActionItem, busy: boolean): ActionState {
  return { disabled: item.disabled === true, busy, ...(item.why ? { reason: item.why } : {}) };
}

/** An action's confirm as its dialog's words, or null when it has none. */
export function confirmOf(item: ActionItem): { title: string; text: string; confirm: string } | null {
  const c = item.confirm;
  if (c === undefined) return null;
  if (typeof c === "string") return { title: item.label, text: c, confirm: item.label };
  return { title: c.title ?? item.label, text: c.text, confirm: c.confirmLabel ?? item.label };
}

/** A press asked for: the item, what it sends, and what it was pressed on. */
interface Asked {
  item: ActionItem;
  values: Values;
  on: string | number | undefined;
}

/** Presses of any action item, each asking its confirm first: the press, and the confirm's dialog while asked. */
export interface Presser {
  pressItem: (item: ActionItem, values?: Values, on?: string | number) => void;
  dialog: JSX.Element | null;
}

/** Sends an action pressed on a thing (a chip's tag, a swatch's colour), unless its control already waits. */
export function sendAction(env: BlockEnv, action: string, values: Values, on?: string | number): void {
  const key = pressKey(action, on);
  if (env.busy.has(key)) return;
  env.press({ action, values, key });
}

/** Sends an item's action, unless it is disabled or its control already waits. */
function send(env: BlockEnv, { item, values, on }: Asked): void {
  if (item.disabled !== true) sendAction(env, item.id, values, on);
}

/** The presses of a block's items (a row's menu, a button's own): a confirm is asked in a Dialog first. */
export function usePresser(env: BlockEnv): Presser {
  const [asked, setAsked] = useState<Asked | null>(null);
  const pressItem = (item: ActionItem, values: Values = {}, on?: string | number): void => {
    if (confirmOf(item) === null) send(env, { item, values, on });
    else setAsked({ item, values, on });
  };
  const ask = asked ? confirmOf(asked.item) : null;
  const dialog =
    asked && ask ? (
      <Dialog
        title={ask.title}
        confirm={ask.confirm}
        cancel={t("ext.action.cancel")}
        onConfirm={() => {
          setAsked(null);
          send(env, asked);
        }}
        onCancel={() => setAsked(null)}
      >
        {ask.text}
      </Dialog>
    ) : null;
  return { pressItem, dialog };
}

/** A press of one action item: whether it waits, the press (its confirm first), and the confirm's dialog while asked. */
export interface ItemPress {
  busy: boolean;
  /** Disabled with its why, busy: what the component's own button takes. */
  state: ActionState;
  press: () => void;
  dialog: JSX.Element | null;
}

/**
 * The press of an action item as a component's own button takes it (Banner's,
 * Status's, EmptyState's): `values` go with it, or are gathered at the press
 * (a form's, checked first: null sends nothing), `on` tells its busy state
 * from another row's. Given the block's presser (a row's actions), its
 * confirm is asked there, outside the rows, and `dialog` is null.
 */
export function useItemPress(
  item: ActionItem,
  env: BlockEnv,
  values: Values | (() => Values | null) = {},
  on?: string | number,
  presser?: Presser,
): ItemPress {
  const own = usePresser(env);
  const { pressItem } = presser ?? own;
  const press = (): void => {
    const sent = typeof values === "function" ? values() : values;
    if (sent !== null) pressItem(item, sent, on);
  };
  const busy = env.busy.has(pressKey(item.id, on));
  return { busy, state: actionState(item, busy), press, dialog: presser ? null : own.dialog };
}

export interface ActionButtonProps {
  item: ActionItem;
  env: BlockEnv;
  /** What the press sends besides the view's ticks: {item} for a row's action; or gathered at the press, null sending nothing (a form's, checked first). */
  values?: Values | (() => Values | null);
  /** The row or thing it is pressed on. */
  on?: string | number;
  /** Default sm. */
  size?: ButtonProps["size"];
  /** The block's presser, for a button inside a row: its confirm is asked outside the rows. */
  presser?: Presser;
}

/** An action item as a Button: its look, its icon, why it is disabled, busy while it waits, its confirm first. */
export function ActionButton({ item, env, values, on, size = "sm", presser }: ActionButtonProps): JSX.Element {
  const { state, press, dialog } = useItemPress(item, env, values, on, presser);
  const icon = item.icon !== undefined && isIconName(item.icon) ? item.icon : undefined;
  const iconOnly = item.iconOnly === true && icon !== undefined;
  return (
    <>
      <Button
        variant={variantOf(item)}
        size={size}
        {...(icon ? { icon } : {})}
        iconOnly={iconOnly}
        {...(iconOnly ? { "aria-label": item.label, title: item.label } : {})}
        {...state}
        onClick={press}
      >
        {item.label}
      </Button>
      {dialog}
    </>
  );
}
