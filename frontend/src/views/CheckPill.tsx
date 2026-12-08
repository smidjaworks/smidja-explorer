// The pill of the description model's checks (board 91, 4): how far they
// are with the models' one pause, or why they wait, in the Queue's words.

import type { JSX } from "preact";
import type { CheckProgress } from "../api";
import { heldFor } from "../holds";
import { t } from "../i18n";
import * as suggesting from "../suggesting";
import { openQueue } from "../tabs";
import { Status } from "../ui";

/** The pill while the description model checks tags; nothing while it does not. */
export function CheckPill(): JSX.Element | null {
  const p = suggesting.progress.value;
  if (!p || !suggesting.checking(p)) return null;
  return <CheckStatus progress={p} />;
}

export interface CheckStatusProps {
  /** How far the checks are. */
  progress: CheckProgress;
}

/** The pill's one state: working with Pause, held with Run now, paused with Resume, waiting alone. */
export function CheckStatus({ progress: p }: CheckStatusProps): JSX.Element {
  const words = t("suggest.pill.working", { done: p.done, total: p.total });
  if (p.state === "held")
    return (
      <Status
        shape="pill"
        tone="warn"
        icon="pause"
        action={t("work.runNow")}
        onAction={() => void suggesting.runNow()}
        onOpen={openQueue}
      >
        {heldFor(p.reason)}
      </Status>
    );
  if (p.state === "paused")
    return (
      <Status
        shape="pill"
        tone="warn"
        icon="pause"
        action={t("jobs.resume")}
        onAction={() => void suggesting.resumeModels()}
        onOpen={openQueue}
      >
        {t("suggest.pill.paused")}
      </Status>
    );
  // Waiting is idle, as on the Queue's card (JobCard): not yet working.
  if (p.state === "waiting")
    return (
      <Status shape="pill" tone="idle" onOpen={openQueue}>
        {words}
      </Status>
    );
  return (
    <Status
      shape="pill"
      tone="ok"
      action={t("jobs.pause")}
      onAction={() => void suggesting.pauseModels()}
      onOpen={openQueue}
    >
      {words}
    </Status>
  );
}
