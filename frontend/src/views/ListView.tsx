// The list view (design board 12): a small picture and the name, in as many
// columns as fit. Folders come first, on rows of their own.

import type { JSX } from "preact";
import { renameNext } from "../actions";
import type { DirNode } from "../api";
import { failedPictures, iconUrl, pictureFailed, pictureUrl } from "../picture";
import { row } from "../state";
import { GridTile, Icon, type GridSection } from "../ui";
import { tileType } from "./kind";
import { NameField } from "./NameField";
import { twoSections, type CellProps, type Files, type Item } from "./sections";

const PICTURE = 28; // the small picture of the design
const CELL = 280; // the narrowest a column may be
const ROW = PICTURE + 4; // a picture and the space under it
// A file that is not an image gets the flat tile of its kind with the system's
// icon of its type, but without the type written in it: the picture is too
// small for a word, and the name beside it ends in the type anyway. Without
// an icon the tile is plain.
const NO_TEXT = "\u00a0";
const ICON = 16; // the icon in the small picture, in CSS pixels

export interface ListPictureProps {
  item: Item;
  /** Its library folder cannot be reached. */
  gone: boolean;
  /** It was cut and waits to be pasted: the tile's own cut state. */
  cut: boolean;
}

export function listSections(dirs: readonly DirNode[], files: Files): GridSection<Item>[] {
  return twoSections(dirs, files, { cellWidth: CELL, rowHeight: ROW });
}

/** The name of an entry: a folder's own, a file's once its row is here. */
function nameOf(item: Item): string {
  return typeof item === "number" ? (row(item)?.name ?? "") : item.name;
}

/**
 * What stands before the name: a folder mark, the picture of an image, or the icon of its type for anything else.
 * A file that is gone (its folder not connected, or missing) is a gone tile, too small for words.
 */
function ListPicture({ item, gone, cut }: ListPictureProps): JSX.Element {
  if (typeof item !== "number") return <Icon name="folder" />;
  const r = row(item);
  if (!r) return <GridTile state="loading" height={PICTURE} />;
  const state = gone || r.missing ? "gone" : cut ? "cut" : "default";
  const src = pictureUrl(r, failedPictures.value);
  if (src !== undefined) {
    return <GridTile src={src} state={state} height={PICTURE} onPictureError={(): void => pictureFailed(src)} />;
  }
  const icon = iconUrl(r, ICON * (window.devicePixelRatio || 1), failedPictures.value);
  if (icon === undefined) return <GridTile kind={NO_TEXT} state={state} height={PICTURE} title={tileType(r)} />;
  const iconed = { icon, onIconError: (): void => pictureFailed(icon) };
  return <GridTile {...iconed} state={state} height={PICTURE} title={tileType(r)} />;
}

/** One entry of the list: its small picture and its name, or the name field while it is renamed. */
export function ListCell({ item, selected, editing, cut = false, gone = false }: CellProps): JSX.Element {
  const name = nameOf(item);
  return (
    <div class={selected ? "list-entry is-selected" : "list-entry"} title={name}>
      <span class={cut && typeof item !== "number" ? "list-entry__picture is-cut" : "list-entry__picture"}>
        <ListPicture item={item} gone={gone} cut={cut} />
      </span>
      {editing ? (
        <span class="list-entry__field">
          <NameField ground="panel" onTab={renameNext} />
        </span>
      ) : (
        <span class="list-entry__name">{name}</span>
      )}
    </div>
  );
}
