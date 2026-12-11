// The UI's calls to Go: import from a folder (board 54).
// Only the files of this folder talk to Go (ADR 0019).

import {
  FolderimportDropped as FolderImportDroppedEvent,
  FolderimportProgress as FolderImportEvent,
} from "../../bindings/events";
import type {
  FolderImport as FolderImportDTO,
  FolderImportLevels as FolderImportLevelsDTO,
  FolderImportDrop,
  FolderImportOptions,
  FolderImportPlan as FolderImportPlanDTO,
  FolderImportResult as FolderImportResultDTO,
  FolderLevel as FolderLevelDTO,
  FolderName,
  FolderNameAnswer,
  FolderTreeRow,
  PlannedTag,
  SameFile,
} from "../../bindings/reflib/internal/api/models";
import * as FolderImportService from "../../bindings/reflib/internal/app/feature/folderimport/folderimportservice";
import { on } from "./internal";

export type {
  FolderImportDrop,
  FolderImportOptions,
  FolderName,
  FolderNameAnswer,
  FolderTreeRow,
  PlannedTag,
  SameFile,
};
/** The names of From's subfolders at one level, and the kind chosen last. */
export interface FolderLevel extends Omit<FolderLevelDTO, "names"> {
  names: string[];
}
export interface FolderImportLevels extends Omit<FolderImportLevelsDTO, "levels"> {
  levels: FolderLevel[];
}
/** What an import would do. */
export interface FolderImportPlan extends Omit<FolderImportPlanDTO, "same" | "tags" | "names" | "tree"> {
  same: SameFile[];
  tags: PlannedTag[];
  names: FolderName[];
  tree: FolderTreeRow[];
}
export interface FolderImportResult extends Omit<FolderImportResultDTO, "newTags"> {
  newTags: string[];
}
/** The import from a folder that runs or ran last. */
export interface FolderImport extends Omit<FolderImportDTO, "plan" | "result"> {
  plan: FolderImportPlan | null;
  result: FolderImportResult | null;
}
export type FolderImportPhase = "looking" | "waiting" | "ready" | "copying" | "done" | "stopped" | "failed";
/** What a subfolder's name becomes. */
export type Becomes = "tag" | "alias" | "new" | "other_kind" | "none" | "chosen" | "not_a_tag";

const levelsOf = (l: FolderImportLevelsDTO): FolderImportLevels => ({
  ...l,
  levels: (l.levels ?? []).map((v) => ({ ...v, names: v.names ?? [] })),
});
const planOf = (p: FolderImportPlanDTO): FolderImportPlan => ({
  ...p,
  same: p.same ?? [],
  tags: p.tags ?? [],
  names: p.names ?? [],
  tree: p.tree ?? [],
});
const folderImportOf = (f: FolderImportDTO): FolderImport => ({
  ...f,
  plan: f.plan ? planOf(f.plan) : null,
  result: f.result ? { ...f.result, newTags: f.result.newTags ?? [] } : null,
});

/** The names of From's subfolders by level, with the kinds chosen last for it. */
export const importLevels = (from: string): Promise<FolderImportLevels> =>
  FolderImportService.Levels(from).then(levelsOf);
/** Checks the choices and starts the look; onFolderImport tells how far it is, and the plan. */
export const planFolderImport = (opts: FolderImportOptions): Promise<void> => FolderImportService.Plan(opts);
/** The import that runs or ran last. */
export const folderImportState = (): Promise<FolderImport> => FolderImportService.State().then(folderImportOf);
/** Stops the look, or the copy: what was copied stays as one step. */
export const stopFolderImport = (): Promise<void> => FolderImportService.Stop();
/** Copies the plan, tagging the files already there too with tagSame (board 219); the transfer's ID, 0 when nothing is copied. */
export const startFolderImport = (
  plan: number,
  importSame: boolean,
  tagSame: boolean,
  answers: readonly FolderNameAnswer[],
  batchLabel: string,
): Promise<number> => FolderImportService.Start(plan, importSame, tagSame, [...answers], batchLabel);
/** Puts the import's tags on the files it skipped as already there. */
export const tagSkipped = (): Promise<void> => FolderImportService.TagSkipped();
/** Writes the list of the skipped files where the owner picks; the path, empty when cancelled. */
export const saveSkipped = (title: string, name: string): Promise<string> =>
  FolderImportService.SaveSkipped(title, name);
/** What an import did, kept with its step of undo while the step is in the history (Step.hasResult). */
export const folderImportResult = (step: number): Promise<FolderImportResult> =>
  FolderImportService.Result(step).then((r) => ({ ...r, newTags: r.newTags ?? [] }));
/** Calls back on every folderimport.progress. */
export const onFolderImport = (fn: (now: FolderImport) => void): (() => void) =>
  on(FolderImportEvent, (f) => fn(folderImportOf(f)));
/** Calls back on every folderimport.dropped: a folder from outside the library dropped on a library folder (board 90). */
export const onFolderImportDropped = (fn: (drop: FolderImportDrop) => void): (() => void) =>
  on(FolderImportDroppedEvent, fn);
