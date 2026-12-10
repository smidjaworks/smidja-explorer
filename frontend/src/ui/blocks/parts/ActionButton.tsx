import type { JSX } from "preact";
import { useState } from "preact/hooks";
import { t } from "../../../i18n";
import { Button, type ButtonProps } from "../../Button";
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

/** Sends an item's action, unless it is disabled or its control already waits. */
function send(env: BlockEnv, { item, values, on }: Asked): void {
  const key = pressKey(item.id, on);
  if (item.disabled === true || env.busy.has(key)) return;
  env.press({ action: item.id, values, key });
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
  press: () => void;
  dialog: JSX.Element | null;
}

/**
 * The press of an action item as a component's own button takes it (Banner's,
 * Status's, EmptyState's): `values` go with it, or are gathered at the press
 * (a form's, checked first: null sends nothing), `on` tells its busy state
 * from another row's.
 */
export function useItemPress(
  item: ActionItem,
  env: BlockEnv,
  values: Values | (() => Values | null) = {},
  on?: string | number,
): ItemPress {
  const { pressItem, dialog } = usePresser(env);
  const press = (): void => {
    const sent = typeof values === "function" ? values() : values;
    if (sent !== null) pressItem(item, sent, on);
  };
  return { busy: env.busy.has(pressKey(item.id, on)), press, dialog };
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
}

/** An action item as a Button: its look, its icon, why it is disabled, busy while it waits, its confirm first. */
export function ActionButton({ item, env, values, on, size = "sm" }: ActionButtonProps): JSX.Element {
  const { busy, press, dialog } = useItemPress(item, env, values, on);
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
        disabled={item.disabled === true}
        {...(item.why ? { reason: item.why } : {})}
        busy={busy}
        onClick={press}
      >
        {item.label}
      </Button>
      {dialog}
    </>
  );
}
