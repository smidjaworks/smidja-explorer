import type { JSX, RefObject } from "preact";
import { useLayoutEffect, useRef, useState } from "preact/hooks";
import { cx } from "./cx";
import { takeFocus, useTakeFocus } from "./focus";
import { FaceCutout } from "./FaceCutout";
import { Icon } from "./Icon";
import { keepKeys, moveFocus, wrapping } from "./keys";
import { placeInside } from "./place";
import type { RelationPicture } from "./RelationList";
import { Swatch } from "./Swatch";

export interface MenuItem<V extends string | number> {
  /** What onSelect is called with. */
  value: V;
  label: string;
  /** The key that does the same, such as F2. */
  hint?: string;
  /** Why a greyed item is greyed ("Switched off in Settings"): muted words at the right in place of the key, never a key. */
  reason?: string;
  /** For an item that destroys something. Put it last. */
  danger?: boolean;
  disabled?: boolean;
  /** Drawn highlighted, and where the focus starts: the command Enter would run, such as Open. */
  active?: boolean;
  /**
   * Makes the item one choice among the menu's values: a `menuitemradio` with `aria-checked`, true on the
   * current one, which is drawn and focused as `active`. Leave out for a command.
   */
  checked?: boolean;
  /** With `checked`: an on/off setting of its own (`menuitemcheckbox`) rather than one of several choices. */
  toggle?: boolean;
  /** A colour as `#rrggbb`, drawn as a small Swatch before the label: a colour offered for the search (board 78). */
  swatch?: string;
  /** A small round picture before the label, such as a tag's in the tag field's list; with only an `icon`, that icon in the same 20 px. */
  picture?: RelationPicture;
  /** The item's tooltip, such as a tag's description's first sentence in the tag field's list (board 111); the label without one, whole where it is cut short. */
  title?: string;
}

/** An item that opens a menu of its own beside it, such as "Add to a collection". */
export interface MenuSubmenu<V extends string | number> {
  label: string;
  /** The entries of its menu; what is chosen there goes to the same onSelect. */
  items: readonly MenuEntry<V>[];
  disabled?: boolean;
  active?: boolean;
}

/** An item, an item with a submenu, or "-" for a divider. */
export type MenuEntry<V extends string | number> = MenuItem<V> | MenuSubmenu<V> | "-";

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

export interface MenuListProps<V extends string | number> extends MenuProps<V> {
  /** A submenu: Left closes it too, it keeps every key, and it opens to the left when the right has no room, higher when its foot has none. */
  onBack?: () => void;
}

export interface MenuRowProps<V extends string | number> {
  item: MenuItem<V>;
  /** The one item the Tab key stops at; the arrow keys reach the others. */
  reachable: boolean;
  onSelect: () => void;
  /** The pointer came onto it: an open submenu of a sibling closes. */
  onHover: () => void;
}

export interface SubmenuRowProps<V extends string | number> {
  item: MenuSubmenu<V>;
  reachable: boolean;
  /** Its submenu while open, else null. */
  open: Opened | null;
  /** Open the submenu; with focus true, move the focus into it. */
  onOpen: (focus: boolean) => void;
  onShut: () => void;
  onSelect: (value: V) => void;
}

/** The open submenu of a menu: which entry, whether the focus went into it, and a count that redraws it. */
export interface Opened {
  at: number;
  focus: boolean;
  turn: number;
}

/** The menu's own items, not those of a submenu inside it. */
const ITEM = [
  ':scope > [role^="menuitem"]:not(:disabled)',
  ':scope > [role="none"] > [role="menuitem"]:not(:disabled)',
].join(", ");

/** The keys that open a submenu and move the focus into it. */
const OPENERS: ReadonlySet<string> = new Set(["ArrowRight", "Enter", " "]);

/** Up and Down move among the items, wrapping at the ends. */
const UP_DOWN = wrapping("vertical");

const usable = <V extends string | number>(entry: MenuEntry<V>): boolean => entry !== "-" && !entry.disabled;

/** Whether an entry is drawn highlighted: the default command, or the current choice. */
const highlighted = <V extends string | number>(entry: MenuItem<V> | MenuSubmenu<V>): boolean =>
  entry.active === true || ("checked" in entry && entry.checked === true);

/** The role of an item: a command, one choice among several, or an on/off setting. */
function roleOf<V extends string | number>(item: MenuItem<V>): "menuitem" | "menuitemradio" | "menuitemcheckbox" {
  if (item.checked === undefined) return "menuitem";
  return item.toggle ? "menuitemcheckbox" : "menuitemradio";
}

/** Where focus starts: the active item or the current choice, or else the first one that can be chosen. */
function startAt<V extends string | number>(items: readonly MenuEntry<V>[]): number {
  const active = items.findIndex((entry) => entry !== "-" && highlighted(entry) && usable(entry));
  return active >= 0 ? active : items.findIndex(usable);
}

/** The next open submenu: hovering an open one leaves it as it is; a key or a click draws it again with the focus in it. */
function reopen(now: Opened | null, at: number, focus: boolean): Opened | null {
  if (now?.at === at && !focus) return now;
  return { at, focus, turn: (now?.turn ?? 0) + 1 };
}

/** Where a submenu goes beside its item: to the left when the right has no room, and moved by `up` px (0 or less) until its foot is in the window. */
interface SubmenuPlace {
  flipped: boolean;
  up: number;
}

/** Measures a submenu as it appears and places it so that all of it is in the window. */
function useSubmenuPlace(menu: RefObject<HTMLElement | null>, sub: boolean): SubmenuPlace {
  const [place, setPlace] = useState<SubmenuPlace>({ flipped: false, up: 0 });
  useLayoutEffect(() => {
    const el = menu.current;
    if (!sub || !el) return;
    const box = el.getBoundingClientRect();
    const room = { width: window.innerWidth, height: window.innerHeight };
    const up = Math.min(0, placeInside({ x: box.left, y: box.top }, box, room).y - box.top);
    setPlace({ flipped: box.right > room.width, up });
  }, []);
  return place;
}

