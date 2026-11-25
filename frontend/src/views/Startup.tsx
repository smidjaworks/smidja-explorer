// The start-up window (design board "Start-up"): the data folder cannot be
// reached, and a chosen folder without a library is asked about before a
// new one is started. The only markup written here is layout.

import type { JSX } from "preact";
import { useEffect } from "preact/hooks";
import { errorText, t } from "../i18n";
import * as up from "../startup";
import { Button, Dialog } from "../ui";

/** The start-up window: one dialog on the app's background. */
export function Startup(): JSX.Element {
  useEffect(() => void up.load(), []);
  const problem = up.problem.value;
  const asking = up.asking.value;
  return (
    <div class="startup">
      {asking !== null ? <NewLibrary path={asking} /> : problem ? <Unreachable path={problem.path} /> : null}
    </div>
  );
}

export interface FolderProps {
  path: string;
}

/** The data folder is away: try again, choose another, or quit. */
function Unreachable({ path }: FolderProps): JSX.Element {
  const failed = up.failed.value;
  return (
    <Dialog
      title={t("startup.unreachable.title")}
      confirm={t("startup.tryAgain")}
      cancel={t("startup.choose")}
      onConfirm={() => void up.tryAgain()}
      onCancel={() => void up.choose(t("startup.pick"))}
      onClose={() => undefined}
    >
      <span class="startup__body">
        <span>{t("startup.unreachable.body")}</span>
        <span class="startup__path">{path}</span>
        {up.stillAway.value ? <span class="startup__note">{t("startup.stillAway")}</span> : null}
        {failed ? <span class="startup__note">{errorText(failed)}</span> : null}
        <span>
          <Button variant="plain" size="sm" onClick={() => void up.quit()}>
            {t("startup.quit")}
          </Button>
        </span>
      </span>
    </Dialog>
  );
}

/** A chosen folder holds no library: start a new, empty one there only when the owner says so. */
function NewLibrary({ path }: FolderProps): JSX.Element {
  return (
    <Dialog
      title={t("startup.newLibrary.title")}
      confirm={t("startup.newLibrary.start")}
      cancel={t("startup.back")}
      onConfirm={() => void up.startNew()}
      onCancel={up.back}
    >
      <span class="startup__body">
        <span>{t("startup.newLibrary.body")}</span>
        <span class="startup__path">{path}</span>
      </span>
    </Dialog>
  );
}
