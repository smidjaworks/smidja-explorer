// The questions before a folder leaves the library (board 170): Remove
// from library and Exclude, each naming the folder, its files and what is
// kept. The only markup written here is layout.

import type { JSX } from "preact";
import { t } from "../i18n";
import * as leaving from "../leaving";
import { Dialog } from "../ui";

/** The question open now, Remove from library or Exclude; Cancel has the focus. Nothing while none is open. */
export function LeavingDialogs(): JSX.Element | null {
  const now = leaving.asking.value;
  if (!now) return null;
  const remove = now.kind === "remove";
  return (
    <Dialog
      title={t(remove ? "leaving.remove.title" : "leaving.exclude.title", { name: now.name })}
      cancel={t("leaving.cancel")}
      confirm={t(remove ? "leaving.remove.confirm" : "leaving.exclude.confirm")}
      onCancel={leaving.cancel}
      onConfirm={() => void leaving.confirm()}
    >
      <p>{t(remove ? "leaving.remove.body" : "leaving.exclude.body", { count: now.files })}</p>
    </Dialog>
  );
}
