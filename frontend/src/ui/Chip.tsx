import type { ComponentChildren, JSX } from "preact";
import { cx, has } from "./cx";
import { Icon, type IconName } from "./Icon";
import { Swatch } from "./Swatch";

export interface ChipProps {
  /** Default tag (confirmed by a person). */
  variant?: "tag" | "suggested" | "filter" | "excluded";
  /** How sure the suggestion is, already formatted (87%); shown on a suggested tag. */
  confidence?: string;
  /** How many images carry the tag. */
  count?: string;
  /** For a suggestion below the review threshold. */
  muted?: boolean;
  /** Makes the name a press: a click, Enter or Space. The chip is then one stop for Tab: Backspace on the press does what the cross does; Delete does not. */
  onClick?: () => void;
  /** Names the press when the name alone does not say what it does; its tooltip too. */
  pressLabel?: string;
  /** What a press does, drawn after the name in mute (text on hover and focus): check confirms, plus puts on all, search filters. Pass it with onClick and pressLabel. */
  pressIcon?: Extract<IconName, "check" | "plus" | "search">;
  /** Adds the remove button. */
  onRemove?: () => void;
  /** Names the remove button. Pass it with onRemove. */
  removeLabel?: string;
  /** A right click, such as for the menu of the tag. */
  onContextMenu?: (event: MouseEvent) => void;
  /** The tag's kind in words, before the name in mute, where tags of several kinds are mixed. Never a colour. */
  kind?: string;
  /** A colour as `#rrggbb`: a 12px Swatch before the name, for a colour in the search line. */
  swatch?: string;
  /** A warning mark before the name: something about the tag waits for the owner's answer. */
  warning?: boolean;
  /** What the mark means, in words: its tooltip and accessible name. Pass it with warning. */
  warningLabel?: string;
  /** The chip's tooltip: where the tag or name came from. */
  title?: string;
  /** Adds a menu button (a small chevron) after the name; the screen opens its Menu. On a press, Shift+F10 or the menu key opens it too. */
  onMenu?: () => void;
  /** Names the menu button. Pass it with onMenu. */
  menuLabel?: string;
  /** The menu is open. */
  menuOpen?: boolean;
  /** Cut the name with an ellipsis to the width the chip is given, as on a tile's tags; give the full name as `title`. */
  truncate?: boolean;
  /** The tag name. */
  children?: ComponentChildren;
}

export interface ChipPressProps {
  label: string | undefined;
  icon: IconName | undefined;
  onClick: () => void;
  onRemove: (() => void) | undefined;
  onMenu: (() => void) | undefined;
  children: ComponentChildren;
}

/** The name of a pressable chip as one button; Backspace on it does what the cross does, Shift+F10 or the menu key opens its menu. */
function ChipPress({ label, icon, onClick, onRemove, onMenu, children }: ChipPressProps): JSX.Element {
  const onKeyDown = (event: KeyboardEvent): void => {
    if (event.key === "Backspace" && onRemove) {
      event.preventDefault();
      onRemove();
    } else if ((event.key === "ContextMenu" || (event.shiftKey && event.key === "F10")) && onMenu) {
      event.preventDefault();
      onMenu();
    }
  };
  return (
    <button
      type="button"
      class="ap-chip__press"
      aria-label={label}
      title={icon ? label : undefined}
      onClick={onClick}
      onKeyDown={onKeyDown}
    >
      {children}
      {icon ? (
        <span class="ap-chip__act" aria-hidden="true">
          <Icon name={icon} size={12} />
        </span>
      ) : null}
    </button>
  );
}

export interface ChipMarkProps {
  label: string | undefined;
}

/** The warning mark, in warn, named by what it means. */
function ChipMark({ label }: ChipMarkProps): JSX.Element {
  return (
    <span class="ap-chip__warn" title={label}>
      <Icon name="alert" size={12} {...(label ? { label } : {})} />
    </span>
  );
}

export interface ChipMenuButtonProps {
  label: string | undefined;
  open: boolean;
  /** The chip is pressable: the button is left out of Tab, the press opens the menu by key. */
  pressable: boolean;
  onMenu: () => void;
}

/** The small chevron that opens the chip's menu. */
function ChipMenuButton({ label, open, pressable, onMenu }: ChipMenuButtonProps): JSX.Element {
  return (
    <button
      type="button"
      class="ap-chip__menu"
      aria-label={label}
      aria-haspopup="menu"
      aria-expanded={open}
      tabIndex={pressable ? -1 : undefined}
      onClick={onMenu}
    >
      <Icon name="chevron-down" size={10} />
    </button>
  );
}

export interface ChipBodyProps {
  kind: string | undefined;
  warning: boolean;
  warningLabel: string | undefined;
  swatch: string | undefined;
  count: string | undefined;
  confidence: string | undefined;
  truncate: boolean;
  children: ComponentChildren;
}

/** What the chip shows: its kind, the warning mark, the swatch, the name, then the count and the confidence. */
function ChipBody({
  kind,
  warning,
  warningLabel,
  swatch,
  count,
  confidence,
  truncate,
  children,
}: ChipBodyProps): JSX.Element {
  return (
    <>
      {has(kind) ? <span class="ap-chip__kind">{kind}</span> : null}
      {warning ? <ChipMark label={warningLabel} /> : null}
      {has(swatch) ? <Swatch color={swatch} size="xs" /> : null}
      {truncate ? <span class="ap-chip__name">{children}</span> : children}
      {has(count) ? <span class="ap-chip__conf">{count}</span> : null}
      {has(confidence) ? <span class="ap-chip__conf">{confidence}</span> : null}
    </>
  );
}

export interface ChipRemoveProps {
  label: string | undefined;
  /** The chip is pressable: the cross is left out of Tab, Backspace on the press removes. */
  pressable: boolean;
  onRemove: () => void;
}

/** The cross that takes the chip off. */
function ChipRemove({ label, pressable, onRemove }: ChipRemoveProps): JSX.Element {
  return (
    <button
      type="button"
      class="ap-chip__x"
      aria-label={label}
      tabIndex={pressable ? -1 : undefined}
      onClick={onRemove}
    >
      <Icon name="close" size={10} />
    </button>
  );
}

/** A tag, or a filter built from one. */
export function Chip({
  variant = "tag",
  confidence,
  count,
  muted = false,
  onClick,
  pressLabel,
  pressIcon,
  onRemove,
  removeLabel,
  onContextMenu,
  kind,
  swatch,
  warning = false,
  warningLabel,
  title,
  onMenu,
  menuLabel,
  menuOpen = false,
  truncate = false,
  children,
}: ChipProps): JSX.Element {
  const body = (
    <ChipBody {...{ kind, warning, warningLabel, swatch, count, confidence, truncate }}>{children}</ChipBody>
  );
  const pressable = onClick !== undefined;
  return (
    <span
      class={cx(
        "ap-chip",
        `ap-chip--${variant}`,
        truncate && "ap-chip--truncate",
        muted && "is-muted",
        pressable && "is-pressable",
        warning && "has-warning",
      )}
      title={title}
      onContextMenu={onContextMenu}
    >
      {onClick ? (
        <ChipPress label={pressLabel} icon={pressIcon} onClick={onClick} onRemove={onRemove} onMenu={onMenu}>
          {body}
        </ChipPress>
      ) : (
        body
      )}
      {onMenu ? <ChipMenuButton label={menuLabel} open={menuOpen} pressable={pressable} onMenu={onMenu} /> : null}
      {onRemove ? <ChipRemove label={removeLabel} pressable={pressable} onRemove={onRemove} /> : null}
    </span>
  );
}
