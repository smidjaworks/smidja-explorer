// A tag put on by itself (board 262, ADR 0085): the owner's rules, each a
// tag and how sure the image model has to be of it; what the rule of the
// tag chosen would do now, and what it has done. A rule that would tag
// files at once asks first, with the files it is least sure of; what a run
// did is taken back in one step of undo.

import { batch, signal } from "@preact/signals";
import * as api from "./api";
import { latest } from "./latest";
import { live } from "./live";
import { attempt, complain } from "./problem";
import { openGroupView } from "./tabs";

/** The least and the most sure a rule may ask the image model to be, in per cent (Go's contracts.AutoMin and AutoMax). */
export const MIN = 50;
export const MAX = 99;
/** Where a rule starts: few files, few mistakes. */
export const START = 95;
/** How many files the question shows, and how many Show them all opens at most. */
const FEW = 6;
const MOST = 1000;

/** The rules, by tag; a tag without one is off at START. */
export const rules = signal<ReadonlyMap<number, api.AutoRule>>(new Map());

/** What the rule of a tag would do now, and its runs; null until read. */
export interface OfTag {
  tag: number;
  /** Whether they are counted for a rule that asks both scores. */
  sure: boolean;
  /** How many files it would tag from each percentage, the first from MIN; null while they are counted. */
  counts: readonly number[] | null;
  runs: readonly api.AutoRun[];
}
export const ofTag = signal<OfTag | null>(null);

/** The question before a rule tags files: the rule, how many, and the files it is least sure of. */
export interface Asking {
  rule: api.AutoRule;
  /** The tag's name, as shown. */
  name: string;
  count: number;
  files: readonly api.FileRow[];
  scores: readonly number[];
}
export const asking = signal<Asking | null>(null);

const ruleReads = latest();
const countReads = latest();
const runReads = latest();

/** Reads the rules again. */
export const load = (): Promise<void> =>
  ruleReads.read(api.autoRules, (l) => (rules.value = new Map(l.map((r) => [r.tag, r]))), complain);

/** The rule of a tag, stored or the one it starts from. */
export const ruleOf = (tag: number): api.AutoRule =>
  rules.value.get(tag) ?? { tag, percent: START, on: false, sure: false };

/** The tags whose rule is on. */
export const tagsOn = (): ReadonlySet<number> =>
  new Set([...rules.value.values()].filter((r) => r.on).map((r) => r.tag));

/** The percentage typed; null for one a rule cannot ask for. */
export function percentOf(text: string): number | null {
  const n = Number(text.trim());
  return text.trim() !== "" && Number.isInteger(n) && n >= MIN && n <= MAX ? n : null;
}

/** How many files a rule of the tag would tag now from the percentage; null while they are counted. */
export function countFrom(tag: number, percent: number, sure: boolean): number | null {
  const now = ofTag.value;
  return now?.tag === tag && now.sure === sure && now.counts ? (now.counts[percent - MIN] ?? 0) : null;
}

/** The runs of a tag's rule with files left. */
export const runsOf = (tag: number): readonly api.AutoRun[] => (ofTag.value?.tag === tag ? ofTag.value.runs : []);

/** Reads what the tag's rule would do and has done, afresh for another tag or choice; the numbers shown stay until the new ones come. */
export async function loadTag(tag: number, sure = ruleOf(tag).sure): Promise<void> {
  if (ofTag.value?.tag !== tag || ofTag.value.sure !== sure)
    ofTag.value = { tag, sure, counts: null, runs: runsOf(tag) };
  const put = (part: Partial<OfTag>): void => {
    if (ofTag.value?.tag === tag) ofTag.value = { ...ofTag.value, ...part };
  };
  await Promise.all([
    countReads.read(
      () => api.autoWould(tag, MAX, sure, 1),
      (w) => put({ counts: w.counts }),
      complain,
    ),
    runReads.read(
      () => api.autoRuns(tag),
      (runs) => put({ runs }),
      complain,
    ),
  ]);
}

/** Stops counting for a tag no longer shown. */
export const leaveTag = (): void => countReads.drop();

let changes = 0; // the changes asked for: one still counting when another comes is dropped

/** Stores a rule. */
async function save(rule: api.AutoRule): Promise<boolean> {
  if (!(await attempt(() => api.setAutoRule(rule)))) return false;
  await load();
  return true;
}

/**
 * Changes a tag's rule. One that is on and would tag files now asks first; any other is stored at once.
 * Resolves to whether it was stored.
 */
export async function change(rule: api.AutoRule, name: string): Promise<boolean> {
  const was = ruleOf(rule.tag);
  if (rules.value.has(rule.tag) && was.on === rule.on && was.percent === rule.percent && was.sure === rule.sure)
    return false;
  const mine = ++changes;
  if (!rule.on) return save(rule);
  let would: api.AutoWould | null = null;
  if (!(await attempt(async () => (would = await api.autoWould(rule.tag, rule.percent, rule.sure, FEW))))) return false;
  if (mine !== changes) return false;
  return askOrSave(rule, name, would);
}

/** Asks when the rule would tag files, else stores it. */
function askOrSave(rule: api.AutoRule, name: string, would: api.AutoWould | null): Promise<boolean> {
  const count = would?.counts[rule.percent - MIN] ?? 0;
  if (!would || count === 0) return save(rule);
  asking.value = { rule, name, count, files: would.files, scores: would.scores };
  return Promise.resolve(false);
}

/** Closes the question; the rule stays as it was. */
export const cancel = (): void => void (asking.value = null);

/** Yes: the rule is stored, and its files are tagged in the background. */
export async function confirm(): Promise<void> {
  const open = asking.value;
  asking.value = null;
  if (open) await save(open.rule);
}

/** Opens the files the rule would tag, the least sure first, as a view of their own; the question closes. */
export async function showAll(view: { title: string; body: string }): Promise<void> {
  const open = asking.value;
  if (!open) return;
  await attempt(async () => {
    const { files } = await api.autoWould(open.rule.tag, open.rule.percent, open.rule.sure, MOST);
    batch(() => {
      asking.value = null;
      openGroupView(files, view);
    });
  });
}

/** Takes the tag off the files of a run, one step of undo. */
export async function takeBack(tag: number, run: api.AutoRun): Promise<void> {
  if (await attempt(() => api.takeBackAutoRun(tag, run.atMs))) await loadTag(tag);
}

/** Whether a rule put the tag on the file and the owner has not said anything of it (Go's contracts.RuleMade). */
export const ruleMade = (on: api.TagOnFile): boolean =>
  (on.producers ?? []).includes("auto_tag") && !(on.producers ?? []).includes("manual");

// Kept up to date with Go (live.ts).
live("tagrules", { booted: () => void load(), readAgain: () => void load() });
