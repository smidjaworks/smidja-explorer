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

/** A press of an action item: whether it waits, the press (its confirm first), and the confirm's dialog while asked. */
export interface ItemPress {
  busy: boolean;
  press: () => void;
  dialog: JSX.Element | null;
}

/**
 * The press of an action item as a component's own button takes it (Banner's,
 * Status's, EmptyState's, a menu's entry): `values` go with it, `on` tells
 * its busy state from another row's. A disabled or waiting item sends nothing.
 */
export function useItemPress(item: ActionItem, env: BlockEnv, values: Values = {}, on?: string | number): ItemPress {
  const [asking, setAsking] = useState(false);
  const key = pressKey(item.id, on);
  const busy = env.busy.has(key);
  const send = (): void => env.press({ action: item.id, values, key });
  const ask = confirmOf(item);
  const press = (): void => {
    if (busy || item.disabled === true) return;
    if (ask) setAsking(true);
    else send();
  };
  const dialog =
    ask && asking ? (
      <Dialog
        title={ask.title}
        confirm={ask.confirm}
        cancel={t("ext.action.cancel")}
        onConfirm={() => {
          setAsking(false);
          send();
        }}
        onCancel={() => setAsking(false)}
      >
        {ask.text}
      </Dialog>
    ) : null;
  return { busy, press, dialog };
}

export interface ActionButtonProps {
  item: ActionItem;
  env: BlockEnv;
  /** What the press sends besides the view's ticks: {item} for a row's action. */
  values?: Values;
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
