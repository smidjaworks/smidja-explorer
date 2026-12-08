import type { ComponentChildren, JSX } from "preact";
import { cx } from "./cx";
import { Icon, type IconName } from "./Icon";
import { AppMark, type Ground, PRODUCT_NAME, Wordmark } from "./Wordmark";

export interface TitleBarProps {
  /** The product's name beside the mark; default smidja explorer, as Wordmark. */
  name?: string;
  /** name (default): the mark and the name, a Wordmark xs. mark: the mark alone, the name its tooltip, where the window is too narrow for both. none: neither. */
  brand?: "name" | "mark" | "none";
  /** As Wordmark: dark only on a known dark ground. */
  ground?: Ground;
  /** The window's own items before its buttons: the pills of the work going on and the Tools menu. */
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
 * The window's top bar, drawn in place of the system's (ADR 0022, board 180): the mark and the name and the empty part
 * that drag the window (the caption mark), the window's own items, and minimise, maximise and close with theirs.
 */
export function TitleBar({
  name = PRODUCT_NAME,
  brand = "name",
  ground = "light",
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
    <header class="ap-titlebar" aria-label={ariaLabel}>
      {brand === "none" ? null : (
        <span class="ap-titlebar__brand">
          <Brand brand={brand} name={name} ground={ground} />
        </span>
      )}
      <span class="ap-titlebar__drag" />
      {children === undefined ? null : <span class="ap-titlebar__end">{children}</span>}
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

/** The least window width, in CSS pixels, that keeps the name beside the mark (board 180). */
export const NAME_FITS_FROM = 1000;

/** The brand a window of this width shows: the mark and the name, or below 1,000 px the mark alone. */
export function brandAt(width: number): "name" | "mark" {
  return width < NAME_FITS_FROM ? "mark" : "name";
}
