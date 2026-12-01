// Undo in the fake API (ADR 0046 §3, board 42): one line of steps in
// memory, newest first. The other parts of the fake record a step with
// `made`; Undo and Redo turn the newest done or the oldest undone step, and
// a test can set what the next one answers. undo.changed is sent after each.

import { vi } from "vitest";
import type { Step, UndoHistory, UndoLeft, UndoResult } from "../api";

/** What a part of the fake says it did: the action's code, its names, how many files. */
export interface Made {
  action: string;
  args?: Record<string, string>;
  files?: number;
  /** False for a step that can't be undone, with why. */
  undoable?: boolean;
  reason?: string;
  /** An import's result is kept with it (board 63). */
  hasResult?: boolean;
}

/** What the next undo or redo answers instead of turning the step: refused, or in part. */
export interface Answer {
  reason?: string;
  done?: number;
  left?: UndoLeft[];
}

const nothing: Step = {
  id: 0,
  action: "",
  args: {},
  files: 0,
  state: "",
  undoable: false,
  reason: "",
  createdMs: 0,
  undoneMs: 0,
  hasResult: false,
};

export function fakeUndo() {
  let steps: Step[] = [];
  let next = 0;
  let answer: Answer | null = null;
  let rev = 0;
  const listeners = new Set<() => void>();
  const changed = (): void => {
    rev++;
    listeners.forEach((fn) => fn());
  };

  const top = (): Step | undefined => steps.find((s) => s.state === "done" && s.undoable);
  const oldestUndone = (): Step | undefined => [...steps].reverse().find((s) => s.state === "undone");
  const history = (): UndoHistory => ({
    rev,
    steps: [...steps],
    undo: top() ?? nothing,
    redo: oldestUndone() ?? nothing,
  });

  /** A step made by a part of the fake: it drops the undone steps, as a new change does. */
  const made = (m: Made): Step => {
    steps = steps.filter((s) => s.state !== "undone");
    const step: Step = {
      ...nothing,
      id: ++next,
      action: m.action,
      args: m.args ?? {},
      files: m.files ?? 0,
      state: "done",
      undoable: m.undoable ?? true,
      reason: m.reason ?? "",
      hasResult: m.hasResult ?? false,
      createdMs: 1_700_000_000_000 + next * 60_000,
    };
    steps = [step, ...steps];
    changed();
    return step;
  };

  /** Turns a step undone or done again, unless the test set another answer. */
  const turn = (step: Step | undefined, to: "undone" | "done"): UndoResult => {
    if (!step) return { step: nothing, state: "", reason: "nothing", done: 0, gone: 0, left: [], transfer: 0 };
    const said = answer;
    answer = null;
    if (said?.reason) {
      return { step, state: step.state, reason: said.reason, done: 0, gone: 0, left: [], transfer: 0 };
    }
    steps = steps.map((s) => (s.id === step.id ? { ...s, state: to } : s));
    changed();
    const now = steps.find((s) => s.id === step.id) ?? step;
    return {
      step: now,
      state: to,
      reason: "",
      done: said?.done ?? step.files,
      gone: 0,
      left: said?.left ?? [],
      transfer: 0,
    };
  };

  const spies = {
    undoHistory: vi.fn(async (_limit: number): Promise<UndoHistory> => history()),
    undo: vi.fn(async (): Promise<UndoResult> => turn(top(), "undone")),
    redo: vi.fn(async (): Promise<UndoResult> => turn(oldestUndone(), "done")),
    undoTo: vi.fn(async (id: number): Promise<UndoResult[]> => {
      const out: UndoResult[] = [];
      for (let step = top(); step && step.id >= id; step = top()) out.push(turn(step, "undone"));
      return out;
    }),
    onUndoChanged: vi.fn((fn: () => void): (() => void) => {
      listeners.add(fn);
      return () => listeners.delete(fn);
    }),
  };

  return {
    spies,
    made,
    /** The next undo or redo answers this. */
    answerNext: (a: Answer): void => {
      answer = a;
    },
    reset: (): void => {
      steps = [];
      next = 0;
      rev = 0;
      answer = null;
      listeners.clear();
    },
  };
}
