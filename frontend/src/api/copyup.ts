// The UI's calls to Go: copy files from subfolders (board 55).
// Only the files of this folder talk to Go (ADR 0019).

import { CopyupProgress as CopyUpEvent } from "../../bindings/events";
import type { CopyUpPlan, LookProgress } from "../../bindings/reflib/internal/api/models";
import * as FileOpsService from "../../bindings/reflib/internal/app/feature/browse/fileopsservice";
import { on } from "./internal";

export type { CopyUpPlan, LookProgress };
/** What is done when a name is taken, chosen ahead. */
export type TakenChoice = "ask" | "keep_both" | "skip";

/** Looks through the folder's subfolders: what would be copied, skipped and asked about. Its progress arrives with onCopyUpLook. */
export const copyUpPlan = (folder: number): Promise<CopyUpPlan> => FileOpsService.CopyUpPlan(folder);
/** Stops the look that runs; its copyUpPlan fails with look_stopped. */
export const stopCopyUpPlan = (): Promise<void> => FileOpsService.StopCopyUpPlan();
/** Copies the plan through the transfer engine; the transfer's ID. */
export const copyUp = (plan: number, taken: TakenChoice): Promise<number> => FileOpsService.CopyUp(plan, taken);
/** Calls back as the look goes on. */
export const onCopyUpLook = (fn: (p: LookProgress) => void): (() => void) => on(CopyUpEvent, fn);
