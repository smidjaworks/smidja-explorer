import type { JSX } from "preact";
import { cx } from "./cx";
import { Icon } from "./Icon";
import { moveFocus } from "./keys";

export interface TabItem<V extends string | number> {
  /** What tells this tab from the others; two tabs may share a label. */
  value: V;
  label: string;
  /** Makes the tab a place things can be dropped on. */
  drop?: TabDrop;
}

/** A tab that takes drops: the attributes that mark it, and the drag handlers. */
export interface TabDrop {
  /** Attributes put on the tab, such as data-* marks for the window's file drop. */
  attributes: Readonly<Record<string, string>>;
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
  /** Adds the close button to the active tab. */
  onClose?: (value: V) => void;
  /** Names the close button. Pass it with onClose. */
  closeLabel?: string;
  /** Adds the plus button at the end. */
  onNew?: () => void;
  /** Names the plus button. Pass it with onNew. */
  newLabel?: string;
  /** What the tabs are. */
  "aria-label"?: string;
}

export interface TabProps {
  label: string;
  drop: TabDrop | undefined;
  active: boolean;
  /** The one tab the Tab key stops at; the arrow keys reach the others. */
  reachable: boolean;
  closeLabel: string | undefined;
  onSelect: () => void;
  onClose: (() => void) | undefined;
}

const TAB = '[role="tab"]';

/** One tab, with its close button while it is the active one. */
function Tab({ label, drop, active, reachable, closeLabel, onSelect, onClose }: TabProps): JSX.Element {
  return (
    <div
      {...drop?.attributes}
      class={cx("ap-tab", active && "is-active")}
      role="presentation"
      onDragOver={drop?.onDragOver}
      onDragLeave={drop?.onDragLeave}
      onDrop={drop?.onDrop}
    >
      <button
        type="button"
        role="tab"
        class="ap-tab__label"
        aria-selected={active}
        tabIndex={reachable ? 0 : -1}
        onClick={onSelect}
      >
        {label}
      </button>
      {active && onClose ? (
        <button type="button" class="ap-tab__x" aria-label={closeLabel} onClick={onClose}>
          <Icon name="close" size={10} />
        </button>
      ) : null}
    </div>
  );
}

/** The strip of open folders and tools. Arrow keys, Home and End move between tabs. */
export function Tabs<V extends string | number>({
  items,
  value,
  onChange,
  onClose,
  closeLabel,
  onNew,
  newLabel,
  "aria-label": ariaLabel,
}: TabsProps<V>): JSX.Element {
  const reachable = items.some((item) => item.value === value) ? value : items[0]?.value;
  return (
    <div class="ap-tabs" role="tablist" aria-label={ariaLabel} onKeyDown={(e) => moveFocus(e, TAB, "horizontal")}>
      {items.map((item) => (
        <Tab
          key={item.value}
          label={item.label}
          drop={item.drop}
          active={item.value === value}
          reachable={item.value === reachable}
          closeLabel={closeLabel}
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
