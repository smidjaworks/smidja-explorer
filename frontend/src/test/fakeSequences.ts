// The sequences of the fake API (ADR 0061, board 117): the sequences a
// test sets, each change made on them as Go makes it, a step of undo
// announced and sequences.changed sent with the files whose step changed.

import { vi } from "vitest";
import type {
  FileRow,
  Sequence,
  SequenceBrief,
  SequenceExplain,
  SequenceLearning,
  SequenceLook,
  SequenceMade,
  SequenceQuery,
  StepRole,
  SuggestedPage,
  SuggestedSequence,
  Sure,
} from "../api";

/** What the fake holds, set by a test. */
export interface SequenceData {
  sequences: Sequence[];
  /** The files "Add a picture" offers (board 124). */
  pickable: number[];
  /** Each sequence's folder by its ID, for the Sequences tab (board 125); "C:\\lib" when not set. */
  folders: Record<number, string>;
  /** How sure each suggestion is by its ID; almost when not set. */
  sure: Record<number, Sure>;
  /** What "Look for sequences here" finds (board 126). */
  look: SequenceLook;
  /** How the rules learn from the answers (board 128). */
  learning: SequenceLearning;
}

/** The learning before any answer: the starting rules. */
const startLearning = (): SequenceLearning => ({
  yes: 0,
  no: 0,
  needed: 30,
  fittedAt: 0,
  fittedOn: 0,
  outcome: "",
  using: "starting",
  use: true,
});

/** The suggestions as the Sequences tab lists them: the find on the name and folder, the folder, the sort by name or steps. */
function suggested(data: SequenceData, q: SequenceQuery): SuggestedSequence[] {
  const find = q.find.toLowerCase();
  const kept = data.sequences
    .filter((s) => s.state === "suggested")
    .map((s) => ({
      sequence: structuredClone(s),
      folder: data.folders[s.id] ?? "C:\\lib",
      sure: data.sure[s.id] ?? "almost",
    }))
    .filter((g) => q.folder === "" || g.folder === q.folder)
    .filter((g) => find === "" || `${g.sequence.name} ${g.folder}`.toLowerCase().includes(find));
  const by = (g: SuggestedSequence): string | number =>
    q.sort === "steps" ? g.sequence.steps.length : g.sequence.name;
  if (q.sort === "name" || q.sort === "steps")
    kept.sort((a, b) => (by(a) < by(b) ? -1 : by(a) > by(b) ? 1 : 0) * (q.desc ? -1 : 1));
  return kept;
}

/** The folders with a suggestion, and how many. */
function foldersOf(all: readonly SuggestedSequence[]): { path: string; count: number }[] {
  const n = new Map<string, number>();
  for (const g of all) n.set(g.folder, (n.get(g.folder) ?? 0) + 1);
  return [...n].map(([path, count]) => ({ path, count }));
}

/** What the fake needs of the rest: a call's turn, a refusal, a step made, a file's row. */
export interface SequenceHooks {
  act: () => Promise<void>;
  reject: (code: string, reason: string) => Error;
  made: (step: { action: string; files: number }) => void;
  row: (id: number) => FileRow;
}

/** A sequence of the files, in order, as Go sends it. */
export const sequenceOf = (
  id: number,
  name: string,
  files: readonly number[],
  row: (id: number) => FileRow,
  suggested = false,
): Sequence => ({
  id,
  uid: `uid-${id}`,
  name,
  state: suggested ? "suggested" : "confirmed",
  foundBy: suggested ? ["name", "time"] : ["owner"],
  steps: files.map((f) => ({ row: row(f), role: "", offered: false })),
});

