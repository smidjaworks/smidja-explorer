import type { ComponentChildren, JSX } from "preact";
import { Button, type ActionState } from "./Button";
import { cx, has } from "./cx";
import { Icon, type IconName } from "./Icon";

export type Tone = "ok" | "warn" | "danger" | "idle";

export interface StatusProps {
  /** Colour of the dot. Default idle. */
  tone?: Tone;
  /** Replaces the dot, such as pause or lock, in the tone's colour. */
  icon?: IconName;
  /** A few words after the state, in mute: why, or since when. Inline only. */
  detail?: string;
  /** Label of one small plain button after it, such as Resume. */
  action?: string;
  onAction?: () => void;
  /** The button disabled (with its reason) or busy, as Button takes them. */
  actionState?: ActionState;
  /** The window's one summary of the background work: a pill at the right of the tab strip. */
  shape?: "pill";
  /** Pill only: on a panel surface. */
  ground?: "raised";
  /** Pill only: makes the words a button that opens the details. */
  onOpen?: () => void;
  /** Pill only: a small MenuButton in place of the button, such as Pause with its lengths. Leave out action with it. */
  menu?: ComponentChildren;
  /** The state in a word or two. Required: colour never stands alone. */
  children: ComponentChildren;
}

export interface PillShapeProps {
  tone: Tone;
  icon: IconName | undefined;
  action: string | undefined;
  onAction: (() => void) | undefined;
  actionState: ActionState | undefined;
  ground: "raised" | undefined;
  onOpen: (() => void) | undefined;
  menu: ComponentChildren;
  children: ComponentChildren;
}

/** The pill: what the background work is doing, with at most one button. */
function PillShape({
  tone,
  icon,
  action,
  onAction,
  actionState,
  ground,
  onOpen,
  menu,
  children,
}: PillShapeProps): JSX.Element {
  return (
    <div class={cx("ap-pill", `ap-pill--${tone}`, ground === "raised" && "ap-pill--raised")} role="status">
      {icon ? <Icon name={icon} size={12} /> : null}
      {onOpen ? (
        <button type="button" class="ap-pill__open" onClick={onOpen}>
          {children}
        </button>
      ) : (
        <span>{children}</span>
      )}
      {action ? (
        <span class="ap-pill__action">
          <Button size="xs" {...actionState} onClick={() => onAction?.()}>
            {action}
          </Button>
        </span>
      ) : null}
      {menu === undefined || action ? null : <span class="ap-pill__menu">{menu}</span>}
    </div>
  );
}

/** A state: a coloured dot (or an icon) and a word, an optional detail and one small button; as a pill, the window's summary of the background work. */
export function Status({
  tone = "idle",
  icon,
  detail,
  action,
  onAction,
  actionState,
  shape,
  ground,
  onOpen,
  menu,
  children,
}: StatusProps): JSX.Element {
  if (shape === "pill") {
    return (
      <PillShape
        tone={tone}
        icon={icon}
        action={action}
        onAction={onAction}
        actionState={actionState}
        ground={ground}
        onOpen={onOpen}
        menu={menu}
      >
        {children}
      </PillShape>
    );
  }
  return (
    <span class={cx("ap-status", `ap-status--${tone}`, icon && "ap-status--icon")}>
      {icon ? <Icon name={icon} size={12} /> : <i aria-hidden />}
      <span>{children}</span>
      {has(detail) ? <span class="ap-status__detail">{detail}</span> : null}
      {action ? (
        <Button size="xs" variant="plain" {...actionState} onClick={() => onAction?.()}>
          {action}
        </Button>
      ) : null}
    </span>
  );
}
