// What Settings › Extensions makes of Go's codes (boards 189, 191, 193 and
// 201), pure: an extension's state as the one Status of its row, the
// filters, its trust, and the profile's permissions grouped as the owner
// reads them. The words are the catalogue's (`ext.state.*`, `ext.perm.*`).

import type { Extension } from "./api";

/** An extension's state, in the order they win (board 189, 9). */
export type StateCode =
  | "allOff"
  | "failures"
  | "changed"
  | "needs"
  | "needsRuntime"
  | "review"
  | "asksMore"
  | "updateWaiting"
  | "notReachable"
  | "otherExtension"
  | "needsNewerApp"
  | "tooOld"
  | "failing"
  | "notReady"
  | "on"
  | "off";

/** A Status's colour. */
export type StateTone = "ok" | "warn" | "danger" | "idle";

const TONES: Readonly<Record<StateCode, StateTone>> = {
  allOff: "idle",
  failures: "danger",
  changed: "warn",
  needs: "warn",
  needsRuntime: "warn",
  review: "warn",
  asksMore: "warn",
  updateWaiting: "warn",
  notReachable: "warn",
  otherExtension: "warn",
  needsNewerApp: "warn",
  tooOld: "warn",
  failing: "warn",
  notReady: "warn",
  on: "ok",
  off: "idle",
};

export const toneOf = (code: StateCode): StateTone => TONES[code];

/** What its reach says, while it is on; null when it is well. */
function reachState(e: Extension): StateCode | null {
  switch (e.reach) {
    case "unavailable":
      return "needs";
    case "not_reachable":
      return "notReachable";
    case "other_extension":
      return "otherExtension";
    case "needs_newer_app":
      return "needsNewerApp";
    case "too_old":
      return "tooOld";
    case "failing":
      return "failing";
    case "not_ready":
      return "notReady";
    default:
      return null;
  }
}

/** A tool the app starts whose command is not the one the owner agreed to: Review before it runs. */
export const needsReview = (e: Extension): boolean => e.run.command !== "" && e.run.agreed !== e.run.command;

/** An extension's state: the switch for all first, then why it is off, then what it needs, then on or off. */
export function stateOf(e: Extension, allOn: boolean): StateCode {
  if (!allOn) return "allOff";
  if (e.off === "failures") return "failures";
  if (e.off === "changed") return "changed";
  if (e.reach === "unavailable") return "needs";
  if (e.reach === "needs_runtime") return "needsRuntime";
  if (needsReview(e)) return "review";
  if (e.asksMore.length > 0) return "asksMore";
  if (e.waiting !== "") return "updateWaiting";
  if (!e.on) return "off";
  return reachState(e) ?? "on";
}

/** The list's filters (board 189, 5). */
export type Filter = "all" | "on" | "attention";
export const FILTERS: readonly Filter[] = ["all", "on", "attention"];

/** Whether a state needs the owner: every one but On and Off. */
export const needsAttention = (code: StateCode): boolean => code !== "on" && code !== "off" && code !== "allOff";

/** Whether an extension shows under a filter. */
export function shownBy(filter: Filter, e: Extension, allOn: boolean): boolean {
  if (filter === "on") return e.on;
  if (filter === "attention") return needsAttention(stateOf(e, allOn));
  return true;
}

/** How many need the owner: the sidebar row's alert count. */
export const attentionCount = (list: readonly Extension[], allOn: boolean): number =>
  list.filter((e) => needsAttention(stateOf(e, allOn))).length;

/** Its trust: signed by a key, or not. Verified and Reviewed come with the catalogue. */
export const trustOf = (e: Extension): "signed" | "unsigned" => (e.signer === "" ? "unsigned" : "signed");

/** Its name in a language: that language's, else English, else any, else its ID. */
export function textIn(text: Readonly<Record<string, string>>, lang: string, fallback: string): string {
  return text[lang] ?? text["en"] ?? Object.values(text)[0] ?? fallback;
}

/** The groups of permissions, in the order the owner reads them (board 201). */
export type PermGroup = "give" | "read" | "write" | "place" | "event";
export const PERM_GROUPS: readonly PermGroup[] = ["give", "read", "write", "place", "event"];

/** How the profile offers a permission: always given, ticked, unticked, or unticked with a warning. */
export type PermDefault = "always" | "ticked" | "unticked" | "warned";

/** A row of the profile's table (internal/extensions/permissions.go): its group and its default. */
export interface ProfilePermission {
  group: PermGroup;
  offered: PermDefault;
}

/** Profile 1's permissions, as internal/extensions holds them; the words are the catalogue's `ext.perm.<name>`. */
export const PROFILE: Readonly<Record<string, ProfilePermission>> = {
  "file.facts": { group: "give", offered: "always" },
  "file.md5": { group: "give", offered: "ticked" },
  "file.sources": { group: "give", offered: "ticked" },
  "file.metadata": { group: "give", offered: "ticked" },
  "file.location": { group: "give", offered: "unticked" },
  "file.description": { group: "give", offered: "ticked" },
  "file.note": { group: "give", offered: "ticked" },
  "file.thumbnail": { group: "give", offered: "ticked" },
  "file.preview": { group: "give", offered: "ticked" },
  "file.path": { group: "give", offered: "unticked" },
  "file.bytes": { group: "give", offered: "warned" },
  "library.read": { group: "read", offered: "ticked" },
  "sources.claim": { group: "write", offered: "ticked" },
  "tags.add": { group: "write", offered: "ticked" },
  "tags.remove": { group: "write", offered: "ticked" },
  "tags.suggest": { group: "write", offered: "ticked" },
  "files.create": { group: "write", offered: "unticked" },
  "ui.viewer": { group: "place", offered: "ticked" },
  "ui.tab": { group: "place", offered: "ticked" },
  "ui.command": { group: "place", offered: "ticked" },
  "ui.settings": { group: "place", offered: "ticked" },
  "events.files": { group: "event", offered: "ticked" },
  "events.tags": { group: "event", offered: "ticked" },
};

/** A permission's row of the profile; one it lacks reads as given, ticked. */
export const profileOf = (name: string): ProfilePermission => PROFILE[name] ?? { group: "give", offered: "ticked" };

/** What the review ticks at first: what is granted, and what the profile offers ticked. */
export const reviewTicks = (e: Extension): string[] =>
  e.asked.filter((p) => e.granted.includes(p) || ["always", "ticked"].includes(profileOf(p).offered));

/** The ticks with one permission ticked or not; one always given stays. */
export function tick(ticked: readonly string[], name: string, on: boolean): string[] {
  if (profileOf(name).offered === "always") return [...ticked];
  const rest = ticked.filter((p) => p !== name);
  return on ? [...rest, name] : rest;
}

/** A key's fingerprint as a person reads it (board 192): its body in groups of four, upper case; "" stays "". */
export function groupedKey(fingerprint: string): string {
  const body = fingerprint.replace(/^ed25519:/, "").toUpperCase();
  return (body.match(/.{1,4}/g) ?? []).join(" ");
}
