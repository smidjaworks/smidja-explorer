// "Add to a sequence…" (board 128): from a picture's menu in the grid, the
// sequences with a step in its folder, by name; one chosen, the pictures go
// at its end as one step of undo. A picture in another sequence leaves it.
// The only markup written here is layout.

import type { JSX } from "preact";
import { useState } from "preact/hooks";
import type * as api from "../api";
import { formatNumber, t } from "../i18n";
import * as seq from "../sequences";
import { Dialog, EmptyState, Status, Table, type TableColumn, type TableRow } from "../ui";
import { NsfwHidden } from "./NsfwHidden";

type AddColumn = "name" | "state" | "steps";

const columns = (): readonly TableColumn<AddColumn>[] => [
  { key: "name", label: t("sequences.head.name") },
  { key: "state", label: t("sequences.addTo.head.state") },
  { key: "steps", label: t("sequences.head.steps"), align: "end", mono: true },
];

const drawBrief = (b: api.SequenceBrief): TableRow => ({
  key: b.id,
  cells: [
    b.name,
    t(b.state === "confirmed" ? "sequences.addTo.confirmed" : "sequences.addTo.suggested"),
    formatNumber(b.steps),
  ],
});

export interface AddToBodyProps {
  list: readonly api.SequenceBrief[] | null;
  chosen: number;
  onChoose: (id: number) => void;
}

/** The sequences to choose from; a note while they are read, an empty state when the folder has none. */
function AddToBody({ list, chosen, onChoose }: AddToBodyProps): JSX.Element {
  if (list === null) return <Status>{t("sequences.addTo.reading")}</Status>;
  if (list.length === 0) {
    return (
      <EmptyState icon="image" title={t("sequences.addTo.none")} plain>
        <NsfwHidden />
        {t("sequences.addTo.noneBody")}
      </EmptyState>
    );
  }
  return (
    <Table
      columns={columns()}
      rows={list}
      draw={drawBrief}
      chosen={chosen}
      onChoose={(b) => onChoose(b.id)}
      aria-label={t("sequences.addTo.label")}
    />
  );
}

/** The question, or nothing while it is not asked. */
export function SequenceAddTo(): JSX.Element | null {
  const open = seq.adding.value;
  const [chosen, setChosen] = useState<number>(0);
  if (!open) return null;
  const pick = open.list?.find((b) => b.id === chosen);
  return (
    <Dialog
      title={t("sequences.addTo.title", { count: open.files.length })}
      confirm={pick ? t("sequences.addTo.confirm", { name: pick.name }) : t("sequences.addTo.confirmNone")}
      confirmDisabled={!pick}
      cancel={t("sequence.pick.cancel")}
      onCancel={() => {
        setChosen(0);
        seq.cancelAdd();
      }}
      onConfirm={() => {
        setChosen(0);
        if (pick) void seq.addChosen(pick.id);
      }}
    >
      <AddToBody list={open.list} chosen={chosen} onChoose={setChosen} />
    </Dialog>
  );
}
