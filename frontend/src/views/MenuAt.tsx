// A menu at a point (a right click, the menu key): it takes the focus, and a
// press outside or Escape closes it. A choice closes it first, then runs.

import type { JSX } from "preact";
import { Floating, Menu, type MenuEntry, type Point } from "../ui";

export interface MenuAtProps<V extends string | number> {
  at: Point;
  /** What the menu is for, for a screen reader. */
  label: string;
  items: readonly MenuEntry<V>[];
  /** Runs a choice, after the menu closed. */
  onSelect: (value: V) => void;
  onClose: () => void;
  /** Escape in the menu, when it does more than close it; onClose otherwise. */
  onEscape?: () => void;
}

/** A menu floating at a point; a choice closes it, then runs. */
export function MenuAt<V extends string | number>({
  at,
  label,
  items,
  onSelect,
  onClose,
  onEscape = onClose,
}: MenuAtProps<V>): JSX.Element {
  return (
    <Floating at={at} onClose={onClose}>
      <Menu
        autoFocus
        aria-label={label}
        items={items}
        onSelect={(value) => {
          onClose();
          onSelect(value);
        }}
        onClose={onEscape}
      />
    </Floating>
  );
}
