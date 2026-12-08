// How the pill in the window strip looks in each of its states (boards 6
// and 61): its tone, its sign, its words and its one button. One reason,
// the first that holds; the Queue tab says the rest.

import { formatTime, t } from "../i18n";
import { heldText, modelsHeldText, pastText, stoppedText } from "../holds";
import * as jobs from "../jobs";
import * as resume from "../resumenow";
import type { IconName, Tone } from "../ui";
import * as lines from "../queuelines";
import { lineName } from "./linesText";
import { leftText, roleCount } from "./workText";

/** The pill's one button: its label and what a press does. */
export interface PillAction {
  label: string;
  run: () => void;
}

/** The pill as it is drawn. */
export interface PillLook {
  tone: Tone;
  /** In place of the dot; none for the dot. */
  icon?: IconName;
  text: string;
  action?: PillAction;
  /** The Pause menu in place of the button (board 174): while work runs. */
  pause?: boolean;
}

/** A state of the pill. */
export type PillState = NonNullable<jobs.Pill>;

/** The states of the thumbnails and of the whole work: stopped, paused, held, failed, how far. */
type WorkState = Extract<PillState, { kind: "stopped" | "paused" | "failed" | "held" | "progress" }>;

/** The states of phase 4's models and of the owner's pauses. */
type ModelState = Exclude<PillState, WorkState>;

const act = (label: string, run: () => unknown): PillAction => ({ label, run: () => void run() });

/** The pill's words with the kinds paused one by one after them: "Working · 2 kinds paused" (board 61, rule 10). */
export function withPaused(text: string): string {
  const count = jobs.ownPausedKinds().length;
  return count > 0 ? t("jobs.withPaused", { text, count }) : text;
}

/** The kinds paused one by one: the one kind by name with what waits for it, else how many (board 174, Q2). */
function kindsText(count: number, only: string): string {
  const line = only === "" ? undefined : lines.lines.value.find((l) => l.kind === only);
  if (!line) return t("jobs.kindsPaused", { count });
  return t("jobs.kindPaused", { name: lineName(line), count: line.pending + line.running });
}

/** The pill of the thumbnails and of the whole work. A worker that gave up has nothing paused to show: a dot, not the pause sign. On battery Run now asks first. */
function workLook(pill: WorkState): PillLook {
  switch (pill.kind) {
    case "stopped":
      return { tone: "danger", ...(pill.stop === "worker" ? {} : { icon: "pause" }), text: stoppedText(pill.stop) };
    case "paused":
      return { tone: "warn", icon: "pause", text: heldText("user_pause"), action: act(t("jobs.resume"), jobs.resume) };
    case "failed":
      return { tone: "danger", text: t("jobs.failed", { count: pill.count }) };
    case "held": {
      const look: PillLook = { tone: "warn", icon: "pause", text: heldText(pill.reason) };
      return pill.reason === "battery" ? { ...look, action: act(t("work.runNow"), resume.runNow) } : look;
    }
    case "progress":
      return {
        tone: "ok",
        text: withPaused(t("jobs.thumbnails", { done: pill.done, total: pill.total })),
        pause: true,
      };
  }
}

/** The pill of phase 4: "Pause for an hour", "Run now", the work run past a hold, the models held or how far, the kinds paused. */
function modelLook(pill: ModelState): PillLook {
  switch (pill.kind) {
    case "pausedUntil":
      return {
        tone: "warn",
        icon: "pause",
        text: t("work.pausedUntil", { time: formatTime(pill.untilMs) }),
        action: act(t("jobs.resume"), jobs.endPause),
      };
    case "runNow":
      return {
        tone: "ok",
        text: t("work.runningNow", { left: leftText(jobs.minutesLeft(pill.untilMs)) }),
        action: act(t("work.stop"), jobs.stopRunNow),
      };
    case "override":
      return {
        tone: "warn",
        icon: "alert",
        text: pastText(jobs.background.value?.overriddenReason),
        action: act(t("work.stop"), jobs.stopRunNow),
      };
    case "heavyHeld":
      return {
        tone: "warn",
        icon: "pause",
        text: modelsHeldText(pill.hold, pill.program),
        action: act(t("work.runNow"), resume.runNow),
      };
    case "kindsPaused":
      return {
        tone: "warn",
        icon: "pause",
        text: kindsText(pill.count, pill.only),
        action: act(t("jobs.resume"), jobs.resume),
      };
    case "modelsWait":
      return {
        tone: "idle",
        text: t("jobs.modelsWait", { count: pill.count }),
        action: act(t("work.runNow"), resume.runNow),
      };
    case "models":
      return {
        tone: "ok",
        text: withPaused(roleCount(pill.role, pill.done, pill.total)),
        pause: true,
      };
  }
}

/** How the pill looks in a state. */
export function pillLook(pill: PillState): PillLook {
  switch (pill.kind) {
    case "stopped":
    case "paused":
    case "failed":
    case "held":
    case "progress":
      return workLook(pill);
    default:
      return modelLook(pill);
  }
}
