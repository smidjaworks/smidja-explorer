import type { ComponentChildren, JSX } from "preact";
import { Button, type ActionState } from "./Button";
import { cx } from "./cx";

export interface BannerProps {
  /** Default info. */
  tone?: "info" | "warn" | "danger";
  /** Label of the one button. */
  action?: string;
  /** Optional bold lead-in. */
  title?: string;
  /** Make the button primary, when it is the one thing to do. */
  primary?: boolean;
  onAction?: () => void;
  /** The button disabled (with its reason) or busy, as Button takes them. */
  actionState?: ActionState;
  /** Adds a plain cross at the end that puts the banner away; the screen remembers it. Only for an info banner: one that waits for an answer has no close. */
  onClose?: () => void;
  /** Names the cross, such as Hide for this folder; its tooltip too. Pass it with onClose. */
  closeLabel?: string;
  /** What happened and what still works. */
  children?: ComponentChildren;
}

/** A message that belongs to one panel and stays until dealt with. */
export function Banner({
  tone = "info",
  action,
  title,
  primary = false,
  onAction,
  actionState,
  onClose,
  closeLabel,
  children,
}: BannerProps): JSX.Element {
  return (
    <div class={cx("ap-banner", tone !== "info" && `ap-banner--${tone}`)} role={tone === "danger" ? "alert" : "status"}>
      <span class="ap-banner__text">
        {title ? <strong>{title} </strong> : null}
        {children}
      </span>
      {action ? (
        <Button size="sm" variant={primary ? "primary" : "quiet"} {...actionState} onClick={() => onAction?.()}>
          {action}
        </Button>
      ) : null}
      {onClose && tone === "info" ? (
        <span class="ap-banner__close">
          <Button
            size="xs"
            variant="plain"
            icon="close"
            iconOnly
            {...(closeLabel ? { "aria-label": closeLabel, title: closeLabel } : {})}
            onClick={onClose}
          />
        </span>
      ) : null}
    </div>
  );
}
