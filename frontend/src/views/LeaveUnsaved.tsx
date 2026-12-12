// "Save what you wrote?": the one question before a text not saved is left,
// by an arrow, Escape or Back, a tab that closes, or the app's end (boards
// 33 and 239; unsaved.ts).

import type { JSX } from "preact";
import { t } from "../i18n";
import { Dialog } from "../ui";
import * as unsaved from "../unsaved";

/** The question while one is open. Escape in it stays in the field. */
export function LeaveUnsaved(): JSX.Element | null {
  const now = unsaved.leaving.value;
  if (!now) return null;
  return (
    <Dialog
      title={t("descriptions.leave.title")}
      confirm={t("descriptions.edit.save")}
      confirmDisabled={(now.text.typed() ?? "").trim() === ""}
      cancel={t("descriptions.leave.drop")}
      onConfirm={() => void unsaved.saveAndLeave()}
      onCancel={unsaved.dropAndLeave}
      onClose={unsaved.stay}
    >
      {t("descriptions.leave.body")}
    </Dialog>
  );
}
