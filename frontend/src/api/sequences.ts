// The UI's calls to Go: sequences, the steps of one drawing (ADR 0061, board 117).
// Only the files of this folder talk to Go (ADR 0019).

import { SequencesChanged as SequencesChangedEvent } from "../../bindings/events";
import type {
  FileRow,
  Sequence as SequenceDTO,
  SequenceBrief,
  SequenceClue,
  SequenceExplain as ExplainDTO,
  SequenceLearning,
  SequenceLook,
  SequencePair as PairDTO,
  SequenceMade,
  SequenceMark,
  SequenceStep,
  SequenceFolder,
  SequenceQuery,
  SuggestedPage as SuggestedPageDTO,
  SuggestedSequence as SuggestedDTO,
} from "../../bindings/reflib/internal/api/models";
import * as SequenceService from "../../bindings/reflib/internal/app/feature/sequencing/sequenceservice";
import type { Stoppable } from "./core";
import { on } from "./internal";

// Every change is one step of undo; Go sends sequences.changed and
// undo.changed after it.

export type {
  SequenceBrief,
  SequenceClue,
  SequenceFolder,
  SequenceLearning,
  SequenceLook,
  SequenceMade,
  SequenceMark,
  SequenceQuery,
  SequenceStep,
};

/** A step's role, in the order a drawing takes; "" is none (api.RoleNone, ...). */
export type StepRole = "" | "sketch" | "lines" | "flats" | "shading" | "final";
export const STEP_ROLES: readonly StepRole[] = ["", "sketch", "lines", "flats", "shading", "final"];
/** A role Go sent, as one of the list; one the UI does not know is none. */
export const roleOf = (code: string): StepRole => STEP_ROLES.find((r) => r === code) ?? "";

/** Whether the owner confirmed a sequence (api.SequenceSuggested, ...). */
export type SequenceState = "suggested" | "confirmed";

/** A sequence with its steps in order, each with its file's row; foundBy are the signals that found it, or "owner". */
export interface Sequence extends Omit<SequenceDTO, "foundBy" | "steps"> {
  foundBy: string[];
  steps: SequenceStep[];
}

/** A sequence with its lists never null. */
const sequenceOf = (s: SequenceDTO): Sequence => ({ ...s, foundBy: s.foundBy ?? [], steps: s.steps ?? [] });

/** The sequence a file is a step of; null for none. */
export const sequenceOfFile = (file: number): Promise<Sequence | null> =>
  SequenceService.Of(file).then((s) => (s ? sequenceOf(s) : null));
/** A sequence by its ID; null once it went. */
export const sequenceById = (id: number): Promise<Sequence | null> =>
  SequenceService.Get(id).then((s) => (s ? sequenceOf(s) : null));
/** How sure a suggestion is, in a word (api.SureAlmost, ...); board 125. */
export type Sure = "almost" | "likely" | "maybe";
/** A code Go sent, as one of the words; one the UI does not know is likely. */
const sureOf = (code: string): Sure => (code === "almost" || code === "maybe" ? code : "likely");

/** A suggestion as the Sequences tab lists it (board 125): the sequence, its first step's folder, how sure. */
export interface SuggestedSequence {
  sequence: Sequence;
  folder: string;
  sure: Sure;
}

/** A page of the Sequences tab: the suggestions, how many the query keeps, how many in all, the folders with one. */
export interface SuggestedPage {
  groups: SuggestedSequence[];
  total: number;
  all: number;
  folders: SequenceFolder[];
}

/** A suggestion with its lists never null. */
const suggestedOf = (g: SuggestedDTO): SuggestedSequence => ({
  sequence: sequenceOf(g.sequence),
  folder: g.folder,
  sure: sureOf(g.sure),
});

/** A page of the suggested sequences the query keeps, in its order (board 125). */
export const suggestedSequences = (q: SequenceQuery, offset: number, limit: number): Stoppable<SuggestedPage> =>
  SequenceService.Suggested(q, offset, limit).then((p: SuggestedPageDTO) => ({
    groups: (p.groups ?? []).map(suggestedOf),
    total: p.total,
    all: p.all,
    folders: p.folders ?? [],
  }));
