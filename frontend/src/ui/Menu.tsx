import type { JSX } from "preact";
import { cx } from "./cx";
import { useTakeFocus } from "./focus";
import { moveFocus } from "./keys";

export interface MenuItem<V extends string | number> {
  /** What onSelect is called with. */
  value: V;
  label: string;
  /** The key that does the same, such as F2. */
  hint?: string;
  /** For an item that destroys something. Put it last. */
  danger?: boolean;
  disabled?: boolean;
  /** The current choice, when the menu chooses among values. */
  active?: boolean;
}

/** An item, or "-" for a divider. */
export type MenuEntry<V extends string | number> = MenuItem<V> | "-";

export interface MenuProps<V extends string | number> {
  items: readonly MenuEntry<V>[];
  onSelect?: (value: V) => void;
  /** Called on Escape. The parent takes the menu away. */
  onClose?: () => void;
  /** Move keyboard focus into the menu when it appears, and back when it goes. */
  autoFocus?: boolean;
  /** What the menu is for. */
  "aria-label"?: string;
}

export interface MenuRowProps<V extends string | number> {
  item: MenuItem<V>;
  /** The one item the Tab key stops at; the arrow keys reach the others. */
  reachable: boolean;
  onSelect: () => void;
}

const ITEM = '[role="menuitem"]:not(:disabled)';

const usable = <V extends string | number>(entry: MenuEntry<V>): boolean => entry !== "-" && !entry.disabled;

/** Where focus starts: the active item, or else the first one that can be chosen. */
function startAt<V extends string | number>(items: readonly MenuEntry<V>[]): number {
  const active = items.findIndex((entry) => entry !== "-" && entry.active === true && usable(entry));
  return active >= 0 ? active : items.findIndex(usable);
}

/** One command or choice of a menu. */
function MenuRow<V extends string | number>({ item, reachable, onSelect }: MenuRowProps<V>): JSX.Element {
  return (
    <button
      type="button"
      role="menuitem"
      class={cx(item.active && "is-active", item.danger && "is-danger") || undefined}
      disabled={item.disabled}
      tabIndex={reachable ? 0 : -1}
      onClick={onSelect}
    >
      <span>{item.label}</span>
      {item.hint ? <kbd>{item.hint}</kbd> : null}
    </button>
  );
}

/**
 * The keys of the menu. They are its own and go no further: the keys of the
 * window (Delete, letters, Ctrl+A) must not act on what lies under an open
 * menu. Escape goes on only when the menu has no onClose to call.
 */
function onKey(event: KeyboardEvent, onClose: (() => void) | undefined): void {
  if (event.key !== "Escape") {
    event.stopPropagation();
    moveFocus(event, ITEM, "vertical");
    return;
  }
  if (!onClose) return;
  event.stopPropagation();
  event.preventDefault();
  onClose();
}

/** A list of commands or choices. Arrow keys, Home and End move; Escape closes. Its keys stay in it. */
export function Menu<V extends string | number>({
  items,
  onSelect,
  onClose,
  autoFocus = false,
  "aria-label": ariaLabel,
}: MenuProps<V>): JSX.Element {
  const menu = useTakeFocus<HTMLDivElement>(autoFocus, (el) => el.querySelector<HTMLElement>('[tabindex="0"]'));
  const start = startAt(items);
  return (
    <div ref={menu} class="ap-menu" role="menu" aria-label={ariaLabel} onKeyDown={(e) => onKey(e, onClose)}>
      {items.map((entry, i) =>
        entry === "-" ? (
          <hr key={i} />
        ) : (
          <MenuRow key={i} item={entry} reachable={i === start} onSelect={() => onSelect?.(entry.value)} />
        ),
      )}
    </div>
  );
}
