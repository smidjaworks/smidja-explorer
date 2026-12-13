// The Help menu at the toolbar's end, after Settings (board 138, D1, D2):
// the user guide (F1), the keyboard shortcuts (?), what is new in this
// version, and About and diagnostics. The guide on the web joins it once the
// site has an address.

import type { JSX } from "preact";
import { hintOf } from "../commandtext";
import { GUIDE_WHATS_NEW, guideHere } from "../guidelinks";
import { t } from "../i18n";
import * as keyhelp from "../keyhelp";
import { openGuide, openSettingsAt } from "../tabs";
import { MenuButton, type MenuEntry } from "../ui";

/** A line of the Help menu. */
export type HelpLine = "guide" | "keys" | "new" | "about";

/** A line's key hint, when its command has a key. */
const hinted = (hint: string | undefined): { hint?: string } => (hint === undefined ? {} : { hint });

/** The menu's lines: the guide and the keyboard shortcuts with their keys, what is new, then About and diagnostics. */
export function helpItems(): MenuEntry<HelpLine>[] {
  return [
    { value: "guide", label: t("help.menu.guide"), ...hinted(hintOf("guideKey", "open")) },
    { value: "keys", label: t("tools.keys"), ...hinted(hintOf("keysHelp", "toggle")) },
    { value: "new", label: t("help.menu.new") },
    "-",
    { value: "about", label: t("settings.section.about") },
  ];
}

/** Opens what a line names. */
export function openHelp(line: HelpLine): void {
  if (line === "guide") openGuide(guideHere());
  else if (line === "keys") keyhelp.show();
  else if (line === "new") openGuide({ id: GUIDE_WHATS_NEW });
  else openSettingsAt("about");
}

/** Help ›: the guide, the keyboard shortcuts, what is new and About, from the browser's toolbar. */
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
