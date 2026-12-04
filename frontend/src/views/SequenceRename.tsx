// "Rename sequence" (board 128): from the Rename of the film's heading and
// of the Sequences tab's chosen suggestion; the name as it is in the field,
// Enter keeps it, as one step of undo. The only markup written here is
// layout.

import type { JSX } from "preact";
import { t } from "../i18n";
import * as seq from "../sequences";
import { Dialog } from "../ui";
import { NamedField } from "./CollectDialogs";

/** The question, or nothing while it is not asked. */
export function SequenceRename(): JSX.Element | null {
  const open = seq.renaming.value;
  if (!open) return null;
  const empty = open.name.trim() === "";
  return (
    <Dialog
      title={t("sequences.rename.title")}
      confirm={t("sequences.rename.confirm")}
      confirmDisabled={empty}
      cancel={t("sequence.pick.cancel")}
      onCancel={seq.cancelRename}
      onConfirm={() => void seq.keepRename()}
    >
      <NamedField
        label={t("sequences.rename.label")}
        value={open.name}
        refused=""
        onChange={seq.typeRename}
        onEnter={() => {
          if (!empty) void seq.keepRename();
        }}
      />
    </Dialog>
  );
}
