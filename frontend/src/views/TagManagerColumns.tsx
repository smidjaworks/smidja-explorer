// The tag list's columns (board 248): the list gains columns by its own
// width, the breakpoint tokens measured against the list (under narrow:
// Tag, Files, Suggested; from narrow: Kind and Other names; from wide:
// Applies to and Description). Beside the chosen tag's files, from the
// broad breakpoint of the window, the list is a compact column with Tag,
// Kind, Files and Suggested whatever its width. Last added is drawn on the
// board but needs a field the tag list does not have: left out.

import type { Tag } from "../api";
import { formatList, formatNumber, t } from "../i18n";
import { shownTagName } from "../shipped";
import { reviewTag } from "../tabs";
import * as tagdrop from "../tagdrop";
import * as tagging from "../tagging";
import * as tm from "../tagmanager";
import * as picks from "../tagpicks";
import { BREAK_NARROW, BREAK_WIDE, type ListCell, type TableColumn, type TableRow } from "../ui";
import { kindName } from "./kindText";
import { PicturedName } from "./TagPicture";

/** A column of the tag list. */
export type TagColumn = tm.TagSort | "aliases" | "description";

/** The columns shown, in their order. */
export type ColumnSet = readonly TagColumn[];

const NARROW: ColumnSet = ["name", "files", "suggested"];
const MIDDLE: ColumnSet = ["name", "kind", "aliases", "files", "suggested"];
const WIDE: ColumnSet = ["name", "kind", "media", "aliases", "description", "files", "suggested"];
/** Beside the chosen tag's files (board 248, from broad). */
const COMPACT: ColumnSet = ["name", "kind", "files", "suggested"];

/** The columns for a list this wide, or the compact set beside the files. */
export function columnSet(width: number, compact: boolean): ColumnSet {
  if (compact) return COMPACT;
  if (width >= BREAK_WIDE) return WIDE;
  if (width >= BREAK_NARROW) return MIDDLE;
  return NARROW;
}

/** Each column as the Table draws it: counts at the right in their type, sized in the type's units so a header and its sort arrow fit. */
function columnOf(key: TagColumn, alone: boolean): TableColumn<TagColumn> {
  const count = { align: "end", mono: true, sortable: true, first: "descending" } as const;
  switch (key) {
    case "name":
      return {
        key,
        label: t("tagman.head.tag"),
        width: alone ? "minmax(0, 1fr)" : "minmax(16ch, 2fr)",
        sortable: true,
      };
    case "kind":
      return { key, label: t("tagman.kind"), width: "var(--column-word)", sortable: true };
    case "media":
      return { key, label: t("tags.media.label"), width: "var(--column-short)", sortable: true };
    case "aliases":
      return { key, label: t("tagman.head.aliases"), width: "minmax(0, 1.5fr)" };
    case "description":
      return { key, label: t("tagman.description"), width: "minmax(0, 2fr)" };
    case "files":
      return { key, label: t("tagman.head.files"), width: "8ch", ...count };
    case "suggested":
      return { key, label: t("tagman.head.suggested"), width: "12ch", ...count };
  }
}

/** The Table's columns of a set. */
export const tagColumns = (set: ColumnSet): TableColumn<TagColumn>[] =>
  set.map((key) => columnOf(key, set.length === NARROW.length));

/** A suggested count: a press of the cell that opens the review tab on the tag's group (board 101), or 0. */
function suggestedCell(tag: Tag): ListCell {
  if (tag.suggested === 0) return { text: formatNumber(0), mono: true };
  return {
    text: formatNumber(tag.suggested),
    mono: true,
    onClick: () => reviewTag(tag.id),
    pressLabel: t("tagman.reviewTag", { count: tag.suggested, name: shownTagName(tag) }),
  };
}

/** One cell of a tag's row: its name with its picture, face or kind's icon before it (board 230), its words, its counts. */
function cellOf(tag: Tag, key: TagColumn): string | ListCell {
  switch (key) {
    case "name":
      return { text: <PicturedName tag={tag} name={shownTagName(tag)} /> };
    case "kind":
      return kindName(tag.type);
    case "media":
      return t(`tags.media.${tagging.mediaOf(tag)}`);
    case "aliases":
      return formatList(tag.aliases ?? []);
    case "description":
      return tag.description;
    case "files":
      return formatNumber(tag.count);
    case "suggested":
      return suggestedCell(tag);
  }
}

/** A tag as a row of the list: picked with others, drawn so; on no file, muted; files dropped on it get the tag (board 104). */
export const tagRow =
  (set: ColumnSet) =>
  (tag: Tag): TableRow => ({
    ...(picks.picked.value.has(tag.id) ? { selected: true } : {}),
    key: tag.id,
    cells: set.map((key) => cellOf(tag, key)),
    ...(tag.count === 0 ? { muted: true } : {}),
    drop: tagdrop.tagDrop({ key: `manager:${tag.id}`, tag: tag.id, name: tag.name, medium: tag.type === "medium" }),
  });
