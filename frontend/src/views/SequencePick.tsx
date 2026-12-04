// "Add a picture…" (board 124, state 1): the other pictures of a
// sequence's folder as tiles, by name; a click picks one, another click
// leaves it, and the button adds those picked at the end of the sequence
// as one step of undo. The order is then dragged in the viewer's part.
// The only markup written here is layout.

import type { JSX } from "preact";
import type * as api from "../api";
import { t } from "../i18n";
import * as seq from "../sequences";
import { Dialog, EmptyState, FORM_WIDTH, Status, VirtualGrid } from "../ui";
import { RowPicture } from "./SequenceStrip";

/** The tiles' picture height, and their cell with the gap and the caption's room. */
const TILE = 96;
const CELL = TILE + 16;

export interface PickTileProps {
  row: api.FileRow;
  picked: boolean;
}

export interface PickBodyProps {
  picking: seq.Picking;
}

/** One picture of the folder: a click picks it, or leaves it again. */
function PickTile({ row, picked }: PickTileProps): JSX.Element {
  return (
    <button
      type="button"
      class="sequence-pick__tile"
      aria-label={row.name}
      aria-pressed={picked}
      onClick={() => seq.togglePick(row.id)}
    >
      <RowPicture row={row} current={picked} height={TILE} />
    </button>
  );
}

/** The pictures to pick from; a note while they are read, an empty state when there is none. */
function PickBody({ picking }: PickBodyProps): JSX.Element {
  const rows = picking.rows;
  if (rows === null) return <Status>{t("sequence.pick.reading")}</Status>;
  if (rows.length === 0) return <EmptyState icon="image" title={t("sequence.pick.none")} plain />;
  return (
    <div class="sequence-pick">
      <VirtualGrid
        sections={[{ key: "files", items: rows, cellWidth: CELL, rowHeight: CELL }]}
        itemKey={(r) => r.id}
        listKey={picking.id}
        aria-label={t("sequence.pick.label", { name: picking.name })}
        renderItem={(r) => <PickTile row={r} picked={picking.picked.includes(r.id)} />}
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