/** One command or choice of a menu. */
function MenuRow<V extends string | number>({ item, reachable, onSelect, onHover }: MenuRowProps<V>): JSX.Element {
  return (
    <button
      type="button"
      role={roleOf(item)}
      aria-checked={item.checked}
      aria-label={item.label}
      aria-description={item.reason ?? item.hint}
      class={
        cx(highlighted(item) && "is-active", item.danger && "is-danger", item.picture && "ap-menu__pictured") ||
        undefined
      }
      disabled={item.disabled}
      title={item.title ?? item.label}
      tabIndex={reachable ? 0 : -1}
      onClick={onSelect}
      onMouseEnter={onHover}
    >
      {item.picture ? <FaceCutout size={20} shape="round" {...item.picture} /> : null}
      {item.swatch ? <Swatch color={item.swatch} size="sm" label={item.label} /> : <span>{item.label}</span>}
      {item.reason ? (
        <span class="ap-menu__reason" aria-hidden="true">
          {item.reason}
        </span>
      ) : item.hint ? (
        <kbd aria-hidden="true">{item.hint}</kbd>
      ) : null}
    </button>
  );
}

/** An item with a chevron that opens its submenu beside it, on hover, Right, Enter, Space or a click. */
function SubmenuRow<V extends string | number>({
  item,
  reachable,
  open,
  onOpen,
  onShut,
  onSelect,
}: SubmenuRowProps<V>): JSX.Element {
  const row = useRef<HTMLButtonElement>(null);
  const back = (): void => {
    onShut();
    takeFocus(row.current);
  };
  const onKeyDown = (event: KeyboardEvent): void => {
    if (!OPENERS.has(event.key)) return;
    event.preventDefault();
    onOpen(true);
  };
  return (
    <div role="none" class="ap-menu__parent">
      <button
        ref={row}
        type="button"
        role="menuitem"
        aria-haspopup="menu"
        aria-expanded={open !== null}
        class={item.active ? "is-active" : undefined}
        disabled={item.disabled}
        tabIndex={reachable ? 0 : -1}
        onClick={() => onOpen(true)}
        onMouseEnter={() => (item.disabled ? undefined : onOpen(false))}
        onKeyDown={onKeyDown}
      >
        <span>{item.label}</span>
        <Icon name="chevron-right" />
      </button>
      {open ? (
        <MenuList
          key={open.turn}
          items={item.items}
          onSelect={onSelect}
          onClose={back}
          onBack={back}
          autoFocus={open.focus}
          aria-label={item.label}
        />
      ) : null}
    </div>
  );
}

/**
 * The keys of the menu. They are its own and go no further: the keys of the
 * window (Delete, letters, Ctrl+A) must not act on what lies under an open
 * menu. Escape goes on only when the menu has no onClose to call; in a
 * submenu, Left closes it as Escape does.
 */
function onKey(event: KeyboardEvent, onClose: (() => void) | undefined, onBack: (() => void) | undefined): void {
  if (event.key === "Tab" && onClose && !onBack) {
    // Tab leaves a menu as Escape does: closed, the focus back where it was, never left open behind it.
    event.stopPropagation();
    event.preventDefault();
    onClose();
    return;
  }
  if (event.key === "ArrowLeft" && onBack) {
    event.stopPropagation();
    event.preventDefault();
    onBack();
    return;
  }
  if (!keepKeys(event, onClose)) moveFocus(event, ITEM, UP_DOWN);
}

/** A menu or a submenu: its entries, at most one submenu open among them. */
function MenuList<V extends string | number>({
  items,
  onSelect,
  onClose,
  onBack,
  autoFocus = false,
  "aria-label": ariaLabel,
}: MenuListProps<V>): JSX.Element {
  const menu = useTakeFocus<HTMLDivElement>(autoFocus, (el) => el.querySelector<HTMLElement>('[tabindex="0"]'));
  const { flipped, up } = useSubmenuPlace(menu, onBack !== undefined);
  const [open, setOpen] = useState<Opened | null>(null);
  const start = startAt(items);
  const select = (value: V): void => onSelect?.(value);
  const entry = (it: MenuEntry<V>, i: number): JSX.Element => {
    if (it === "-") return <hr key={i} />;
    if ("items" in it) {
      return (
        <SubmenuRow
          key={i}
          item={it}
          reachable={i === start}
          open={open?.at === i ? open : null}
          onOpen={(focus) => setOpen((now) => reopen(now, i, focus))}
          onShut={() => setOpen(null)}
          onSelect={select}
        />
      );
    }
    const choose = (): void => select(it.value);
    return <MenuRow key={i} item={it} reachable={i === start} onSelect={choose} onHover={() => setOpen(null)} />;
  };
  return (
    <div
      ref={menu}
      class={cx("ap-menu", onBack && "ap-menu--sub", flipped && "is-flipped")}
      style={up < 0 ? { marginTop: `${up}px` } : undefined}
      role="menu"
      aria-label={ariaLabel}
      onKeyDown={(e) => onKey(e, onClose, onBack)}
    >
      {items.map(entry)}
    </div>
  );
}

/**
 * A list of commands or choices. Arrow keys, Home and End move; Escape
 * closes. An entry with items opens a submenu: Right, Enter or a click moves
 * into it, Left or Escape comes back. Its keys stay in it.
 */
export function Menu<V extends string | number>(props: MenuProps<V>): JSX.Element {
  return <MenuList {...props} />;
}
