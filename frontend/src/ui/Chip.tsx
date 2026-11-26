import type { ComponentChildren, JSX } from "preact";
import { cx, has } from "./cx";
import { Icon } from "./Icon";

export interface ChipProps {
  /** Default tag (confirmed by a person). */
  variant?: "tag" | "suggested" | "filter" | "excluded";
  /** How sure the suggestion is, already formatted (87%); shown on a suggested tag. */
  confidence?: string;
  /** How many images carry the tag. */
  count?: string | number;
  /** For a suggestion below the review threshold. */
  muted?: boolean;
  /** Makes the name a press: a click, Enter or Space. The chip is then one stop for Tab: Backspace on the press does what the cross does; Delete does not. */
  onClick?: () => void;
  /** Names the press when the name alone does not say what it does. */
  pressLabel?: string;
  /** Adds the remove button. */
  onRemove?: () => void;
  /** Names the remove button. Pass it with onRemove. */
  removeLabel?: string;
  /** A right click, such as for the menu of the tag. */
  onContextMenu?: (event: MouseEvent) => void;
  /** The tag name. */
  children?: ComponentChildren;
}

export interface ChipPressProps {
  label: string | undefined;
  onClick: () => void;
  onRemove: (() => void) | undefined;
  children: ComponentChildren;
}

/** The name of a pressable chip as one button; Backspace on it does what the cross does. */
function ChipPress({ label, onClick, onRemove, children }: ChipPressProps): JSX.Element {
  const onKeyDown = (event: KeyboardEvent): void => {
    if (event.key !== "Backspace" || !onRemove) return;
    event.preventDefault();
    onRemove();
  };
  return (
    <button type="button" class="ap-chip__press" aria-label={label} onClick={onClick} onKeyDown={onKeyDown}>
      {children}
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
  onRemove,
  removeLabel,
  onContextMenu,
  children,
}: ChipProps): JSX.Element {
  const body = (
    <>
      {children}
      {has(count) ? <span class="ap-chip__conf">{count}</span> : null}
      {has(confidence) ? <span class="ap-chip__conf">{confidence}</span> : null}
    </>
  );
  return (
    <span
      class={cx("ap-chip", `ap-chip--${variant}`, muted && "is-muted", onClick && "is-pressable")}
      onContextMenu={onContextMenu}
    >
      {onClick ? (
        <ChipPress label={pressLabel} onClick={onClick} onRemove={onRemove}>
          {body}
        </ChipPress>
      ) : (
        body
      )}
      {onRemove ? (
        <button
          type="button"
          class="ap-chip__x"
          aria-label={removeLabel}
          tabIndex={onClick ? -1 : undefined}
          onClick={onRemove}
        >
          <Icon name="close" size={10} />
        </button>
      ) : null}
    </span>
  );
}
