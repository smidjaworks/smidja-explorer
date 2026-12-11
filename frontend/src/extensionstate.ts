// What Settings › Extensions makes of Go's codes (boards 189, 191, 193 and
// 201), pure: an extension's state as the one Status of its row, the
// filters, its trust, the profile's permissions (as Go sends the table)
// grouped as the owner reads them, and a failure's words (failureText, the
// one wording of every place). The words are the catalogue's (`ext.state.*`, `ext.perm.*`, `ext.failure.*`).

import type { Extension } from "./api";
import { t, type MessageKey } from "./i18n";

/** An extension's state, in the order they win (board 189, 9). */
export type StateCode =
  | "allOff"
  | "revoked"
  | "failures"
  | "changed"
  | "needs"
  | "needsRuntime"
  | "review"
  | "asksMore"
  | "updateWaiting"
  | "belowLevel"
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
  revoked: "danger",
  failures: "danger",
  changed: "warn",
  needs: "warn",
  needsRuntime: "warn",
  review: "warn",
  asksMore: "warn",
  updateWaiting: "warn",
  belowLevel: "warn",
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

/** What its reach says, while it is on; null when it is well. Unavailable and needs_runtime are read before (stateOf). */
function reachState(e: Extension): StateCode | null {
  switch (e.reach) {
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

/** An extension's state: the switch for all first, then why it is off, then what it needs, then on or off; listed is the update its source's list offers, "" for none. */
export function stateOf(e: Extension, allOn: boolean, listed = ""): StateCode {
  if (!allOn) return "allOff";
  return blockedState(e) ?? noticedState(e, listed) ?? (e.on ? (reachState(e) ?? "on") : "off");
}

/** Why it is off or cannot run, if it is: what the owner must act on first. */
function blockedState(e: Extension): StateCode | null {
  if (e.off === "revoked") return "revoked";
  if (e.off === "failures") return "failures";
  if (e.off === "changed") return "changed";
  if (e.reach === "unavailable") return "needs";
  if (e.reach === "needs_runtime") return "needsRuntime";
  return null;
}

/** What it asks of the owner while it may run: a review, more permissions, an update, its level. */
function noticedState(e: Extension, listed: string): StateCode | null {
  if (needsReview(e)) return "review";
  if (e.asksMore.length > 0) return "asksMore";
  if (e.waiting !== "" || (listed !== "" && listed !== e.version)) return "updateWaiting";
  if (e.belowLevel) return "belowLevel";
  return null;
}

/** The list's filters (board 189, 5). */
export type Filter = "all" | "on" | "attention";
export const FILTERS: readonly Filter[] = ["all", "on", "attention"];

/** Whether a state needs the owner: every one but On, Off and All off (the switch for all, which the page's banner says once). */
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

/** Its trust: revoked, else the level of the version installed: its source's (Reviewed, Verified publisher, Signed), or a file's signature. */
export function trustOf(e: Extension): "signed" | "unsigned" | "revoked" | "verified" | "reviewed" {
  if (e.off === "revoked") return "revoked";
  if (e.level === "reviewed") return "reviewed";
  if (e.level === "verified-publisher") return "verified";
  return e.signer === "" ? "unsigned" : "signed";
}

/** Its name in a language: that language's, else English, else any, else its ID. */
export function textIn(text: Readonly<Record<string, string>>, lang: string, fallback: string): string {
  return text[lang] ?? text["en"] ?? Object.values(text)[0] ?? fallback;
}

/** The groups of permissions, in the order the owner reads them (board 201). */
export type PermGroup = "give" | "read" | "write" | "place" | "event";
export const PERM_GROUPS: readonly PermGroup[] = ["give", "read", "write", "place", "event"];

/** How the profile offers a permission: always given, ticked, unticked, or unticked with a warning. */
export type PermDefault = "always" | "ticked" | "unticked" | "warned";
const DEFAULTS: readonly PermDefault[] = ["always", "ticked", "unticked", "warned"];

/** A row of the profile's table, as Go sends it (internal/extensions/permissions.go): its group and its default. */
export interface ProfilePermission {
  group: PermGroup;
  offered: PermDefault;
}

/** The profile's permissions by name; the words are the catalogue's `ext.perm.<name>`. */
export type Profile = ReadonlyMap<string, ProfilePermission>;

const isGroup = (g: string): g is PermGroup => PERM_GROUPS.some((x) => x === g);
const isDefault = (d: string): d is PermDefault => DEFAULTS.some((x) => x === d);

/** One the profile lacks, or a group or default this version does not know: given, and unticked. */
const UNKNOWN: ProfilePermission = { group: "give", offered: "unticked" };

/** The profile from Go's rows. */
export function profileFrom(rows: readonly { name: string; group: string; offered: string }[]): Profile {
  return new Map(
    rows.map((r) => [
      r.name,
      {
        group: isGroup(r.group) ? r.group : UNKNOWN.group,
        offered: isDefault(r.offered) ? r.offered : UNKNOWN.offered,
      },
    ]),
  );
}

/** A permission's row of the profile; one it lacks reads as given, unticked. */
export const profileOf = (profile: Profile, name: string): ProfilePermission => profile.get(name) ?? UNKNOWN;

/** Whether the profile offers it ticked: always given, or ticked. */
export const offeredTicked = (p: ProfilePermission): boolean => p.offered === "always" || p.offered === "ticked";

/** Of permissions new to the owner, those a review ticks at first: what the profile offers ticked. Both reviews tick so. */
export const offeredTicks = (profile: Profile, names: readonly string[]): string[] =>
  names.filter((p) => offeredTicked(profileOf(profile, p)));

/** What the review ticks at first: of what it asked, what is granted or offered ticked; of what it asks anew, what is offered ticked. */
export const reviewTicks = (profile: Profile, e: Extension): string[] => [
  ...e.asked.filter((p) => e.granted.includes(p) || offeredTicked(profileOf(profile, p))),
  ...offeredTicks(
    profile,
    e.asksMore.filter((p) => !e.asked.includes(p)),
  ),
];

/** The ticks with one permission ticked or not; one always given stays. */
export function tick(profile: Profile, ticked: readonly string[], name: string, on: boolean): string[] {
  if (profileOf(profile, name).offered === "always") return [...ticked];
  const rest = ticked.filter((p) => p !== name);
  return on ? [...rest, name] : rest;
}

/** The words of each failure of a call by its kind (internal/extensions/call), and of a run's refusal by its reason. */
const FAILURES = {
  refused: "ext.failure.refused",
  dropped: "ext.failure.dropped",
  timed_out: "ext.failure.timed_out",
  cancelled: "ext.failure.cancelled",
  too_large: "ext.failure.too_large",
  not_json: "ext.failure.not_json",
  invalid: "ext.failure.invalid",
  error: "ext.failure.error",
  request: "ext.failure.request",
  other_app: "ext.failure.other_app",
  needs_newer_app: "ext.failure.needs_newer_app",
  too_old: "ext.failure.too_old",
  extension_start: "ext.failure.extension_start",
  extension_off: "ext.failure.extension_off",
  extensions_off: "ext.failure.extensions_off",
  extension_no_files: "ext.failure.extension_no_files",
} as const satisfies Readonly<Record<string, MessageKey>>;

/** A failure's kind the catalogue has words for. */
export type FailureCode = keyof typeof FAILURES;
/** The key of a failure's words. */
export type FailureKey = (typeof FAILURES)[FailureCode];

const isFailureCode = (code: string): code is FailureCode => Object.hasOwn(FAILURES, code);

/** The key of a failure's words; undefined for a kind the catalogue lacks. */
export const failureKey = (code: string): FailureKey | undefined => (isFailureCode(code) ? FAILURES[code] : undefined);

/** A failure's words: the key of its kind (a kind the catalogue lacks is `ext.failure.other`, never shown raw) and the tool's code, "" for none. */
export interface FailureWords {
  key: FailureKey | "ext.failure.other";
  values: { code: string };
}

/** The one reading of a failure (a call's kind and the tool's code) that the rows, the call log and the toasts write. */
export const failureWords = (kind: string, code: string): FailureWords => ({
  key: failureKey(kind) ?? "ext.failure.other",
  values: { code },
});

/** A failure in words, the one wording of every place: the tool's own message for an error when it sent one, else the app's words for its kind, with the tool's code: Timed out, Error: internal. */
export function failureText(kind: string, code: string, message = ""): string {
  const { key, values } = failureWords(kind, code);
  const said = kind === "error" && message !== "" ? message : t(key);
  return values.code === "" ? said : t("ext.failure.withCode", { failure: said, code: values.code });
}

/** A key's fingerprint as a person reads it (board 192): its body in groups of four, upper case; "" stays "". */
export function groupedKey(fingerprint: string): string {
  const body = fingerprint.replace(/^ed25519:/, "").toUpperCase();
  return (body.match(/.{1,4}/g) ?? []).join(" ");
}
