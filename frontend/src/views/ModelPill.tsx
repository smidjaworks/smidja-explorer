// The pill's states of phase 4 (board 6): "Pause for an hour" in force,
// "Run now" with the time left, why the models are held with "Run now", and
// how far the first model with work is, with Pause. One reason, the first
// that holds; the Queue tab says the rest.

import type { JSX } from "preact";
import { formatTime, t } from "../i18n";
import * as jobs from "../jobs";
import { openQueue } from "../tabs";
import { Status } from "../ui";
import { heldText, leftText, roleCount } from "./workText";

/** The kinds of the pill this file draws. */
export type ModelPillState = Extract<
  NonNullable<jobs.Pill>,
  { kind: "pausedUntil" | "runNow" | "heavyHeld" | "models" }
>;

const kinds: ReadonlySet<string> = new Set(["pausedUntil", "runNow", "heavyHeld", "models"]);

/** Whether a state of the pill is one of phase 4's. */
export const isModelPill = (pill: jobs.Pill): pill is ModelPillState => pill !== null && kinds.has(pill.kind);

export interface ModelPillProps {
  pill: ModelPillState;
}

/** A state of phase 4, with its one button; a click on the pill opens the queue. */
export function ModelPill({ pill }: ModelPillProps): JSX.Element {
  switch (pill.kind) {
    case "pausedUntil":
      return (
        <Status
          shape="pill"
          tone="warn"
          icon="pause"
          action={t("jobs.resume")}
          onAction={() => void jobs.endPause()}
          onOpen={openQueue}
        >
          {t("work.pausedUntil", { time: formatTime(pill.untilMs) })}
        </Status>
      );
    case "runNow":
      return (
        <Status
          shape="pill"
          tone="ok"
          action={t("work.stop")}
          onAction={() => void jobs.stopRunNow()}
          onOpen={openQueue}
        >
          {t("work.runningNow", { left: leftText(jobs.minutesLeft(pill.untilMs)) })}
        </Status>
      );
    case "heavyHeld":
      return <HeldPill pill={pill} />;
    default:
      return (
        <Status shape="pill" tone="ok" action={t("jobs.pause")} onAction={() => void jobs.pause()} onOpen={openQueue}>
          {roleCount(pill.role, pill.done, pill.total)}
        </Status>
      );
  }
}

export interface HeldPillProps {
  pill: Extract<ModelPillState, { kind: "heavyHeld" }>;
}

/** The models held, and why, with "Run now"; on battery "Run now" cannot help, so it is not offered. */
function HeldPill({ pill }: HeldPillProps): JSX.Element {
  const text = heldText(pill.hold, pill.program);
  if (pill.hold === "battery") {
    return (
      <Status shape="pill" tone="warn" icon="pause" onOpen={openQueue}>
        {text}
      </Status>
    );
  }
  return (
    <Status
      shape="pill"
      tone="warn"
      icon="pause"
      action={t("work.runNow")}
      onAction={() => void jobs.runNow()}
      onOpen={openQueue}
    >
      {text}
    </Status>
  );
}
