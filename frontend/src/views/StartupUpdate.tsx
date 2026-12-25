// The databases are brought up to date after an update of the app (design
// board "Start-up"), and a failed update. The only markup written here is
// layout.

import type { JSX } from "preact";
import { useEffect } from "preact/hooks";
import type { UpdateFailure, UpdateProgress } from "../api";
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

/** The sentence of a failed update, by what became of the file. */
function failedKey(
  now: UpdateProgress,
):
  | "startup.updateFailed.body"
  | "startup.updateFailed.bodyNotBack"
  | "startup.updateFailed.bodyUnchanged"
  | "startup.updateFailed.bodyNoCopy" {
  const notBack: UpdateFailure = "copy_not_back";
  const unchanged: UpdateFailure = "unchanged";
  const noCopy: UpdateFailure = "no_copy";
  if (now.reason === notBack) return "startup.updateFailed.bodyNotBack";
  if (now.reason === unchanged) return "startup.updateFailed.bodyUnchanged";
  if (now.reason === noCopy) return "startup.updateFailed.bodyNoCopy";
  return "startup.updateFailed.body";
}

export interface UpdateFailedProps {
  now: UpdateProgress;
}

/** The update failed: what became of the file, the reason and the log are named. */
function UpdateFailed({ now }: UpdateFailedProps): JSX.Element {
  return (
    <Dialog
      title={t("startup.updateFailed.title")}
      confirm={t("startup.quit")}
      onConfirm={() => void up.quit()}
      onClose={() => undefined}
    >
      <span class="startup__body">
        <span>{t(failedKey(now), { file: now.file })}</span>
        <span class="startup__path">{now.detail}</span>
        <span>{t("startup.updateFailed.log")}</span>
        <span class="startup__path">{now.logFolder}</span>
      </span>
    </Dialog>
  );
}
