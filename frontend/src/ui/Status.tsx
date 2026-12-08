import type { ComponentChildren, JSX } from "preact";
import { Button } from "./Button";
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
  /** The window's one summary of the background work: a pill at the right of the tab strip. */
  shape?: "pill";
  /** Pill only: on a panel surface. */
  ground?: "raised";
  /** Pill only: makes the words a button that opens the details. */
  onOpen?: () => void;
  /** The state in a word or two. Required: colour never stands alone. */
  children: ComponentChildren;
}

export interface PillShapeProps {
  tone: Tone;
  icon: IconName | undefined;
  action: string | undefined;
  onAction: (() => void) | undefined;
  ground: "raised" | undefined;
  onOpen: (() => void) | undefined;
  children: ComponentChildren;
}

/** The pill: what the background work is doing, with at most one button. */
function PillShape({ tone, icon, action, onAction, ground, onOpen, children }: PillShapeProps): JSX.Element {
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
          <Button size="xs" onClick={() => onAction?.()}>
            {action}
          </Button>
        </span>
      ) : null}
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
  shape,
  ground,
  onOpen,
  children,
}: StatusProps): JSX.Element {
  if (shape === "pill") {
    return (
      <PillShape tone={tone} icon={icon} action={action} onAction={onAction} ground={ground} onOpen={onOpen}>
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
        <Button size="xs" variant="plain" onClick={() => onAction?.()}>
          {action}
        </Button>
      ) : null}
    </span>
  );
}
