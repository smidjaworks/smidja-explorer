// The menu of the picture in the full viewer, on a right click (board 231):
// the bar's commands that are of the picture and "Use as the picture of a
// tag…", which the bar does not have. Its lines are commands of the viewer.

import type { JSX } from "preact";
import type { FileRow } from "../api";
import type { CommandId } from "../commands";
import { t } from "../i18n";
import { paletteOffered } from "../palettelike";
import { canGive } from "../tagpictureedit";
import type { MenuEntry } from "../ui";
import * as v from "../viewer";
import { commandItem, type LineLook } from "./commandLines";
import { MenuAt } from "./MenuAt";
import { becauseOf, filesLook } from "./nsfwLines";

/** Mark as NSFW on the picture shown (board 232): Unmark NSFW when marked, greyed with the folder's name when only its folder is. */
function nsfwLook(row: FileRow): LineLook {
  const look = filesLook([row]);
  return look.reason === undefined ? look : { ...look, reason: becauseOf(v.nsfwBy.value?.name) };
}

/** The lines on a file: a picture's are left out on a file that is none. */
function items(id: number): MenuEntry<CommandId<"viewer">>[] {
  const row = v.row(id);
  if (!row) return [];
  const line = (command: CommandId<"viewer">, look?: LineLook): MenuEntry<CommandId<"viewer">> =>
    commandItem("viewer", command, look);
  return [
    ...(row.kind === "image" ? [line("similar")] : []),
    ...(paletteOffered(row) ? [line("palette")] : []),
    ...(row.kind === "image" ? (["-"] as const) : []),
    line("tag"),
    line("favourite"),
    line("nsfw", nsfwLook(row)),
    ...(canGive(row) ? [line("tagPicture")] : []),
  ];
}

/** The open menu, or nothing. */
export function ViewerMenu(): JSX.Element | null {
  const open = v.menu.value;
  if (!open) return null;
  return (
    <MenuAt
      at={open.at}
      label={t("menu.picture.label", { name: v.row(open.file)?.name ?? "" })}
      items={items(open.file)}
      onSelect={v.run}
      onClose={v.closeMenu}
    />
  );
}
