// The Queue's sections (board 110): the list at its left jumps to each and
// follows the scroll; a segment of the status bar opens the Queue at one;
// Ctrl+Up and Ctrl+Down step through them. Upkeep and Started elsewhere fold
// while they have nothing to say and open by themselves when they do. Only
// what needs you (board 110 D12, board 137) leaves the summary, the kinds of
// work with a card that needs the owner, with only those cards, the failed
// files when there are any and the worker when it failed.

import { signal } from "@preact/signals";
import * as api from "./api";
import * as lines from "./queuelines";
import { screen } from "./tabs";

/** A section of the Queue's one page, in its order. */
export type Section =
  | "summary"
  | "now"
  | "files"
  | "models"
  | "found"
  | "upkeep"
  | "elsewhere"
  | "failed"
  | "activity"
  | "processed"
  | "worker";

/** The sections before the kinds of work, which are always there. */
export const HEAD = ["summary", "now"] as const satisfies readonly Section[];

/** The sections after the kinds of work, but the failed files: one column of the page, in this order. */
const SIDE = ["activity", "processed", "worker"] as const satisfies readonly Section[];

/** A section after the kinds of work. */
export type TailSection = "failed" | (typeof SIDE)[number];

/** Whether the page is too narrow for two columns under the kinds of work: they stand one under the other. */
export const stacked = signal(false);

/** The sections after the kinds of work, as the page draws them: the failed files are the right column, read last; stacked they come first, not buried under the rest. */
export const tail = (): readonly TailSection[] => (stacked.value ? ["failed", ...SIDE] : [...SIDE, "failed"]);

/** The section the page shows at its top: its row in the list is current. */
export const current = signal<Section>("summary");

/** The section asked for: the page scrolls to it and clears this. */
export const wanted = signal<Section | null>(null);

/** The groups the owner opened while they had nothing to say; reset when the app starts. */
export const opened = signal<ReadonlySet<lines.GroupId>>(new Set());

/** Only what needs you: on, the Queue shows only what waits on the owner. Off at each opening. */
export const onlyNeeds = signal(false);

/** Whether a card needs the owner: failed or stopped, held, paused, with files that failed, or asking about a name. */
export function needsYou(l: api.JobStatus, workerState: string | undefined): boolean {
  const state = lines.cardState(l, workerState);
  return state === "failed" || state === "held" || state === "paused" || l.failed > 0 || l.reason === api.JOB_ASKING;
}

/** The groups shown: every one, or with Only what needs you those with a card that needs the owner, with only those cards. */
export function shownGroups(workerState: string | undefined): lines.Group[] {
  const all = lines.groups();
  if (!onlyNeeds.value) return all;
  return all
    .map((g) => ({ id: g.id, lines: g.lines.filter((l) => needsYou(l, workerState)) }))
    .filter((g) => g.lines.length > 0);
}

/** Whether a part after the kinds of work is shown: every one, or with Only what needs you the failed files when there are some and the worker when it failed. */
export function partShown(section: Section, workerState: string | undefined): boolean {
  if (!onlyNeeds.value) return true;
  if (section === "failed") return lines.failedAll() > 0;
  return section === "worker" && workerState === "failed";
}

/** The sections on the page now: a group's only while it is shown. */
export function sections(workerState?: string): Section[] {
  const head = onlyNeeds.value ? HEAD.filter((x) => x === "summary") : HEAD;
  const after = tail().filter((x) => partShown(x, workerState));
  return [...head, ...shownGroups(workerState).map((g) => g.id), ...after];
}

/** Shows a section: the page scrolls to its top. */
export function goTo(section: Section): void {
  current.value = section;
  wanted.value = section;
}

/** The section before or after the current one, held at both ends. */
export function stepped(by: 1 | -1, among: readonly Section[] = sections()): Section {
  const at = among.indexOf(current.value);
  const next = Math.min(among.length - 1, Math.max(0, at + by));
  return among[next] ?? current.value;
}

/** Steps to the section before or after, among those shown. */
export const step = (by: 1 | -1, workerState?: string): void => goTo(stepped(by, sections(workerState)));

/** Where a section's top is, in the page's pixels from its top. */
export interface SectionTop {
  section: Section;
  top: number;
}

/** How far under the page's top a section's heading may be and still count as shown. */
const NEAR = 24;

/** The section at the page's top: the lowest of those whose top is at or above it, of two side by side the first; the first of all when none is. */
export function atTop(tops: readonly SectionTop[]): Section | null {
  let found: SectionTop | undefined;
  for (const t of tops) if (t.top <= NEAR && (found === undefined || t.top > found.top)) found = t;
  return (found ?? tops[0])?.section ?? null;
}

/** Whether a group has nothing to say: every kind of upkeep up to date, nothing started elsewhere. */
export function quiet(group: lines.Group): boolean {
  if (group.id === "elsewhere") return group.lines.length === 0;
  if (group.id !== "upkeep") return false;
  return group.lines.every((l) => lines.cardState(l) === "idle" && l.failed === 0);
}

/** Whether a group is drawn open: always while it has something to say, else when the owner opened it. */
export const isOpen = (group: lines.Group): boolean => !quiet(group) || opened.value.has(group.id);

/** Opens or folds a quiet group. */
export function fold(id: lines.GroupId, open: boolean): void {
  const next = new Set(opened.value);
  if (open) next.add(id);
  else next.delete(id);
  opened.value = next;
}

/** What a group's row in the list says beside it: failed files as an alert count, else held, paused or working. */
export interface GroupMark {
  failed: number;
  state: "held" | "paused" | "working" | "failed" | null;
}

/** The mark of a group's row, from its cards' states. */
export function markOf(group: lines.Group, workerState: string | undefined): GroupMark {
  const failed = group.lines.reduce((n, l) => n + l.failed, 0);
  const states = group.lines.map((l) => lines.cardState(l, workerState));
  const first = (["failed", "held", "paused", "working"] as const).find((s) => states.includes(s)) ?? null;
  return { failed, state: first };
}

/** The files in hand now, over every lane: the Now row's count. */
export const inHand = (lanes: readonly api.Lane[]): number => lanes.reduce((n, l) => n + l.files.length, 0);

/** Back to the top and nothing opened: for tests. */
export function reset(): void {
  onlyNeeds.value = false;
  stacked.value = false;
  current.value = "summary";
  wanted.value = null;
  opened.value = new Set();
}

// The queue's tab (board 110): it opens at a section.
screen("queue", { aim: goTo });
