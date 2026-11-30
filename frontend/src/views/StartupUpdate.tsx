// The databases are brought up to date after an update of the app (design
// board "Start-up"), and a failed update. The only markup written here is
// layout.

import type { JSX } from "preact";
import { useEffect } from "preact/hooks";
import type { UpdateProgress } from "../api";
import { t } from "../i18n";
import * as up from "../startup";
import { Dialog, Progress } from "../ui";

/** The databases are brought up to date after an update of the app; the app starts again when they are. */
export function Updating(): JSX.Element {
  useEffect(() => up.followUpdate(), []);
  const now = up.updating.value;
  if (now?.failed) return <UpdateFailed now={now} />;
  return (
    <Dialog title={t("startup.updating.title")} onClose={() => undefined}>
      <span class="startup__body">
        <span>{t("startup.updating.body")}</span>
        <Progress
          value={up.percentOf(now)}
          label={
            now && now.total > 0
              ? t("startup.updating.step", { step: Math.min(now.done + 1, now.total), total: now.total })
              : ""
          }
        />
      </span>
    </Dialog>
  );
}

export interface UpdateFailedProps {
  now: UpdateProgress;
}

/** The update failed: the copy is back in place, and the reason and the log are named. */
function UpdateFailed({ now }: UpdateFailedProps): JSX.Element {
  return (
    <Dialog
      title={t("startup.updateFailed.title")}
      confirm={t("startup.quit")}
      onConfirm={() => void up.quit()}
      onClose={() => undefined}
    >
      <span class="startup__body">
        <span>{t("startup.updateFailed.body", { file: now.file })}</span>
        <span class="startup__path">{now.detail}</span>
        <span>{t("startup.updateFailed.log")}</span>
        <span class="startup__path">{now.logFolder}</span>
      </span>
    </Dialog>
  );
}