/** The sequences of the fake: the reads, the changes and sequences.changed. */
export function fakeSequences({ act, reject, made, row }: SequenceHooks) {
  const data: SequenceData = {
    sequences: [],
    pickable: [],
    folders: {},
    sure: {},
    look: { suggested: 0, maybe: 0 },
    learning: startLearning(),
  };
  const listeners = new Set<(files: number[], all: boolean) => void>();
  const send = (files: number[], all = false): void => listeners.forEach((fn) => fn(files, all));
  const find = (id: number): Sequence => {
    const found = data.sequences.find((s) => s.id === id);
    if (!found) throw reject("not_found", "sequence_unknown");
    return found;
  };
  const filesOf = (s: Sequence): number[] => s.steps.map((st) => st.row.id);
  /** Changes a sequence as one step of undo, then says which files changed. */
  const change = async (id: number, action: string, edit: (s: Sequence) => void): Promise<void> => {
    await act();
    const s = find(id);
    const before = filesOf(s);
    edit(s);
    data.sequences = data.sequences.filter((x) => x.steps.length >= 2);
    made({ action, files: before.length });
    send([...before, ...filesOf(s)]);
  };
  const at = (s: Sequence, file: number): number => s.steps.findIndex((st) => st.row.id === file);
  const spies = {
    sequenceOfFile: vi.fn(async (file: number): Promise<Sequence | null> => {
      await Promise.resolve();
      const found = data.sequences.find((s) => s.steps.some((st) => st.row.id === file));
      return found ? structuredClone(found) : null; // a copy, as Go sends a new one each time
    }),
    sequenceById: vi.fn(async (id: number): Promise<Sequence | null> => {
      await Promise.resolve();
      const found = data.sequences.find((s) => s.id === id);
      return found ? structuredClone(found) : null;
    }),
    suggestedSequences: vi.fn(async (q: SequenceQuery, offset: number, limit: number): Promise<SuggestedPage> => {
      await Promise.resolve();
      const kept = suggested(data, q);
      const all = suggested(data, { find: "", folder: "", sort: "", desc: false });
      return {
        groups: kept.slice(offset, offset + limit),
        total: kept.length,
        all: all.length,
        folders: foldersOf(all),
      };
    }),
    suggestedCount: vi.fn(async (): Promise<number> => {
      await Promise.resolve();
      return data.sequences.filter((s) => s.state === "suggested").length;
    }),
    pickableFor: vi.fn(async (id: number): Promise<FileRow[]> => {
      await Promise.resolve();
      const taken = data.sequences.find((s) => s.id === id)?.steps.map((st) => st.row.id) ?? [];
      return data.pickable.filter((f) => !taken.includes(f)).map(row);
    }),
    makeSequence: vi.fn(async (files: readonly number[]): Promise<SequenceMade> => {
      await act();
      if (files.length < 2) throw reject("invalid", "sequence_bad");
      const id = Math.max(0, ...data.sequences.map((s) => s.id)) + 1;
      for (const s of data.sequences) s.steps = s.steps.filter((st) => !files.includes(st.row.id));
      data.sequences = [...data.sequences.filter((s) => s.steps.length >= 2), sequenceOf(id, "made", files, row)];
      made({ action: "sequence.make", files: files.length });
      send([], true);
      return { id, name: "made", steps: files.length, moved: 0 };
    }),
    addToSequence: vi.fn((id: number, files: readonly number[]) =>
      change(id, "sequence.add", (s) => s.steps.push(...files.map((f) => ({ row: row(f), role: "", offered: false })))),
    ),
    moveStep: vi.fn((id: number, file: number, to: number) =>
      change(id, "sequence.move", (s) => {
        const [st] = s.steps.splice(at(s, file), 1);
        if (st) s.steps.splice(to, 0, st);
      }),
    ),
    setStepRole: vi.fn((id: number, file: number, role: StepRole) =>
      change(id, "sequence.role", (s) => {
        const st = s.steps[at(s, file)];
        if (st) st.role = role;
      }),
    ),
    renameSequence: vi.fn((id: number, name: string) => change(id, "sequence.rename", (s) => (s.name = name))),
    confirmSequence: vi.fn((id: number) =>
      change(id, "sequence.confirm", (s) => {
        s.state = "confirmed";
        for (const st of s.steps) st.offered = false;
      }),
    ),
    notSequence: vi.fn((id: number) => change(id, "sequence.not_sequence", (s) => (s.steps = []))),
    notStep: vi.fn((id: number, file: number) =>
      change(id, "sequence.not_step", (s) => (s.steps = s.steps.filter((st) => st.row.id !== file))),
    ),
    lookHere: vi.fn(async (_dir: number): Promise<SequenceLook> => {
      await Promise.resolve();
      return { ...data.look };
    }),
    explainSequence: vi.fn(async (files: readonly number[]): Promise<SequenceExplain> => {
      await Promise.resolve();
      const pairs = files.slice(1).map((b, i) => ({
        a: row(files[i] ?? b),
        b: row(b),
        clues: [{ code: "palette", value: 0.5, weight: 1, part: 0.5 }],
        bias: -6,
        total: -5.5,
        confidence: 0.004,
        linked: false,
        never: "" as const,
        cosine: -1,
        layout: -1,
        palette: 0.5,
        gap: -1,
      }));
      return { pairs, sure: 0.75, candidate: 0.5, fitted: false };
    }),
    sequencesInFolder: vi.fn(async (_file: number): Promise<SequenceBrief[]> => {
      await Promise.resolve();
      return data.sequences.map((s) => ({ id: s.id, name: s.name, state: s.state, steps: s.steps.length }));
    }),
    sequenceLearning: vi.fn(async (): Promise<SequenceLearning> => {
      await Promise.resolve();
      return { ...data.learning };
    }),
    setSequenceLearning: vi.fn(async (use: boolean): Promise<void> => {
      await Promise.resolve();
      data.learning = { ...data.learning, use, using: use && data.learning.fittedAt > 0 ? "answers" : "starting" };
    }),
    onSequencesChanged: vi.fn((fn: (files: number[], all: boolean) => void): (() => void) => {
      listeners.add(fn);
      return () => listeners.delete(fn);
    }),
  };
  const reset = (): void => {
    data.sequences = [];
    data.pickable = [];
    data.folders = {};
    data.sure = {};
    data.look = { suggested: 0, maybe: 0 };
    data.learning = startLearning();
  };
  return { spies, data, send, reset };
}
