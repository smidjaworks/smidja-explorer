// The UI's calls to Go: undo and redo (ADR 0046 §3, board 42).
// Only the files of this folder talk to Go (ADR 0019).

import { UndoChanged as UndoChangedEvent } from "../../bindings/events";
import type {
  StepDTO,
  UndoHistory as UndoHistoryDTO,
  UndoLeft as UndoLeftDTO,
  UndoResult as UndoResultDTO,
} from "../../bindings/reflib/internal/api/models";
import * as UndoService from "../../bindings/reflib/internal/app/undoservice";
import { on } from "./internal";

/** One step: an action code, the names and counts its label needs, its state, and why it cannot be undone. */
export interface Step extends Omit<StepDTO, "args"> {
  args: { readonly [name: string]: string | undefined };
}
/** The steps newest first, with the one Ctrl+Z undoes and the one Ctrl+Y does again (id 0 for none). */
export interface UndoHistory extends Omit<UndoHistoryDTO, "steps" | "undo" | "redo"> {
  steps: Step[];
  undo: Step;
  redo: Step;
}
/** A file a file step left as it was, and why. */
export type UndoLeft = UndoLeftDTO;
/** What an undo or a redo did: with `reason` set nothing changed. */
export interface UndoResult extends Omit<UndoResultDTO, "step" | "left"> {
  step: Step;
  left: UndoLeft[];
}
const stepOf = (s: StepDTO): Step => ({ ...s, args: s.args ?? {} });
const resultOf = (r: UndoResultDTO): UndoResult => ({ ...r, step: stepOf(r.step), left: r.left ?? [] });
/** The steps, newest first, at most limit. */
export async function undoHistory(limit: number): Promise<UndoHistory> {
  const h = await UndoService.History(limit);
  return { ...h, steps: (h.steps ?? []).map(stepOf), undo: stepOf(h.undo), redo: stepOf(h.redo) };
}
/** Undoes the newest done step. */
export const undo = (): Promise<UndoResult> => UndoService.Undo().then(resultOf);
/** Does the oldest undone step again. */
export const redo = (): Promise<UndoResult> => UndoService.Redo().then(resultOf);
/** "Undo to here": that step and every done step after it, newest first. */
export const undoTo = (step: number): Promise<UndoResult[]> =>
  UndoService.UndoTo(step).then((r) => (r ?? []).map(resultOf));
/** Calls back when a step was made, undone or done again. Returns the function that stops it. */
export const onUndoChanged = (fn: () => void): (() => void) => on(UndoChangedEvent, () => fn());
