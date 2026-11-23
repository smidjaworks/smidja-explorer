import type { ComponentChildren } from "preact";
import { Button } from "./Button";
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
  /** What happened and what still works. */
  children?: ComponentChildren;
}

export function Banner({ tone = "info", action, title, primary, onAction, children }: BannerProps) {
  return (
    <div class={cx("ap-banner", tone !== "info" && `ap-banner--${tone}`)} role={tone === "danger" ? "alert" : "status"}>
      <span class="ap-banner__text">
        {title ? <strong>{title} </strong> : null}
        {children}
      </span>
      {action ? (
        <Button size="sm" variant={primary ? "primary" : "quiet"} onClick={() => onAction?.()}>
          {action}
        </Button>
      ) : null}
    </div>
  );
}
