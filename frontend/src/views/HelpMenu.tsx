// The Help menu at the toolbar's end, after Settings (board 178, step 1 of
// board 138): the keyboard shortcuts, by ? or F1 until the Guide tab is
// built, and About and diagnostics. The guide on the web joins it once the
// site is published; the Guide tab (boards 138 to 142) is step 2.

import type { JSX } from "preact";
import { keysOf } from "../commands";
import { formatChoices, formatKey, t } from "../i18n";
import * as keyhelp from "../keyhelp";
import { openSettingsAt } from "../tabs";
import { MenuButton, type MenuEntry } from "../ui";

/** A line of the Help menu. */
export type HelpLine = "keys" | "about";

/** The menu's lines: Keyboard shortcuts with every key that opens it, then About and diagnostics. */
export function helpItems(): MenuEntry<HelpLine>[] {
  const keys = keysOf("keysHelp", "toggle").filter((key) => !key.startsWith("shift+"));
  return [
    { value: "keys", label: t("tools.keys"), hint: formatChoices(keys.map(formatKey)) },
    "-",
    { value: "about", label: t("settings.section.about") },
  ];
}

/** Opens what a line names. */
export function openHelp(line: HelpLine): void {
  if (line === "keys") keyhelp.show();
  else openSettingsAt("about");
}

/** Help ›: the keyboard shortcuts and About, from the browser's toolbar. */
export function HelpMenu(): JSX.Element {
  return (
    <MenuButton
      label={t("help.menu")}
      icon="help"
      variant="plain"
      items={helpItems()}
      onSelect={openHelp}
      align="end"
      menuLabel={t("help.menu")}
    />
  );
}