/** How many suggested sequences there are: the sidebar's count. */
export const suggestedCount = (): Promise<number> => SequenceService.SuggestedCount();
/** The other pictures of a sequence's folder, by name: what "Add a picture" offers (board 124). */
export const pickableFor = (id: number): Promise<FileRow[]> => SequenceService.Pickable(id).then((r) => r ?? []);
/** Makes a sequence of two or more files, in the order given; a file in another sequence leaves it. */
export const makeSequence = (files: readonly number[]): Promise<SequenceMade> => SequenceService.Make([...files]);
/** Puts files at the end of a sequence. */
export const addToSequence = (id: number, files: readonly number[]): Promise<void> =>
  SequenceService.Add(id, [...files]);
/** Puts a step at another position, 0 first. */
export const moveStep = (id: number, file: number, to: number): Promise<void> => SequenceService.Move(id, file, to);
/** Gives a step a role. */
export const setStepRole = (id: number, file: number, role: StepRole): Promise<void> =>
  SequenceService.SetRole(id, file, role);
/** Names a sequence. */
export const renameSequence = (id: number, name: string): Promise<void> => SequenceService.Rename(id, name);
/** Confirms a suggested sequence, or the steps offered to one. */
export const confirmSequence = (id: number): Promise<void> => SequenceService.Confirm(id);
/** "Not a sequence": it goes, and its pictures are not suggested together again. */
export const notSequence = (id: number): Promise<void> => SequenceService.NotSequence(id);
/** "Not a step of this": the picture leaves the sequence and is not suggested with it again. */
export const notStep = (id: number, file: number): Promise<void> => SequenceService.NotStep(id, file);

/** Calls back with the files whose step of a sequence changed; all says too many to name. Returns the function that stops it. */
export const onSequencesChanged = (fn: (files: number[], all: boolean) => void): (() => void) =>
  on(SequencesChangedEvent, (d) => fn(d.ids ?? [], d.reset));

// ---- the owner's own questions (boards 126 to 128) ----

/** Looks at a library folder again at the lower confidence: what it finds below sure is suggested as Maybe (board 126). */
export const lookHere = (dir: number): Promise<SequenceLook> => SequenceService.LookHere(dir);

/** Why a pair is never one, whatever the clues: "" none, "copy", "generic" or "folders". */
export type Never = "" | "copy" | "generic" | "folders";
const nevers: readonly Never[] = ["", "copy", "generic", "folders"];

/** What the rules read between two pictures (board 127), its lists never null. */
export interface SequencePair extends Omit<PairDTO, "clues" | "never"> {
  clues: SequenceClue[];
  never: Never;
}

/** Explain's answer: each picture with the next, Sure and Candidate, and whether the table is fitted on the answers. */
export interface SequenceExplain extends Omit<ExplainDTO, "pairs"> {
  pairs: SequencePair[];
}

/** Each clue between each picture and the next, in the order given (board 127). */
export const explainSequence = (files: readonly number[]): Promise<SequenceExplain> =>
  SequenceService.Explain([...files]).then((x: ExplainDTO) => ({
    ...x,
    pairs: (x.pairs ?? []).map((p) => ({
      ...p,
      clues: p.clues ?? [],
      never: nevers.find((n) => n === p.never) ?? "",
    })),
  }));
/** The sequences with a step in a file's folder, by name: what "Add to a sequence…" offers (board 128). */
export const sequencesInFolder = (file: number): Promise<SequenceBrief[]> =>
  SequenceService.InFolder(file).then((r) => r ?? []);
/** How the rules learn from the answers: the Settings line (board 128). */
export const sequenceLearning = (): Promise<SequenceLearning> => SequenceService.Learning();
/** Uses the table fitted on the answers, or goes back to the starting rules. */
export const setSequenceLearning = (use: boolean): Promise<void> => SequenceService.SetLearning(use);
