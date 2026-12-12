// How the NSFW line of a menu is drawn on what it is on (board 232): pressed
// in when every file or folder is marked, greyed with its reason when the
// mark is a folder's above and so not theirs to take off; and the badge of
// a marked file's tile.

import type { FileRow } from "../api";
import { t } from "../i18n";
import * as nsfw from "../nsfw";
import * as s from "../state";
import type { LineLook } from "./commandLines";

/** "Because of the folder Studies", or without the folder's name where the screen does not know which. */
export const becauseOf = (folder: string | undefined): string =>
  folder === undefined ? t("nsfw.because.folder") : t("nsfw.because", { folder });

/** The line on files: pressed in when every one is marked, greyed when every one is so by its folder alone. */
export function filesLook(rows: readonly (Pick<FileRow, "nsfw"> | undefined)[]): LineLook {
  if (!nsfw.allByFolder(rows)) return { checked: nsfw.allMarked(rows) };
  return { checked: true, disabled: true, reason: becauseOf(s.location.value?.dir.nsfwBy?.name) };
}

/** The line on folders: with its words for everything in them, or just NSFW on one inside a marked folder, greyed with its reason. */
export function dirsLook(dirs: readonly (nsfw.Markable & { parent?: number })[]): LineLook {
  const by = dirs.map(nsfw.above);
  const inside = by.find((f) => f !== null);
  if (inside && by.every((f) => f !== null))
    return { label: t("nsfw.files"), checked: true, disabled: true, reason: becauseOf(inside.name) };
  const drive = dirs.every((d) => d.parent === 0);
  return {
    label: t("nsfw.dir"),
    checked: dirs.length > 0 && dirs.every((d) => d.nsfw),
    ...(drive ? { disabled: true, reason: t("nsfw.drive") } : {}),
  };
}

/** A marked file's badge: NSFW, after what the tile's badge says already ("GIF · NSFW"); that alone on any other file. */
export function nsfwBadge(row: Pick<FileRow, "nsfw">, said: string | undefined): { badge?: string } {
  if (row.nsfw === "") return said === undefined || said === "" ? {} : { badge: said };
  return { badge: said === undefined || said === "" ? t("nsfw.files") : t("nsfw.badge.with", { said }) };
}
