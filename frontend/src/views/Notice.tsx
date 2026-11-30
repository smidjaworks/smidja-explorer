// The toast: what just happened, for a few seconds, over the bottom of the window.

import type { JSX } from "preact";
import { formatDate, t } from "../i18n";
import { notice, type Counted, type Notice as Told } from "../notice";
import * as s from "../state";
import { Toast } from "../ui";

const sentences = {
  copied: "toast.pathsCopied",
  deleted: "toast.deleted",
  skipped: "toast.skipped",
  removed: "toast.missingRemoved",
  back: "toast.missingBack",
  duplicates: "toast.duplicates",
} as const satisfies Record<Counted["kind"], string>;

/** What the toast says. */
function sentence(told: Told): string {
  if (told.kind === "renamed") return t("toast.renamed", { name: told.name });
  if (told.kind === "dataMoved") return t("toast.dataMoved");
  if (told.kind === "unignored") return t("toast.unignored", { name: told.name });
  if (told.kind === "dataNotMoved") return t("toast.dataNotMoved");
  if (told.kind === "restored") return t("toast.restored", { date: formatDate(told.atMs) });
  if (told.kind === "thumbsRemade") return t("toast.thumbsRemade");
  if (told.kind === "confirmedTag" || told.kind === "rejectedTag") {
    const key = told.kind === "confirmedTag" ? "toast.confirmedTag" : "toast.rejectedTag";
    return t(key, { name: told.name, count: told.count });
  }
  if (told.kind === "copiedTo" || told.kind === "movedTo") {
    return t(told.kind === "copiedTo" ? "toast.copiedTo" : "toast.movedTo", { count: told.count, dest: told.dest });
  }
  return t(sentences[told.kind], { count: told.count });
}

/** The toast for the last thing done, or nothing. Files copied or moved somewhere offer to show that folder. */
export function Notice(): JSX.Element | null {
  const now = notice.value;
  if (!now) return null;
  const place = now.kind === "copiedTo" || now.kind === "movedTo" ? now.dir : undefined;
  return (
    <div class="toast-spot">
      {place === undefined ? (
        <Toast>{sentence(now)}</Toast>
      ) : (
        <Toast action={t("toast.show")} onAction={() => void s.openDir(place)}>
          {sentence(now)}
        </Toast>
      )}
    </div>
  );
}
