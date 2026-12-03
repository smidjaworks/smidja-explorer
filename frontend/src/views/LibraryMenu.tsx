// The small menu of the sidebar's Library folders (board 90): the import
// with tags, adding a library folder, and the library folders in Settings.

import type { JSX } from "preact";
import * as fi from "../folderimport";
import { t } from "../i18n";
import * as library from "../library";
import * as set from "../settings";
import * as s from "../state";
import { openSettings } from "../tabs";
import { MenuButton, type MenuEntry } from "../ui";

type LibraryCommand = "import" | "add" | "settings";

/** The import's Into: the open folder when it takes an import, else empty, chosen in the dialog. */
function importAnywhere(): void {
  const here = s.location.value?.dir;
  void fi.begin(fi.takesImport(here) ? here.path : "", t("folderImport.pickFrom"));
}

/** Runs a command of the menu. */
function choose(command: LibraryCommand): void {
  if (command === "import") importAnywhere();
  else if (command === "add") void library.add(t("settings.library.pick"));
  else {
    set.section.value = "folders";
    openSettings();
  }
}

/** The chevron at the end of Library folders' heading, with its menu. */
export function LibraryMenu(): JSX.Element {
  const items: readonly MenuEntry<LibraryCommand>[] = [
    { value: "import", label: t("sidebar.library.import"), hint: t("key.importHere"), active: true },
    "-",
    { value: "add", label: t("sidebar.library.add") },
    { value: "settings", label: t("sidebar.library.settings") },
  ];
  return (
    <MenuButton
      icon="chevron-down"
      iconOnly
      variant="plain"
      size="xs"
      align="end"
      aria-label={t("sidebar.library.more")}
      title={t("sidebar.library.more")}
      items={items}
      onSelect={choose}
    />
  );
}
