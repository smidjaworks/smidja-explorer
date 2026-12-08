import type { ComponentChildren, JSX } from "preact";
import { cx } from "./cx";
import { Icon, type IconName } from "./Icon";
import { AppMark, type Ground, PRODUCT_NAME, Wordmark } from "./Wordmark";

export interface TitleBarProps {
  /** The product's name beside the mark; default smidja explorer, as Wordmark. */
  name?: string;
  /** mark: the mark alone, the name its tooltip and accessible name; the window's use, with tabs. name (default): the mark and the name, a Wordmark xs, for a bar of its own. none: neither. */
  brand?: "name" | "mark" | "none";
  /** As Wordmark: dark only on a known dark ground. */
  ground?: Ground;
  /** The tabs (a Tabs with fit shrink, and +) on the bar's own line after the mark: the window's one row. They shrink, then scroll, before the empty part after them falls under caption-drag. */
  tabs?: ComponentChildren;
  /** The window's own items before its buttons: the pills of the work going on and the Tools menu, at the right end of an area at least caption-end wide when the tabs share the line. */
  children?: ComponentChildren;
  /** Names the minimise button. */
  minimiseLabel: string;
  /** Names the maximise button while the window is not maximised. */
  maximiseLabel: string;
  /** Whether the window is maximised: the middle button is then Restore, its face two boxes. */
  maximised?: boolean;
  /** Names the middle button while the window is maximised. */
  restoreLabel: string;
  /** Names the close button. */
  closeLabel: string;
  onMinimise: () => void;
  /** Maximise, or restore a maximised window. */
  onMaximise: () => void;
  onClose: () => void;
  /** What the bar is: Window. */
  "aria-label"?: string;
}

/** One of the window's three buttons: its icon, its class with the mark Windows reads, its size. */
export interface CaptionButton {
  icon: IconName;
  mark: string;
  size: number;
}

const MINIMISE: CaptionButton = { icon: "minimise", mark: "ap-titlebar__btn--min", size: 16 };
const MAXIMISE: CaptionButton = { icon: "maximise", mark: "ap-titlebar__btn--max", size: 16 };
const RESTORE: CaptionButton = { icon: "restore", mark: "ap-titlebar__btn--max", size: 16 };
const CLOSE: CaptionButton = { icon: "close", mark: "ap-titlebar__btn--close", size: 12 };

export interface BrandProps {
  brand: "name" | "mark";
  name: string;
  ground: Ground;
}

/** The mark and the name, or the mark alone with the name as its tooltip. */
function Brand({ brand, name, ground }: BrandProps): JSX.Element {
  if (brand === "name") return <Wordmark size="xs" name={name} ground={ground} />;
  return (
    <span class="ap-wordmark ap-wordmark--xs" title={name}>
      <span class="ap-wordmark__mark" role="img" aria-label={name}>
        <AppMark ground={ground} />
      </span>
    </span>
  );
}

export interface WindowButtonProps {
  button: CaptionButton;
  label: string;
  onClick: () => void;
}

/** One of minimise, maximise and close, marked so that Windows treats it as its own. */
function WindowButton({ button, label, onClick }: WindowButtonProps): JSX.Element {
  return (
    <button type="button" class={cx("ap-titlebar__btn", button.mark)} aria-label={label} onClick={onClick}>
      <Icon name={button.icon} size={button.size} />
    </button>
  );
}

/**
 * The window's top, drawn in place of the system's title bar (ADR 0022, board 180). In the window one row: the mark
 * (its tooltip the name), the tabs, the empty part that drags the window (the caption mark, at least caption-drag),
 * the window's own items at the right end of an area at least caption-end wide, whose empty part drags too, and
 * minimise, maximise and close with their marks. The mark alone carries no mark, so its tooltip shows.
 */
export function TitleBar({
  name = PRODUCT_NAME,
  brand = "name",
  ground = "light",
  tabs,
  children,
  minimiseLabel,
  maximiseLabel,
  maximised = false,
  restoreLabel,
  closeLabel,
  onMinimise,
  onMaximise,
  onClose,
  "aria-label": ariaLabel,
}: TitleBarProps): JSX.Element {
  return (
    <header class={cx("ap-titlebar", tabs !== undefined && "ap-titlebar--tabs")} aria-label={ariaLabel}>
      {brand === "none" ? null : (
        <span class={`ap-titlebar__brand ap-titlebar__brand--${brand}`}>
          <Brand brand={brand} name={name} ground={ground} />
        </span>
      )}
      {tabs === undefined ? null : <span class="ap-titlebar__tabs">{tabs}</span>}
      <span class="ap-titlebar__drag" />
      {children === undefined ? null : (
        <span class="ap-titlebar__end">
          <span class="ap-titlebar__fill" />
          {children}
        </span>
      )}
      <span class="ap-titlebar__buttons">
        <WindowButton button={MINIMISE} label={minimiseLabel} onClick={onMinimise} />
        <WindowButton
          button={maximised ? RESTORE : MAXIMISE}
          label={maximised ? restoreLabel : maximiseLabel}
          onClick={onMaximise}
        />
        <WindowButton button={CLOSE} label={closeLabel} onClick={onClose} />
      </span>
    </header>
  );
}
