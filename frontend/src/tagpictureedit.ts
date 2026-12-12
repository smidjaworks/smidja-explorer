// Giving a tag a picture (ADR 0078, board 231): the question which tag an
// image is the picture of, and the dialog that places the square, opened
// from the tag or from the image. Nothing is changed before "Use this
// picture": then Go has the part cut from the file itself and keeps its own
// small copy, as one step of undo, which the step's toast says. The file
// gets no tag and is not changed.

import { signal } from "@preact/signals";
import * as api from "./api";
import { failure } from "./apiError";
import { t } from "./i18n";
import { latest } from "./latest";
import { failedPictures, fullUrl, thumbUrl } from "./picture";
import * as problem from "./problem";
import { tagById } from "./tagging";
import * as sq from "./tagsquare";
import { asTurn, turnedSize, type Turn } from "./transform";
import type { Point } from "./ui";
import type { Size } from "./zoom";

/** The picture the square is placed on: a file of the library, or a file on disk held in Go. */
export interface Source {
  /** The library's file, 0 for one on disk. */
  file: number;
  /** The file held, 0 for one of the library. */
  held: number;
  name: string;
  src: string;
  /** The owner's turn; the picture is drawn turned. */
  turn: Turn;
  /** Its size as drawn, turned, in pixels; null until known. */
  size: Size | null;
}

/** The dialog: the tag, the picture, the square on it, and the files to choose from. */
export interface Edit {
  tag: number;
  source: Source | null;
  square: sq.Square | null;
  /** The files of the strip: the tag's, or those a search of the library found. */
  files: readonly api.FileRow[];
  /** How many there are in all. */
  total: number;
  /** The text searched in the library; null while the tag's files show. */
  finding: string | null;
  /** The strip was read: with no file in it, there is none. */
  listed: boolean;
  saving: boolean;
}

/** How many files the strip shows. */
export const STRIP = 40;

/** The dialog that is open; null while none is. */
export const edit = signal<Edit | null>(null);
/** The image whose tag is asked, and where the question floats; null while it is closed. */
export const asking = signal<{ file: api.FileRow; at: Point } | null>(null);
/** Why the last thing asked in the dialog failed. */
export const failed = failure();

const listReads = latest();
const faceReads = latest();

/** Whether a file can give a tag its picture: an image that is there and that the app can draw. */
export const canGive = (row: api.FileRow): boolean => row.kind === "image" && !row.missing && row.thumbV !== "";

/** Changes the open dialog; nothing once it closed. */
function change(to: Partial<Edit>): void {
  const now = edit.value;
  if (now) edit.value = { ...now, ...to };
}

// ---- which tag (board 231, 1) ----

/** "Use as the picture of a tag…": asks which tag, at the point of the menu. */
export function ask(file: api.FileRow, at: Point): void {
  if (canGive(file)) asking.value = { file, at };
}

export const stopAsking = (): void => void (asking.value = null);

/** The tag answered: the square is placed on the image for it. */
export function answer(tag: number): Promise<void> {
  const file = asking.value?.file;
  stopAsking();
  if (!file) return Promise.resolve();
  open(tag);
  take(file);
  return loadFiles(file);
}

// ---- the dialog ----

/** Opens the dialog on a tag, with no picture yet. */
function open(tag: number): void {
  failed.dismiss();
  edit.value = { tag, source: null, square: null, files: [], total: 0, finding: null, listed: false, saving: false };
}

/** Closes the dialog; nothing was changed. */
export function close(): void {
  listReads.drop();
  faceReads.drop();
  edit.value = null;
}

/** Puts the rows of the first files found in the strip. */
async function listed(ids: readonly number[]): Promise<{ files: api.FileRow[]; total: number }> {
  const rows = await api.rows(ids.slice(0, STRIP));
  return { files: rows.filter(canGive), total: ids.length };
}

/** Reads the tag's files into the strip, the most recent first, the one the dialog was opened on before them when it is not among the first. */
function loadFiles(first?: api.FileRow): Promise<void> {
  const tag = edit.value?.tag ?? 0;
  return listReads.read(
    async () => listed(await api.imagesWithTag(tag)),
    ({ files, total }) => {
      const missing = first !== undefined && !files.some((r) => r.id === first.id);
      change({ files: missing ? [first, ...files] : files, total, finding: null, listed: true });
    },
    failed.fail,
  );
}

/** "Choose a picture…": the dialog on the tag's own files, the most recent one taken. */
export async function choose(tag: number): Promise<void> {
  open(tag);
  await loadFiles();
  const first = edit.value?.files[0];
  if (first && edit.value?.source === null) take(first);
}

/** "Another file of the library…": the strip becomes a search; pressed again, the tag's files. */
export function toggleFinding(): void {
  if (edit.value?.finding === null) {
    listReads.drop();
    change({ finding: "", files: [], total: 0 });
  } else void loadFiles();
}

/** Searches the library for the strip; an empty text empties it. */
export function find(text: string): Promise<void> {
  change({ finding: text });
  if (text.trim() === "") {
    listReads.drop();
    change({ files: [], total: 0 });
    return Promise.resolve();
  }
  return listReads.read(
    async () => listed(await api.imagesFound(text)),
    (found) => change(found),
    failed.fail,
  );
}

