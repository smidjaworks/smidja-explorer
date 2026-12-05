// The menu of a tab in the window's strip (design board 148).

import type { JSX } from "preact";
import { t } from "../i18n";
import type { MessageKey } from "../i18n";
import * as tm from "../tabmenu";
import * as tabs from "../tabs";
import type { MenuEntry } from "../ui";
import { MenuAt } from "./MenuAt";

export interface TabMenuProps {
  /** What a tab shows in the strip: the menu is named by it. */
  labelOf: (tab: tabs.Tab) => string;
}

/** The words of each command. */
const LABELS = {
  pin: "tabs.menu.pin",
  unpin: "tabs.menu.unpin",
  close: "tabs.menu.close",
  closeOthers: "tabs.menu.closeOthers",
  closeLeft: "tabs.menu.closeLeft",
  closeRight: "tabs.menu.closeRight",
} as const satisfies Record<tm.TabCommand, MessageKey>;

/** The menu's entries: the pin, a divider, then the closes, Close with its key. */
function items(id: number): MenuEntry<tm.TabCommand>[] {
  const [pin, ...closes] = tm.entries(id).map(({ command, disabled }) => ({
    value: command,
    label: t(LABELS[command]),
    disabled,
    ...(command === "close" ? { hint: t("key.closeTab") } : {}),
  }));
  return pin ? [pin, "-", ...closes] : [];
}

/** The open menu of a tab of the strip, or nothing. */
export function TabMenu({ labelOf }: TabMenuProps): JSX.Element | null {
  const open = tm.menu.value;
  const tab = open ? tabs.tabs.value.find((x) => x.id === open.id) : undefined;
  if (!open || !tab) return null;
  return (
    <MenuAt
      at={open.at}
      label={t("tabs.menu.label", { name: labelOf(tab) })}
      items={items(tab.id)}
      onSelect={(command) => tm.run(command, tab.id)}
      onClose={tm.close}
    />
  );
}
