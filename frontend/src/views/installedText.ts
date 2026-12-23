// The words of Installed's rows in the Extensions tab (board 224, X5):
// the line under each extension, where it shows and what it did last, or
// what is hidden while it is off; its one Status when something waits;
// and the summary over the list.

import type { Extension } from "../api";
import { stateOf, type StateCode } from "../extensionstate";
import { formatDateTime, formatList, t } from "../i18n";
import type { ListingState } from "../ui";
import { stateText } from "./extensionText";

/** Where it shows: in the viewer, in a tab of its own, in the menus; in that order. */
function placesOf(e: Extension): string[] {
  const out: string[] = [];
  if (e.places.some((p) => p.in === "viewer")) out.push(t("extab.where.viewer"));
  if (e.places.some((p) => p.in === "tab")) out.push(t("extab.where.tab"));
  if (e.commands.length > 0) out.push(t("extab.where.menus"));
  return out;
}

/** Where it shows, in one sentence. */
function whereText(e: Extension): string {
  const places = placesOf(e);
  return places.length > 0 ? t("extab.where", { places: formatList(places) }) : t("extab.where.none");
}

/** What it did last: when it was last used, that the last call failed, or that it was not used yet. */
function lastText(e: Extension): string {
  const last = e.lastCall;
  if (last.atMs <= 0) return t("extab.last.none");
  const when = formatDateTime(last.atMs);
  return last.result === "ok" ? t("extab.last.used", { when }) : t("extab.last.failed", { when });
}

/** The line of its row: off, what is hidden; else where it shows and what it did last. */
export function rowLine(e: Extension, allOn: boolean): string {
  if (!allOn) return t("extab.line.allOff");
  if (!e.on) return placesOf(e).length > 0 ? t("extab.line.off") : t("extab.line.offNothing");
  return t("extab.line", { where: whereText(e), last: lastText(e) });
}

/** Each state's look as its row's one Status: an update, a failure, a revocation; the rest that wait a warning; none for on, off and all off. */
const LOOKS: Readonly<Record<StateCode, ListingState>> = {
  on: "none",
  off: "none",
  allOff: "none",
  updateWaiting: "update",
  failures: "failed",
  failing: "failed",
  revoked: "revoked",
  review: "below",
  asksMore: "below",
  changed: "below",
  needs: "below",
  needsRuntime: "below",
  notReachable: "below",
  otherExtension: "below",
  needsNewerApp: "below",
  tooOld: "below",
  notReady: "below",
  belowLevel: "below",
};

/** Its row's one Status, only when something waits (board 224): none while on, off or all off. */
export function rowState(e: Extension, allOn: boolean, listed: string): { state: ListingState; label: string } {
  const code = stateOf(e, allOn, listed);
  const state = LOOKS[code];
  if (state === "none") return { state, label: "" };
  if (code === "updateWaiting") {
    return { state, label: t("extab.row.waiting", { version: e.waiting !== "" ? e.waiting : listed }) };
  }
  return { state, label: stateText(e, allOn, listed).label };
}

/** The summary over the list: how many are on and off, and how many updates wait. */
export function installedSummary(list: readonly Extension[], waiting: number): string {
  const on = list.filter((e) => e.on).length;
  const counts = t("extab.summary", { on, off: list.length - on });
  return waiting > 0 ? t("extab.summary.updates", { counts, count: waiting }) : counts;
}
