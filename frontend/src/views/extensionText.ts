// The words Settings › Extensions makes of Go's codes (boards 189 to 201):
// a row's state, a failure, a permission and its group, a check of Test, a
// line of the call log, a refusal of Add. Each code's words are the
// catalogue's, read by the code; one the catalogue lacks shows as Go sent it,
// but a failure's kind it lacks is "did not answer as expected".

import type { ApiError, Extension, ExtensionCall, ExtensionCheck, ExtensionRun } from "../api";
import { nameOf, profile } from "../extensions";
import {
  failureKey,
  failureText,
  groupedKey,
  PERM_GROUPS,
  profileOf,
  stateOf,
  toneOf,
  trustOf,
  type PermGroup,
  type StateCode,
  type StateTone,
} from "../extensionstate";
import { errorText, formatList, formatTime, t, textFor } from "../i18n";
import type { Permission, PermissionGroup, PermissionWords } from "../ui";

/** A runtime by name: Node.js, Python, Docker; one the catalogue lacks as Go sent it. */
export const runtimeName = (runtime: string): string => textFor(`ext.run.runtime.${runtime}`) ?? runtime;

/** The runtime's check in words: Node 22.11.0 found, or what is wrong with what it needs. */
export function runtimeText(run: ExtensionRun): string {
  const runtime = runtimeName(run.runtime);
  if (run.status === "ready") return t("ext.run.found", { runtime, version: run.version });
  const said = textFor(`ext.run.status.${run.status}`, { runtime, requires: run.requires, version: run.version });
  return said ?? t("ext.run.notChecked", { runtime });
}

/** A row's state as one Status: its tone, its words and a few more after them. */
export interface StateText {
  code: StateCode;
  tone: StateTone;
  label: string;
  detail: string;
}

/** The few words after a state: since when, where, what it needs. */
function detailOf(code: StateCode, e: Extension, listed: string): string {
  switch (code) {
    case "updateWaiting":
      return t("ext.state.updateWaiting.detail", { version: e.waiting !== "" ? e.waiting : listed });
    case "belowLevel":
      return t(`ext.trust.${trustOf(e)}`);
    default:
      return stateDetail(code, e);
  }
}

/** The few words after a state that needs only the extension. */
function stateDetail(code: StateCode, e: Extension): string {
  switch (code) {
    case "allOff":
      return t("ext.state.allOff.detail");
    case "revoked":
      return e.revoked;
    case "changed":
      return t("ext.state.changed.detail");
    case "needs":
      return e.needs[0]?.what ?? "";
    case "notReachable":
      return e.address;
    case "failing":
      return failureText(e.failure, e.failureCode);
    case "needsRuntime":
      return runtimeText(e.run);
    case "review":
      return t("ext.state.review.detail");
    case "asksMore":
      return permissionsText(e.asksMore);
    case "on":
      return e.seenMs > 0 ? t("ext.state.on.seen", { time: formatTime(e.seenMs) }) : "";
    default:
      return "";
  }
}

/** An extension's state in words, for its row and its page; listed is the update its source's list offers, "" for none. */
export function stateText(e: Extension, allOn: boolean, listed = ""): StateText {
  const code = stateOf(e, allOn, listed);
  return { code, tone: toneOf(code), label: t(`ext.state.${code}`), detail: detailOf(code, e, listed) };
}

/** A permission by its name in the catalogue (`ext.perm.<name>`); one it lacks as Go sent it. */
export const permissionLabel = (name: string): string => textFor(`ext.perm.${name}`) ?? name;

/** Permissions by name, as a list in words. */
export const permissionsText = (names: readonly string[]): string => formatList(names.map(permissionLabel));

/** The line under a permission: the tags it may add when it declares them, else what the permission gives. */
function lineOf(tags: readonly string[], name: string): string | undefined {
  if (name === "tags.add" && tags.length > 0) return t("ext.perm.tags.add.named", { tags: formatList(tags) });
  return textFor(`ext.perm.${name}.line`);
}

/** One permission as the list draws it: ticked as `ticked` says, New when `added`. */
function permissionOf(name: string, ticked: readonly string[], added: boolean, tags: readonly string[]): Permission {
  const { group, offered } = profileOf(profile.value, name);
  const line = lineOf(tags, name);
  return {
    id: name,
    label: permissionLabel(name),
    ...(line !== undefined ? { line } : {}),
    kind: group === "write" ? "write" : "give",
    granted: ticked.includes(name) || offered === "always",
    always: offered === "always",
    added,
    warn: offered === "warned" || offered === "unticked",
  };
}

/** Permissions grouped as the owner reads them, each drawn by `item`. */
function grouped(names: readonly string[], item: (name: string) => Permission): PermissionGroup[] {
  const of = (g: PermGroup): string[] => names.filter((p) => profileOf(profile.value, p).group === g);
  return PERM_GROUPS.filter((g) => of(g).length > 0).map((g) => ({
    title: t(`ext.perm.group.${g}`),
    items: of(g).map(item),
  }));
}

/** Every permission an extension asks for: what it asks, then what it asks beyond what was agreed. */
const askedOf = (e: Extension): string[] => [...e.asked, ...e.asksMore.filter((p) => !e.asked.includes(p))];

/** What an extension asks for, grouped as the owner reads it, ticked as `ticked` says. */
export function permissionGroups(e: Extension, ticked: readonly string[]): PermissionGroup[] {
  return grouped(askedOf(e), (p) => permissionOf(p, ticked, e.asksMore.includes(p), e.tags));
}

