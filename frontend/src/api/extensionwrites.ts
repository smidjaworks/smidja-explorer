// What a reply of an extension wrote, and what the app refused of it, as
// every call that may write says it: a command's run, a press, a bridge
// call. Only the files of this folder talk to Go (ADR 0019).

import type { ExtensionRan as RanDTO } from "../../bindings/reflib/internal/api/models";

/** What a reply wrote. */
export interface ExtensionWritten {
  added: number;
  removed: number;
  files: number;
  made: readonly string[];
  claims: number;
  step: number;
}

/** A write of a reply the app refused, and why: a permission not granted, names the library lacks, files the call did not give; or one it could not save. */
export interface ExtensionRefusal {
  why: string;
  permission: string;
  names: readonly string[];
  count: number;
}

/** What was written and refused, its lists never null. */
export const writesOf = (
  r: Pick<RanDTO, "written" | "refused">,
): { written: ExtensionWritten; refused: readonly ExtensionRefusal[] } => ({
  written: { ...r.written, made: r.written.made ?? [] },
  refused: (r.refused ?? []).map((x) => ({ ...x, names: x.names ?? [] })),
});
