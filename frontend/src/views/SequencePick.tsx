// "Add a picture…" (board 124, state 1): the other pictures of a
// sequence's folder as tiles, by name; a click picks one, another click
// leaves it, as its tick does; the tiles take the one tile size, no bigger
// than the dialog holds (board 66). The button adds those picked at the end of the sequence
// as one step of undo. The order is then dragged in the viewer's part.
// The only markup written here is layout.

import type { JSX } from "preact";
import type * as api from "../api";
import { t } from "../i18n";
import * as seq from "../sequences";
import { cellWidth, GAP, size, type TileSize } from "../tilesize";
import { Dialog, EmptyState, FORM_WIDTH, Status, VirtualGrid } from "../ui";
import { RowPicture } from "./SequenceStrip";

/** The biggest tile a form-wide dialog holds in one column. */
const MOST: TileSize = 480;

/** The tiles' picture height: the one tile size, no bigger than the dialog holds. */
const pickTile = (): number => Math.min(size.value, MOST);

export interface PickTileProps {
  row: api.FileRow;
  picked: boolean;
  height: number;
}

export interface PickBodyProps {
  picking: seq.Picking;
}

/** A click on the tick: the box's own change picks, and the tile's click does not follow. */
const keepTick = (e: MouseEvent): void => e.stopPropagation();

/** One picture of the folder with its tick: a click on it or its tick picks it, or leaves it again. */
function PickTile({ row, picked, height }: PickTileProps): JSX.Element {
  const toggle = (): void => seq.togglePick(row.id);
  return (
    <div class="sequence-pick__tile" onClick={toggle}>
      <RowPicture
        row={row}
        current={picked}
        height={height}
        tick={{ checked: picked, label: row.name, onTick: keepTick, onChange: toggle }}
      />
    </div>
  );
}

/** The pictures to pick from; a note while they are read, an empty state when there is none. */
function PickBody({ picking }: PickBodyProps): JSX.Element {
  const rows = picking.rows;
  if (rows === null) return <Status>{t("sequence.pick.reading")}</Status>;
  if (rows.length === 0) return <EmptyState icon="image" title={t("sequence.pick.none")} plain />;
  const tile = pickTile();
  return (
    <div class="sequence-pick">
      <VirtualGrid
        sections={[{ key: "files", items: rows, cellWidth: cellWidth(tile), fixed: true, rowHeight: tile + GAP }]}
        itemKey={(r) => r.id}
        listKey={picking.id}
        aria-label={t("sequence.pick.label", { name: picking.name })}
        renderItem={(r) => <PickTile row={r} picked={picking.picked.includes(r.id)} height={tile} />}
      />
    </div>
  );
}

/** The question, or nothing while it is not asked. */
export function SequencePick(): JSX.Element | null {
  const picking = seq.picking.value;
  if (!picking) return null;
  const count = picking.picked.length;
  return (
    <Dialog
      title={t("sequence.pick.title", { name: picking.name })}
      confirm={t("sequence.pick.confirm", { count })}
      confirmDisabled={count === 0}
      cancel={t("sequence.pick.cancel")}
      onCancel={seq.cancelPick}
      onConfirm={() => void seq.confirmPick()}
      width={FORM_WIDTH}
    >
      <PickBody picking={picking} />
    </Dialog>
  );
}
