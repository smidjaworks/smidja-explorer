// Recognise by face in the tag manager's panel (ADR 0065, boards 146 and
// 147): how a person tag with the switch stands, in the sentences the panel
// writes under it, and the faces the tag is recognised by, read a page at a
// time, with the pictures that gave none. The numbers come with how the
// tags are scored (tagscoring.ts); the faces are read for the tag chosen.

import { signal } from "@preact/signals";
import * as api from "./api";
import * as faces from "./faces";
import { formatNumber, t } from "./i18n";
import { latest } from "./latest";
import { attempt, complain } from "./problem";
import { openGroupView } from "./tabs";
import { showFile } from "./viewer";
import * as scoring from "./tagscoring";

/** How recognising by face stands, with what the backend adds once it counts them: the pictures still to look at. */
type Faces = api.FaceScoring;

/** How a person tag stands: the switch off; a face model missing; the image model missing; its pictures being looked at; too few faces; matching. */
export type Stand = "off" | "models" | "imageModel" | "finding" | "few" | "matching";

/** Whether a tag has the switch at all: a person. */
export const offered = (tag: api.Tag): boolean => tag.type === "person";

/** Whether a tag that has no switch may be a person filed under another kind: a character or a general tag (board 183). */
export const mayBePerson = (tag: api.Tag): boolean => tag.type === "character" || tag.type === "general";

/** The face part of the scoring as read. */
const facesOf = (st: api.TagScoringState | null): Faces | undefined => st?.faces;

/** How one tag is recognised by face, as read; undefined before the first read after its switch. */
export const scoredOf = (
  tag: api.Tag,
  st: api.TagScoringState | null = scoring.state.value,
): api.TagFaceScoring | undefined => facesOf(st)?.tags.find((x) => x.tag === tag.id);

/** How a tag stands; null for a tag that is no person, which has no switch. */
export function standOf(tag: api.Tag, st: api.TagScoringState | null = scoring.state.value): Stand | null {
  if (!offered(tag)) return null;
  if (!tag.byFace) return "off";
  const all = facesOf(st);
  if (all && (all.detector === "" || all.recogniser === "")) return "models";
  const mine = scoredOf(tag, st);
  if (mine?.state === "models") return "imageModel";
  return mine?.state ?? "finding";
}

/** The sentences about the pictures that gave no face, each with its count; none for a count of zero. */
function reasons(mine: api.TagFaceScoring, name: string): string[] {
  const out: string[] = [];
  if (mine.noFace > 0) out.push(t("tagman.face.noFace", { count: mine.noFace }));
  if (mine.several > 0) out.push(t("tagman.face.several", { count: mine.several }));
  if (mine.unclear > 0) out.push(t("tagman.face.unclear", { count: mine.unclear, name }));
  if (mine.pending > 0) out.push(t("tagman.face.pending", { count: mine.pending }));
  return out;
}

/** How far the photos are looked at: "of" the whole once the backend counts what is left. */
function lookedLine(all: Faces): string {
  return t("tagman.face.looked", { looked: formatNumber(all.looked), count: all.looked + all.due });
}

/** Too few example faces: how many pictures gave one, how many more are wanted, and why the others gave none. */
function fewLines(mine: api.TagFaceScoring, need: number, name: string): string[] {
  const more = Math.max(1, need - mine.examples);
  if (mine.pictures === 0) return [t("tagman.face.none", { count: more, name })];
  return [
    t("tagman.face.few", { count: mine.pictures, gave: formatNumber(mine.gave), name }),
    t("tagman.face.confirmMore", { count: more }),
    ...reasons(mine, name),
  ];
}

/** Matching: from how many faces of how many pictures, the pictures left out, and that the rule is fitted again. */
function matchingLines(mine: api.TagFaceScoring, name: string): string[] {
  const using = t("tagman.face.using", { count: mine.examples, pictures: formatNumber(mine.pictures), name });
  return [using, ...reasons(mine, name), ...(mine.due ? [t("tagman.face.again")] : [])];
}

