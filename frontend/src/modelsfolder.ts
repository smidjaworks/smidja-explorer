// The models folder (board 45): changing it, which moves the models in one
// rename on the same drive, or copies and checks them to another; what the
// move left behind; and a folder that is not there. Go moves and checks;
// this keeps the question, the move under way, and how it ended.

import { signal } from "@preact/signals";
import * as api from "./api";
import { failure } from "./apiError";
import { say } from "./notice";
import * as models from "./models";

/** A folder chosen, asked about, then moved to. */
export interface Move {
  to: string;
  /** On the drive of the folder now: one rename, nothing copied. */
  sameDrive: boolean;
  moving: boolean;
}
export const move = signal<Move | null>(null);
const refusal = failure();
/** Why the move or the folder chosen was refused; null when nothing was. */
export const refused = refusal.error;
/** Closes the note on a refused move. */
export const dismiss = refusal.dismiss;

/** The old copies a move left: where they are, and what. */
export interface Left {
  from: string;
  files: readonly string[];
}
export const left = signal<Left | null>(null);

/** The drive of a path, upper case ("D:"), or its share ("\\server\share"); empty for neither. */
export function driveOf(path: string): string {
  const letter = /^([a-zA-Z]:)/.exec(path);
  if (letter?.[1]) return letter[1].toUpperCase();
  const share = /^(\\\\[^\\]+\\[^\\]+)/.exec(path);
  return share?.[1]?.toLowerCase() ?? "";
}

/** The folder now, empty when there is none. */
export const folderPath = (): string => models.state.value?.folder.path ?? "";

const refusalBefore = failure();
/** Why the folder chosen cannot take the models, said before the move is asked about (board 160); null when it can. */
export const cannot = refusalBefore.error;
/** Closes the note on a folder that cannot take the models. */
export const dismissCannot = refusalBefore.dismiss;

/** Asks for a folder with the system's dialog; one Go refuses is said at once, one it takes is asked about before the move. */
export async function choose(title: string): Promise<void> {
  let to = "";
  if (!(await refusal.run(async () => (to = await api.pickFolder(title)))) || to === "") return;
  refusalBefore.dismiss();
  if (!(await refusalBefore.run(() => api.checkModelsMove(to)))) return;
  const from = folderPath();
  move.value = { to, sameDrive: from !== "" && driveOf(from) === driveOf(to), moving: false };
}

/** The move was agreed: the models go, and the toast or a note says how it ended. */
export async function confirm(): Promise<void> {
  const m = move.value;
  if (!m || m.moving) return;
  const from = folderPath();
  move.value = { ...m, moving: true };
  let done: api.ModelsMove | null = null;
  await api.failInto(refused, async () => (done = await api.moveModelsFolder(m.to)));
  move.value = null;
  if (done) ended(done, from);
  await models.load();
}

function ended(done: api.ModelsMove, from: string): void {
  left.value = done.left.length > 0 ? { from, files: done.left } : null;
  say({ kind: "modelsMoved", path: done.path, binned: done.trashed > 0 });
}

/** The move was not agreed. */
export function cancel(): void {
  if (!move.value?.moving) move.value = null;
}

/** Hides the note on the old copies; the copies stay. */
export function hideLeft(): void {
  left.value = null;
}

/** The refused move stopped on a file that could not be copied: the log says why (board 45). */
export const failedCopy = (): boolean => refused.value?.reason === api.REASON_MODELS_MOVE_FAILED;

/** After a refused move: its note closes, and another folder is asked for (board 45). */
export function chooseAnother(title: string): Promise<void> {
  refusal.dismiss();
  return choose(title);
}

/** Shows the app's log folder in Explorer, where a failed copy says why (board 45). */
export const showLog = (): Promise<boolean> => api.failInto(refused, api.showLog);

/** Shows the models folder in Explorer. */
export const reveal = (): Promise<boolean> => api.failInto(refused, api.revealModelsFolder);
