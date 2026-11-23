import { cx } from "./cx";
import { Icon } from "./Icon";
import { moveFocus } from "./keys";

export interface TabItem<V extends string | number> {
  /** What tells this tab from the others; two tabs may share a label. */
  value: V;
  label: string;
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
  active: boolean;
  /** The one tab the Tab key stops at; the arrow keys reach the others. */
  reachable: boolean;
  closeLabel: string | undefined;
  onSelect: () => void;
  onClose: (() => void) | undefined;
}

const TAB = '[role="tab"]';

function Tab(p: TabProps) {
  return (
    <div class={cx("ap-tab", p.active && "is-active")} role="presentation">
      <button
        type="button"
        role="tab"
        class="ap-tab__label"
        aria-selected={p.active}
        tabIndex={p.reachable ? 0 : -1}
        onClick={p.onSelect}
      >
        {p.label}
      </button>
      {p.active && p.onClose ? (
        <button type="button" class="ap-tab__x" aria-label={p.closeLabel} onClick={p.onClose}>
          <Icon name="close" size={10} />
        </button>
      ) : null}
    </div>
  );
}

export function Tabs<V extends string | number>(p: TabsProps<V>) {
  const { onClose, onNew } = p;
  const reachable = p.items.some((item) => item.value === p.value) ? p.value : p.items[0]?.value;
  return (
    <div class="ap-tabs" role="tablist" aria-label={p["aria-label"]} onKeyDown={(e) => moveFocus(e, TAB, "horizontal")}>
      {p.items.map((item) => (
        <Tab
          key={item.value}
          label={item.label}
          active={item.value === p.value}
          reachable={item.value === reachable}
          closeLabel={p.closeLabel}
          onSelect={() => p.onChange?.(item.value)}
          onClose={onClose ? () => onClose(item.value) : undefined}
        />
      ))}
      {onNew ? (
        <button type="button" class="ap-tabs__new" aria-label={p.newLabel} onClick={onNew}>
          <Icon name="plus" />
        </button>
      ) : null}
    </div>
  );
}