/** What a listed extension asks for (board 208), read only: grouped as the owner reads it, each shown as asked. */
export const askedGroups = (names: readonly string[]): PermissionGroup[] =>
  grouped(names, (p) => permissionOf(p, names, false, []));

/** Groups under the heading What it asks for: a short list of one group drops the group's title, so one heading says it. */
export function underAsks(groups: PermissionGroup[]): PermissionGroup[] {
  const [only] = groups;
  if (groups.length !== 1 || only === undefined || only.items.length > FOLD_AT) return groups;
  return [{ ...only, title: "" }];
}

/** The words of a long list of permissions. */
export const permissionWords = (): PermissionWords => ({
  newLabel: t("ext.perm.new"),
  givenLabel: (given, of) => t("ext.perm.given", { given, count: of }),
  allLabel: (group) => t("ext.perm.all", { group }),
  moreLabel: (count) => t("ext.perm.more", { count }),
  noneLabel: t("ext.perm.none"),
});

/** The most permissions a list shows whole; past it the groups fold, with a summary over them (board 201). */
export const FOLD_AT = 12;

/** The summary over a long list of `names`: how many are asked, new, may change the library, are off; nothing for a short one. */
function summaryOf(
  names: readonly string[],
  added: readonly string[],
  ticked: readonly string[],
): { summary?: string } {
  if (names.length <= FOLD_AT) return {};
  const writes = names.filter((p) => profileOf(profile.value, p).group === "write").length;
  const off = names.filter((p) => !ticked.includes(p) && profileOf(profile.value, p).offered !== "always").length;
  const fresh = names.filter((p) => added.includes(p)).length;
  const values = { count: names.length, writes, off };
  return { summary: fresh > 0 ? t("ext.perm.summaryNew", { ...values, added: fresh }) : t("ext.perm.summary", values) };
}

/** The summary over the list of what an extension asks for, of the same names its groups show. */
export const permissionSummary = (e: Extension, ticked: readonly string[]): { summary?: string } =>
  summaryOf(askedOf(e), e.asksMore, ticked);

/** The summary over the list of what an update asks anew, each of them new. */
export const newPermissionSummary = (asked: readonly string[], ticked: readonly string[]): { summary?: string } =>
  summaryOf(asked, asked, ticked);

/** The services it says it contacts: its hosts, and the sites of the files' sources when it says so. */
export function contactsOf(e: Extension): string[] {
  const out = [...e.declaresHosts];
  if (e.declaresSourceHosts) out.push(t("ext.contacts.sourceSites"));
  return out;
}

/** A check of Test in words: its name with the hook point, its result, and what it says. */
export function checkText(c: ExtensionCheck): { name: string; result: string; message: string } {
  const named = textFor(`ext.check.${c.check}`) ?? c.check;
  const name = c.hook === "" ? named : t("ext.check.withHook", { check: named, hook: c.hook });
  const result = textFor(`ext.check.status.${c.status}`) ?? c.status;
  const why = c.kind === "" ? "" : failureText(c.kind, c.code);
  return { name, result, message: c.detail !== "" ? c.detail : why };
}

/** A line of the call log's result: ok, or a failure in words. */
export function callResult(c: ExtensionCall): string {
  if (c.result === "ok") return t("ext.calls.ok");
  // The log keeps a call's kind, or the tool's own code of an error.
  return failureKey(c.result) ? failureText(c.result, "") : failureText("error", c.result);
}

/** What the review and the page say of the command a tool starts: the runtime found, how long it stays idle. */
export function runFacts(run: ExtensionRun): { label: string; value: string }[] {
  const out = [{ label: t("ext.run.runtime"), value: runtimeText(run) }];
  if (run.image !== "")
    out.push({
      label: t("ext.run.image"),
      value: t(run.pinned ? "ext.run.pinned" : "ext.run.tagOnly", { image: run.image }),
    });
  out.push({
    label: t("ext.run.now"),
    value: t(run.running ? "ext.run.running" : "ext.run.stopped", { count: run.idleMinutes }),
  });
  return out;
}

/** Why an add was refused: a finding of the manifest or the package in words, else the reason's sentence. */
export function addErrorText(err: ApiError): string {
  if (err.reason === "extension_refused") {
    const code = String(err.values?.["code"] ?? "");
    const path = String(err.values?.["path"] ?? "");
    const finding = textFor(`ext.finding.${code}`);
    if (finding !== undefined) return path === "" ? finding : t("ext.finding.at", { finding, path });
  }
  if (err.reason === "extension_signer") return signerText(err);
  if (err.reason === "extension_unreachable") {
    return t("ext.add.unreachable", {
      failure: failureText(String(err.values?.["kind"] ?? ""), String(err.values?.["code"] ?? "")),
    });
  }
  return errorText(err);
}

/** The title of the review: Install, or Review for one added already. */
export const reviewTitle = (e: Extension, fresh: boolean): string =>
  t(fresh ? "ext.review.title" : "ext.review.again", { name: nameOf(e) });

/** An update refused for its key (board 192): signed by someone else, or not signed when the installed one was. */
function signerText(err: ApiError): string {
  const before = groupedKey(String(err.values?.["before"] ?? ""));
  const signer = String(err.values?.["signer"] ?? "");
  return signer === ""
    ? t("ext.update.signer.none", { before })
    : t("ext.update.signer.other", { before, signer: groupedKey(signer) });
}

/** The permissions an update asks anew (board 192), each marked New, ticked as `ticked` says. */
export const newPermissionGroups = (asked: readonly string[], ticked: readonly string[]): PermissionGroup[] =>
  grouped(asked, (p) => permissionOf(p, ticked, true, []));
