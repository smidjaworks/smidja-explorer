import type { JSX } from "preact";
import { useId } from "preact/hooks";
import { cx } from "./cx";
import { useDrop } from "./drop";
import { Icon } from "./Icon";
import { moveFocus, wrapping } from "./keys";

export interface TabItem<V extends string | number> {
  /** What tells this tab from the others; two tabs may share a label. */
  value: V;
  label: string;
  /** Makes the tab a place things can be dropped on. */
  drop?: TabDrop;
}

/** A tab that takes drops: the attributes that mark it, and the drag handlers. */
export interface TabDrop {
  /** Attributes put on the tab, such as data-* marks for the window's file drop; while Wails marks it, it is over. */
  attributes: Readonly<Record<string, string>>;
  /** Something it takes is held over it: drawn as a DropTarget. */
  over?: boolean;
  onDragOver: (event: DragEvent) => void;
  onDragLeave: (event: DragEvent) => void;
  onDrop: (event: DragEvent) => void;
}

export interface TabsProps<V extends string | number> {
  /** The tabs, left to right. */
  items: readonly TabItem<V>[];
  /** The active tab. The parent keeps it. */
  value: V;
  /** Called on a click or Enter on a tab, also on the active one. */
  onChange?: (value: V) => void;
  /** Adds the close button to every tab, and closes a tab on a middle click. Without it no tab can be closed. */
  onClose?: (value: V) => void;
  /** Names a tab's close button by the tab's label, such as "Close Refs". Pass it with onClose. */
  closeLabel?: (label: string) => string;
  /** Adds the plus button at the end. */
  onNew?: () => void;
  /** Names the plus button. Pass it with onNew. */
  newLabel?: string;
  /** What the tabs are. */
  "aria-label"?: string;
  /**
   * Past the width of the strip: `wrap` (default) puts the tabs on a second line; `shrink` narrows them to `tab-min`
   * (each at most `tab-max`), cuts their labels with an ellipsis and the full label as the tooltip, then scrolls the
   * strip; the plus button never shrinks. The window's strip is `shrink`.
   */
  fit?: "wrap" | "shrink";
}

export interface TabProps {
  /** The tab's id, which the tab list owns it by. */
  id: string;
  label: string;
  drop: TabDrop | undefined;
  active: boolean;
  /** The one tab the Tab key stops at; the arrow keys reach the others. */
  reachable: boolean;
  /** The label is cut to the tab's width: the full label as the tooltip. */
  cut: boolean;
  closeLabel: string | undefined;
  onSelect: () => void;
  onClose: (() => void) | undefined;
}

const TAB = '[role="tab"]';

/** Left and Right move among the tabs, wrapping at the ends. */
const LEFT_RIGHT = wrapping("horizontal");

/** The middle button's number in a mouse event. */
const MIDDLE = 1;

/** A press of the middle button on a tab does not start the browser's autoscroll. */
const keepMiddle = (event: MouseEvent): void => {
  if (event.button === MIDDLE) event.preventDefault();
};

/** What a middle click on a tab does: closes it, when tabs can be closed. */
function middleClose(onClose: (() => void) | undefined): (event: MouseEvent) => void {
  return (event) => {
    if (event.button !== MIDDLE || !onClose) return;
    event.preventDefault();
    onClose();
  };
}

/**
 * One tab, with its close button when tabs can be closed. The button is there on every tab, hidden but keeping its
 * room unless the tab is active, under the pointer or holds the focus (CSS), so no tab moves; a middle click closes
 * the tab too, the active one as well.
 */
function Tab({ id, label, drop, active, reachable, cut, closeLabel, onSelect, onClose }: TabProps): JSX.Element {
  const target = useDrop<HTMLDivElement>(drop ? { ...drop, files: drop.attributes } : undefined);
  return (
    <div
      {...target.attributes}
      ref={target.ref}
      class={cx("ap-tab", active && "is-active", target.over && target.classes)}
      role="presentation"
      onMouseDown={keepMiddle}
      onAuxClick={middleClose(onClose)}
      {...target.handlers}
    >
      <button
        id={id}
        type="button"
        role="tab"
        class="ap-tab__label"
        aria-selected={active}
        tabIndex={reachable ? 0 : -1}
        title={cut ? label : undefined}
        onClick={onSelect}
      >
        {label}
      </button>
      {onClose ? (
        <button type="button" class="ap-tab__x" aria-label={closeLabel} title={closeLabel} onClick={onClose}>
          <Icon name="close" size={10} />
        </button>
      ) : null}
    </div>
  );
}

/**
 * The strip of open folders and tools. Arrow keys, Home and End move between tabs. The tab list owns the tabs alone
 * (aria-owns): the close buttons and the plus button are in the strip, not in the list, which may hold only tabs.
 */
export function Tabs<V extends string | number>({
  items,
  value,
  onChange,
  onClose,
  closeLabel,
  onNew,
  newLabel,
  "aria-label": ariaLabel,
  fit = "wrap",
}: TabsProps<V>): JSX.Element {
  const reachable = items.some((item) => item.value === value) ? value : items[0]?.value;
  const base = useId();
  const idOf = (i: number): string => `${base}-tab${i}`;
  return (
    <div class={cx("ap-tabs", fit === "shrink" && "ap-tabs--shrink")} onKeyDown={(e) => moveFocus(e, TAB, LEFT_RIGHT)}>
      <div
        class="ap-tabs__list"
        role="tablist"
        aria-label={ariaLabel}
        aria-owns={items.map((_, i) => idOf(i)).join(" ")}
      />
      {items.map((item, i) => (
        <Tab
          key={item.value}
          id={idOf(i)}
          label={item.label}
          drop={item.drop}
          active={item.value === value}
          reachable={item.value === reachable}
          cut={fit === "shrink"}
          closeLabel={closeLabel?.(item.label)}
          onSelect={() => onChange?.(item.value)}
          onClose={onClose ? () => onClose(item.value) : undefined}
        />
      ))}
      {onNew ? (
        <button type="button" class="ap-tabs__new" aria-label={newLabel} onClick={onNew}>
          <Icon name="plus" />
        </button>
      ) : null}
    </div>
  );
}
