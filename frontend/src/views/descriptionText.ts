// What the Description part of the viewer's panel says (board 83): its
// state in the Queue's words, with a line under it and its one button; the
// fields' names; who made it. Go sends codes; every sentence is in the
// catalogue.

import type * as api from "../api";
import { heldText, holdOf } from "../holds";
import { formatDateTime, t, textFor } from "../i18n";
import { nameOf } from "../modelnames";
import type { IconName, Tone } from "../ui";

/** The one button of a state: describe it now (asks first past a hold), open the Queue, open Models, try again. */
export type LineAction = "describe" | "queue" | "models" | "again" | "folder";

/** A state of the part: its Status, the line under it, and its button. */
export interface Line {
  status: string;
  tone: Tone;
  icon?: IconName;
  detail?: string;
  body?: string;
  action?: LineAction;
  /** A second button beside it: Describe this folder… while not asked (board 97). */
  second?: LineAction;
}

/** The button's words. */
export const actionText = (a: LineAction): string => t(`description.action.${a}`);

/** Not described yet: the backlog comes to it; Describe now puts it first. */
const notYet = (inUse: boolean): Line => ({
  status: t("description.state.none"),
  tone: "idle",
  detail: t("description.state.none.detail"),
  body: t("description.state.none.body"),
  ...(inUse ? { action: "describe" as const } : {}),
});

/** Not described, and nothing describes it until you ask (board 97): Describe now, or its folder. */
const notAsked = (inUse: boolean): Line => ({
  status: t("description.state.notAsked"),
  tone: "idle",
  body: t("description.state.notAsked.body"),
  ...(inUse ? { action: "describe" as const, second: "folder" as const } : {}),
});

/** Held by the governor: why, in the pill's words; Describe now asks first and runs past it. */
function heldLine(reason: string, inUse: boolean): Line {
  const held = holdOf(reason);
  return {
    status: held ? heldText(held.hold, held.program) : t("description.state.held"),
    tone: "warn",
    body: t("description.state.held.body"),
    ...(inUse ? { action: "describe" as const } : {}),
  };
}

/** The server's codes the line waits on that stop it until the owner acts in Models. */
const SERVER_DOWN: readonly string[] = ["ended_twice", "no_program"];

/** Waiting for the model server: starting, not answering, the card's memory; stopped for good after two ends or without llama-server. */
function waitingLine(reason: string): Line {
  if (SERVER_DOWN.includes(reason)) {
    const detail = textFor(`description.server.${reason}`) ?? reason;
    return { status: t("description.state.serverDown"), tone: "danger", icon: "alert", detail, action: "models" };
  }
  const status = textFor(`description.waiting.${reason}`) ?? t("description.waiting.server_down");
  return { status, tone: reason === "server_starts" ? "idle" : "warn" };
}

/** Could not be described: why, in the Queue's words; Try again puts it first. */
const failedLine = (reason: string): Line => ({
  status: t("description.state.failed"),
  tone: "danger",
  icon: "alert",
  detail: textFor(`description.failed.${reason}`) ?? t("description.failed.other"),
  action: "again",
});

/** A state with no description to show: not yet, being written, held, paused, waiting, failed, or no description model in use. */
function emptyLine(d: api.Description, inUse: boolean): Line | null {
  switch (d.state) {
    case "none":
    case "pending":
      return notYet(inUse);
    case "not_asked":
      return notAsked(inUse);
    case "working":
      return { status: t("description.state.working"), tone: "ok", body: t("description.state.working.body") };
    case "held":
      return heldLine(d.reason, inUse);
    case "paused":
      return {
        status: t("hold.paused"),
        tone: "warn",
        icon: "pause",
        body: t("description.state.paused.body"),
        action: "queue",
      };
    case "waiting":
      return waitingLine(d.reason);
    case "failed":
      return failedLine(d.reason);
    case "no_model":
      return {
        status: t("description.state.noModel"),
        tone: "idle",
        icon: "lock",
        body: t("description.state.noModel.body"),
        action: "models",
      };
    default:
      return null;
  }
}

/** The state under the description, or in its place while there is none: none once the model in use described it, and only what holds a new one while an earlier model's is shown. */
export function lineOf(d: api.Description, inUse: boolean): Line | null {
  if (d.text === "") return emptyLine(d, inUse);
  if (d.state === "done" || d.state === "no_model") return null;
  if (d.current && (d.state === "none" || d.state === "pending")) return null;
  return emptyLine(d, inUse);
}

/** An earlier model's description, shown until the model in use writes its own (board 83): the Status that says so. */
export const earlierLine = (): Line => ({
  status: t("description.earlier"),
  tone: "idle",
  detail: t("description.earlier.detail"),
});

/** A field's name in words; the model's own name for one the catalogue does not know. */
export const fieldLabel = (name: string): string => textFor(`description.field.${name}`) ?? name;

/** Who wrote a description and when: the model, its prompt, its time; yours has no model. */
export type Made = Pick<api.Description, "model" | "prompt" | "madeMs" | "current"> & { edited?: boolean };

/** "Made by MiniCPM-V 4.6 · prompt 3 · 2 Dec 2026, 14:10", "the model before" for an earlier one, and "Edited by you · date" for your words (board 96). */
export function madeBy(d: Made): string {
  if (d.edited) return t("description.editedBy", { date: formatDateTime(d.madeMs) });
  const values = { model: nameOf(d.model), version: d.prompt, date: formatDateTime(d.madeMs) };
  return t(d.current ? "description.madeBy" : "description.madeBy.earlier", values);
}

/** The folded part on one line: the description, or its state. */
export function summaryOf(d: api.Description, inUse: boolean): string {
  if (d.text !== "") return d.text;
  return emptyLine(d, inUse)?.status ?? "";
}
