// The picture menu of the screens that had none (design board 71), drawn
// once over every tab, or inside the dialog it was asked from: Open, Find
// similar, Show in Explorer, then the screen's own lines after a rule. A
// press anywhere else closes it.

import type { JSX } from "preact";
import { t } from "../i18n";
import * as pm from "../picturemenu";
import { Floating, Menu } from "../ui";
import { isPictureCommand, pictureItems, runPicture } from "./pictureLines";

export interface PictureMenuProps {
  /** Drawn by a dialog, for the menus asked from inside it; else over every tab. */
  inDialog?: boolean;
}

/** The open picture menu, or nothing. */
export function PictureMenu({ inDialog = false }: PictureMenuProps): JSX.Element | null {
  const open = pm.shown.value;
  if (!open || (open.inDialog ?? false) !== inDialog) return null;
  const choose = (value: string): void => {
    pm.closeMenu();
    if (isPictureCommand(value)) runPicture(value, open);
    else open.onOwn?.(value);
  };
  return (
    <Floating at={open.at} onClose={pm.closeMenu}>
      <Menu
        autoFocus
        aria-label={t("menu.picture.label", { name: open.rows[0]?.name ?? "" })}
        items={pictureItems<string>(open.rows, open.own)}
        onSelect={choose}
        onClose={pm.closeMenu}
      />
    </Floating>
  );
}