/** A file of the library as the dialog's picture: the full picture the viewer draws, else its thumbnail. */
function sourceOf(row: api.FileRow): Source {
  const turn = asTurn(row.turn);
  return {
    file: row.id,
    held: 0,
    name: row.name,
    src: fullUrl(row, failedPictures.value) ?? thumbUrl(row.id, row.thumbV, true),
    turn,
    size: row.width > 0 && row.height > 0 ? turnedSize({ width: row.width, height: row.height }, turn) : null,
  };
}

/** Puts a picture in the dialog with its largest square, until a face says otherwise. */
function put(source: Source): void {
  failed.dismiss();
  faceReads.drop();
  change({ source, square: source.size ? sq.centred(source.size) : null });
}

/** The face the square starts on: the tag's person's, by the owner's word or the match, else the largest; undefined without one. */
export function startFace(faces: readonly api.FileFace[], tag: number): api.FileFace | undefined {
  const said = faces.find((f) => f.answers.some((a) => a.tag === tag && a.answer === "yes"));
  const matched = faces.find((f) => f.taken === tag) ?? faces.find((f) => f.suggested === tag);
  const bySize = [...faces].sort((a, b) => b.box.w * b.box.h - a.box.w * a.box.h);
  return said ?? matched ?? bySize[0];
}

/** Takes a file of the library as the picture; the square goes on its face once the faces are read, unless the owner moved it meanwhile. */
export function take(row: api.FileRow): void {
  if (!canGive(row)) return;
  put(sourceOf(row));
  const tag = edit.value?.tag ?? 0;
  const before = edit.value?.square;
  void faceReads.read(
    () => api.fileFaces(row.id),
    ({ faces }) => {
      const now = edit.value;
      const face = startFace(faces, tag);
      const size = now?.source?.size;
      if (face && size && now.source && now.square === before) {
        change({ square: sq.onFace(face.box, now.source.turn, size) });
      }
    },
  );
}

/** The picture drew: its size, for a file not read before, whose square then starts in the middle. */
export function measured(natural: Size): void {
  const now = edit.value;
  if (!now?.source || now.source.size || natural.width <= 0 || natural.height <= 0) return;
  const size = turnedSize(natural, now.source.turn);
  change({ source: { ...now.source, size }, square: sq.centred(size) });
}

/** The full picture of the file did not load: its thumbnail is drawn in its place. */
export function notDrawn(): void {
  const now = edit.value;
  const row = now?.files.find((r) => r.id === now.source?.file);
  if (!now?.source || !row) return;
  const src = thumbUrl(row.id, row.thumbV, true);
  if (now.source.src !== src) change({ source: { ...now.source, src } });
}

/** The square as the owner placed it. */
export const place = (square: sq.Square): void => change({ square });

/** A file held in Go as the dialog's picture; one that is the library's is taken as that. */
async function takeHeld(got: api.HeldPicture, box?: api.FaceBox): Promise<void> {
  if (got.file !== 0) {
    const row = (await api.rows([got.file]))[0];
    if (row) take(row);
    return;
  }
  if (got.id === 0) return; // cancelled
  const size = { width: got.width, height: got.height };
  put({ file: 0, held: got.id, name: got.name, src: api.heldPictureUrl(got.id), turn: 0, size });
  if (box) place(sq.squareOf(box, 0, size));
}

/** "From a file on disk…": asks for it with the system's dialog. */
export const fromDisk = (): Promise<boolean> =>
  failed.run(async () => takeHeld(await api.chooseTagPicture(t("tagpic.disk.title"), t("tagpic.disk.filter"))));

/** "Change the square…": the dialog on the file of the tag's picture, the square where it was left; a file on disk no longer there is asked for again. */
export async function changeSquare(tag: number): Promise<void> {
  const now = tagById(tag)?.picture;
  if (!now || now.gone) return;
  open(tag);
  void loadFiles();
  if (now.file === 0) {
    if (!(await failed.run(async () => takeHeld(await api.holdTagPicture(tag), now.box)))) await askAgain();
    return;
  }
  await failed.run(async () => {
    const row = (await api.rows([now.file]))[0];
    if (!row || edit.value?.tag !== tag) return;
    const source = sourceOf(row);
    put(source);
    if (source.size) place(sq.squareOf(now.box, source.turn, source.size));
  });
}

/** The file on disk is gone: the system's dialog asks for it again, and why stays said when nothing is chosen. */
async function askAgain(): Promise<void> {
  const why = failed.error.value;
  if (why?.reason !== "tag_picture_gone") return;
  await fromDisk();
  if (edit.value?.source === null) failed.error.value ??= why;
}

/** "Use this picture": one step of undo; a refusal is said in the dialog, which stays. */
export async function save(): Promise<void> {
  const now = edit.value;
  if (!now?.source?.size || !now.square || now.saving) return;
  const { file, held, turn, size } = now.source;
  const box = sq.boxOf(now.square, turn, size);
  change({ saving: true });
  const done = await failed.run(() => api.setTagPicture(now.tag, { file, held, box }));
  if (done) close();
  else change({ saving: false });
}

// ---- what else the tag's menu does with its picture (board 230) ----

/** "Back to the face" and "Remove the picture": one step of undo, said by its toast. */
export const remove = (tag: number): Promise<boolean> => problem.attempt(() => api.clearTagPicture(tag));
