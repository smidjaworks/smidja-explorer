// The grid view (design board 2): folder tiles under "Folders", then a tile
// per file under "Files".

import type { JSX } from "preact";
import type { DirNode } from "../api";
import { formatNumber, t } from "../i18n";
import { failedPictures, pictureFailed, pictureUrl } from "../picture";
import { row } from "../state";
import { FolderTile, GridTile, type GridSection } from "../ui";
import { tileType } from "./kind";
import { FILES, FOLDERS, type CellProps, type Item } from "./sections";

const PICTURE = 168; // the `tile` token: height of the picture
const CELL = PICTURE + 8; // the narrowest a tile may be, with the gap beside it
const ROW = PICTURE + 6 + 20 + 12; // picture, the tile's own gap, one line of name, the space under it
const FOLDER_CELL = 200 + 8; // the narrowest a folder tile may be, with the gap beside it
const FOLDER_ROW = 56 + 8; // a folder tile and the space under it
const HEADING = 22 + 8; // one line of title type and the space under it
const BETWEEN = 16; // the space above the second section

export interface SectionHeadProps {
  title: string;
  count: number;
}

export interface FileTileProps {
  id: number;
  selected: boolean;
}

/** The title of a section with how many it holds. */
function SectionHead({ title, count }: SectionHeadProps): JSX.Element {
  return (
    <h2 class="section-head">
      {title}
      <span class="section-head__count">{formatNumber(count)}</span>
    </h2>
  );
}

/** Folders and files as two sections of tiles, each under its heading. */
export function gridSections(dirs: readonly DirNode[], files: readonly number[]): GridSection<Item>[] {
  return [
    {
      key: FOLDERS,
      items: dirs,
      cellWidth: FOLDER_CELL,
      rowHeight: FOLDER_ROW,
      heading: <SectionHead title={t("folder.folders")} count={dirs.length} />,
      headingHeight: HEADING,
    },
    {
      key: FILES,
      items: files,
      cellWidth: CELL,
      rowHeight: ROW,
      heading: <SectionHead title={t("folder.files")} count={files.length} />,
      headingHeight: dirs.length > 0 ? HEADING + BETWEEN : HEADING,
    },
  ];
}

/** One entry of the grid: a folder tile or a file tile. */
export function GridCell({ item, selected }: CellProps): JSX.Element {
  if (typeof item === "number") return <FileTile id={item} selected={selected} />;
  return <FolderTile name={item.name} title={item.path} selected={selected} />;
}

/** A file as a tile: its thumbnail, or its type when it has no picture or the picture failed. */
function FileTile({ id, selected }: FileTileProps): JSX.Element {
  const r = row(id);
  if (!r) return <GridTile state="loading" height={PICTURE} />;
  const state = selected ? "selected" : "default";
  const src = pictureUrl(r, failedPictures.value);
  if (src !== undefined) {
    const failed = (): void => pictureFailed(src);
    return <GridTile src={src} state={state} height={PICTURE} name={r.name} title={r.name} onPictureError={failed} />;
  }
  return <GridTile kind={tileType(r)} state={state} height={PICTURE} name={r.name} title={r.name} />;
}