/** The sentences under the switch (board 146, section 1), one state at a time; none for a tag without the switch. */
export function lines(tag: api.Tag, st: api.TagScoringState | null = scoring.state.value): string[] {
  const stand = standOf(tag, st);
  const all = facesOf(st);
  const mine = scoredOf(tag, st);
  if (stand === null) return [];
  if (stand === "off") return [t("tagman.face.off")];
  if (stand === "models") return [t("tagman.face.models")];
  if (stand === "imageModel") return [t("tagman.face.imageModel")];
  if (!all || !mine) return [];
  if (stand === "finding") return [lookedLine(all), ...reasons(mine, tag.name)];
  if (stand === "few") return fewLines(mine, all.minFaces, tag.name);
  return matchingLines(mine, tag.name);
}

// ---- the faces a tag is recognised by (board 147, section 3) ----

/** The faces of the first page: ten rows of five in the panel. */
export const PAGE = 50;
/** The most faces one call gives. */
const MOST = 500;

/** The faces read for a tag: those shown so far of its total, and the pictures that gave none. */
export interface Used {
  tag: number;
  data: api.FacesUsed;
}

/** The faces of the tag chosen; null until read, or for a tag that is not recognised by face. */
export const used = signal<Used | null>(null);

const reads = latest();

/** Reads the first page of a tag's faces; a tag without the switch on has none to read. */
export function loadUsed(tag: api.Tag): Promise<void> {
  if (!offered(tag) || !tag.byFace) {
    reads.drop();
    used.value = null;
    return Promise.resolve();
  }
  if (used.value?.tag !== tag.id) used.value = null;
  const shown = Math.max(PAGE, used.value?.data.faces.length ?? 0);
  return reads.read(
    () => readFaces(tag.id, shown),
    (data) => (used.value = { tag: tag.id, data }),
    complain,
  );
}

/** The first `count` faces of a tag, in as many calls as that takes. */
async function readFaces(tag: number, count: number): Promise<api.FacesUsed> {
  let got = await api.facesUsed(tag, 0, Math.min(count, MOST));
  while (got.faces.length < Math.min(count, got.total)) {
    const next = await api.facesUsed(tag, got.faces.length, MOST);
    if (next.faces.length === 0) break;
    got = { ...next, faces: [...got.faces, ...next.faces] };
  }
  return got;
}

/** How many faces are not shown yet. */
export const leftOf = (u: Used): number => Math.max(0, u.data.total - u.data.faces.length);

/** Show all: reads every face of the tag shown. */
export function showAll(): Promise<void> {
  const now = used.value;
  if (!now || leftOf(now) === 0) return Promise.resolve();
  return reads.read(
    () => readFaces(now.tag, now.data.total),
    (data) => (used.value = { tag: now.tag, data }),
    complain,
  );
}

/** Not this person: the face is taken out of the tag's examples, as one step of undo; the scoring and the faces are read again. */
export async function notPerson(tag: api.Tag, face: api.UsedFace): Promise<boolean> {
  if (!(await attempt(() => api.setFace(face.file.id, tag.id, face.box, "no")))) return false;
  await Promise.all([scoring.load(), loadUsed(tag)]);
  return true;
}

/** Opens a face's picture in the viewer with the boxes on, so the face is seen where it is. */
export function openPicture(file: number): Promise<void> {
  faces.setBoxes(true);
  return showFile(file);
}

/** Opens the pictures that gave no face for one reason, as a view of their own under a title; one picture opens in the viewer. */
export async function openPictures(files: readonly number[], view: { title: string; body: string }): Promise<void> {
  if (files.length === 0) return;
  const only = files.length === 1 ? files[0] : undefined;
  if (only !== undefined) return openPicture(only);
  let rows: api.FileRow[] = [];
  if (!(await attempt(async () => (rows = await api.rows([...files]))))) return;
  openGroupView(rows, view);
}
