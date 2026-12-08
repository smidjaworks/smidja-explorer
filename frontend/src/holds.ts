// Why background work waits, is held or has stopped, read from Go's reason
// codes (api.REASON_*, api.JOB_WAIT*; ADR 0021, 0047 §12, board 6), and
// said in words: one parse and one text each, so the pill, the Queue, the
// tray, the viewer and the dialogs of the exchange and the transfers say a
// hold the same way. The catalogue has a few words per code (`hold.<code>`,
// `stop.<code>`) and the whole sentences around them.

import * as api from "./api";
import * as bg from "./bgrules";
import { formatTime, t } from "./i18n";

/** The holds Go names by a code alone: the owner's pause, and the governor's (ADR 0021, 0047 §12). */
const PLAIN_HOLDS = [
  api.REASON_USER_PAUSE,
  api.REASON_GAME,
  api.REASON_BATTERY,
  api.REASON_GPU_BUSY,
  api.REASON_SCHEDULE,
  api.REASON_MANUAL,
  api.REASON_GPU_MEMORY,
] as const;

/** Why work is held: one of those, or a program of the owner's list. */
export type Hold = (typeof PLAIN_HOLDS)[number] | "program";

/** A hold, with the program's name for a listed one ("" for the others). */
export interface Held {
  hold: Hold;
  program: string;
}

/** The hold of a reason Go sent; null for none, or for one with no words (the short check of the card). */
export function holdOf(reason: string | undefined): Held | null {
  if (!reason) return null;
  if (reason.startsWith(api.REASON_PROGRAM))
    return { hold: "program", program: reason.slice(api.REASON_PROGRAM.length) };
  const hold = PLAIN_HOLDS.find((h) => h === reason);
  return hold ? { hold, program: "" } : null;
}

/** Whether a reason Go sent is your own pause. */
export const yourPause = (reason: string | undefined): boolean => reason === api.REASON_USER_PAUSE;

/** What stops the work until the owner acts, by how serious it is (boards 28 and 44): library.db is damaged, the data drive is full, a write failed, the worker gave up. */
export type Stop = "library_damaged" | "disk_full" | "write_failed" | "worker";

const STOPS = [api.REASON_LIBRARY_DAMAGED, api.REASON_DISK_FULL, api.REASON_WRITE_FAILED] as const;

/** The stop a reason Go sent names; null for none. The worker's stop comes from its state, not a reason. */
export const stopOf = (reason: string | undefined): Stop | null => STOPS.find((s) => s === reason) ?? null;

/** What a line waits for: another line (its kind in `line`), more tags, image similarity to go quiet, its time, or nothing (watching the folders, a check that passed). */
export type Wait = "line" | "more_tags" | "quiet" | "schedule" | "watching" | "passed";

const WAITS = [
  api.JOB_WAIT_MORE_TAGS,
  api.JOB_WAIT_QUIET,
  api.JOB_WAIT_SCHEDULE,
  api.JOB_WAIT_WATCHING,
  api.JOB_CHECK_PASSED,
] as const;

/** What a line's reason says it waits for; null for a reason that is no wait. */
export function waitOf(reason: string): { wait: Wait; line: string } | null {
  if (reason.startsWith(api.JOB_WAITS_FOR)) return { wait: "line", line: reason.slice(api.JOB_WAITS_FOR.length) };
  const wait = WAITS.find((w) => w === reason);
  return wait ? { wait, line: "" } : null;
}

/** Why work is held, in a few words for a sentence around them: "a full-screen program is in front". */
export function holdWhy(hold: Hold, program = ""): string {
  if (hold === "program") return t("hold.program", { name: program });
  if (hold === "schedule") return t("hold.schedule", { time: formatTime(bg.hourMs(bg.rules().from)) });
  return t(`hold.${hold}`);
}

/** A hold in a sentence of its own, as the pill, a line and the tray say it: "Held: a full-screen program is in front"; the owner's pause "Paused by you". */
export function heldText(hold: Hold, program = ""): string {
  return hold === "user_pause" ? t("hold.paused") : t("hold.held", { why: holdWhy(hold, program) });
}

/** A hold of the models only, while the rest of the work goes on or is done, as the pill and the Queue's heading say it: "Models held: a full-screen program is in front" (boards 61, 85). */
export const modelsHeldText = (hold: Hold, program = ""): string =>
  t("hold.modelsHeld", { why: holdWhy(hold, program) });

/** The hold your override runs the work past (BackgroundState.overriddenReason), in a few words; null while none is in the way, or for one with no words. */
export function pastWhy(reason: string | undefined): string | null {
  const held = holdOf(reason);
  return held && held.hold !== "user_pause" ? holdWhy(held.hold, held.program) : null;
}

/** The work run past a hold by your override, in a sentence, as the pill and the Queue's heading say it: "Running past the hold: a full-screen program is in front"; "Running past the holds" while none is in the way. */
export function pastText(reason: string | undefined): string {
  const why = pastWhy(reason);
  return why ? t("hold.past", { why }) : t("hold.pastNone");
}

/** The words of a hold Go sent as a reason; "Held" for one this UI has no words for. */
export function heldFor(reason: string): string {
  const held = holdOf(reason);
  return held ? heldText(held.hold, held.program) : t("hold.unknown");
}

/** Why the work stopped, in a few words: "the data drive is full". */
export const stopWhy = (stop: Stop): string => t(`stop.${stop}`);

/** A stop in a sentence of its own: "Stopped: the data drive is full". */
export const stoppedText = (stop: Stop): string => t("stop.stopped", { why: stopWhy(stop) });

/** Why a pass stopped, in a few words, from the reason Go sent: a hold or a stop; null for one with no words. */
export function stoppedWhy(reason: string): string | null {
  const held = holdOf(reason);
  if (held) return holdWhy(held.hold, held.program);
  const stop = stopOf(reason);
  return stop ? stopWhy(stop) : null;
}
