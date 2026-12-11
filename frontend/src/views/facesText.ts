// What the viewer writes about a face (board 147): its row in the part
// Faces, its box's name on the picture, and the lines of its menu, from who
// the face is (faces.ts) and the tags of the file.

import type { FaceBox, FileRow, TagOnFile } from "../api";
import { faceCrop } from "../facecrop";
import * as faces from "../faces";
import { formatDate, formatList, formatPercent, t } from "../i18n";
import { thumbUrl } from "../picture";
import { shownTagName } from "../shipped";
import { tagById } from "../tagging";
import type { FaceLook, MenuEntry, RelationItem } from "../ui";

/** The side of a face in a row of the part: RelationList's picture. */
const ROW_FACE = 40;

/** A tag by its ID, as the app shows its name; "" for a tag no longer there. */
const nameOf = (tag: number): string => {
  const found = tagById(tag);
  return found ? shownTagName(found) : "";
};

/** The person a face is said, taken or suggested to be, by name; "" for no one. */
export function personOf(who: faces.Who): string {
  return who.look === "yours" || who.look === "taken" || who.look === "suggested" ? nameOf(who.tag) : "";
}

/** The name on the box's plate: the person, a suggestion with its score; none for a face no one is named for. */
export function boxLabel(who: faces.Who): string {
  if (who.look === "yours" || who.look === "taken") return nameOf(who.tag);
  if (who.look === "suggested")
    return t("faces.box.suggested", { name: nameOf(who.tag), score: formatPercent(who.score) });
  return "";
}

/** What a box is called for a screen reader. */
export function boxName(who: faces.Who): string {
  if (who.look === "yours") return nameOf(who.tag);
  if (who.look === "taken") return t("faces.box.takenName", { name: nameOf(who.tag) });
  if (who.look === "suggested") return t("faces.box.suggestedName", { name: nameOf(who.tag) });
  return t(who.look === "unread" ? "faces.box.unread" : "faces.box.none");
}

/** The look of a face's box: a face taken for the picture's tag is the person's, as one the owner named. */
export const lookOf = (who: faces.Who): FaceLook => (who.look === "taken" ? "yours" : who.look);

/** The note under a face no one is named for: what the owner said it is not, or that it is not read yet. */
function noneNote(face: faces.FileFace): string {
  const not = face.answers.filter((a) => a.answer === "no").map((a) => nameOf(a.tag));
  if (not.length > 0) return t("faces.row.not", { names: formatList(not) });
  return face.read ? "" : t("faces.row.notRead");
}

/** The note of a face the owner drew (board 156): drawn by you, and whether it is read by its box alone. */
const drawnNote = (face: faces.FileFace): string => t(face.byBox ? "faces.row.drawnByBox" : "faces.row.drawn");

/** A suggestion's two buttons, side by side (board 213): Yes, and Not with the person's name. */
const yesNot = (name: string): Pick<RelationItem, "action" | "decline"> => ({
  action: t("faces.action.yes"),
  decline: t("faces.menu.not", { name }),
});

/** The words of a face's row: the name, the note under it, and its button, a suggestion's two. */
function rowWords(face: faces.FileFace, who: faces.Who, actions: boolean): Omit<RelationItem, "picture"> {
  const act = (label: string): { action?: string } => (actions ? { action: label } : {});
  if (who.look === "yours")
    return {
      name: nameOf(who.tag),
      detail: face.drawn ? drawnNote(face) : t("faces.row.yours"),
      ...act(t("faces.action.change")),
    };
  if (who.look === "taken")
    return { name: nameOf(who.tag), detail: t("faces.row.taken"), ...act(t("faces.action.change")) };
  if (who.look === "suggested")
    return {
      name: t("faces.row.suggestedName", { name: nameOf(who.tag) }),
      detail: t("faces.row.suggested", { score: formatPercent(who.score) }),
      ...(actions ? yesNot(nameOf(who.tag)) : {}),
    };
  if (who.look === "unread")
    return { name: t("faces.row.none"), detail: t(face.failed === true ? "faces.row.failed" : "faces.row.small") };
  const note = face.drawn ? drawnNote(face) : noneNote(face);
  return { name: t("faces.row.none"), ...(note === "" ? {} : { detail: note }), ...act(t("faces.action.name")) };
}

/** The size of the picture the faces were found in. */
export interface Read {
  width: number;
  height: number;
}

/** A face's row in the part: its cut-out from the file's thumbnail, who it is, and its button. */
export function rowOf(
  face: faces.FileFace,
  file: Pick<FileRow, "id" | "thumbV"> | undefined,
  read: Read,
  actions = true,
): RelationItem {
  const who = faces.whoIs(face);
  const src = file && file.thumbV !== "" ? thumbUrl(file.id, file.thumbV, true) : undefined;
  const picture = src === undefined ? {} : { src, place: faceCrop(face.box, read.width, read.height, ROW_FACE) };
  return { ...rowWords(face, who, actions), picture };
}

// ---- a face's menu ----

/** What a line of a face's menu does: This is…, find the pictures with the face, all faces, Not a face, Remove this box (a face drawn), or an answer for a tag. */
export type FaceCommand = "name" | "find" | "all" | "notFace" | "remove" | `${"yes" | "no" | "clear"}:${number}`;

/** The people confirmed on the picture that a face could be said to be: recognised by face, not answered for this face, and not the one it is taken for. */
function onPicture(face: faces.FileFace, onFile: readonly TagOnFile[]): TagOnFile[] {
  const answered = new Set([...face.answers.map((a) => a.tag), face.taken]);
  const people = new Set(faces.people().map((p) => p.id));
  return onFile.filter((x) => x.state === "confirmed" && people.has(x.tag) && !answered.has(x.tag));
}

/** The first lines: Yes and Not for a suggestion; This is… and Not for a face taken for the picture's tag, already the person; This is…, Not and Clear for a face the owner named. */
function answerLines(face: faces.FileFace, who: faces.Who): MenuEntry<FaceCommand>[] {
  const naming: MenuEntry<FaceCommand> = { value: "name", label: t("faces.menu.name") };
  const name = personOf(who);
  if (who.look === "taken") return [naming, { value: `no:${who.tag}`, label: t("faces.menu.not", { name }) }];
  if (who.look === "suggested")
    return [
      { value: `yes:${who.tag}`, label: t("faces.menu.yes", { name }), active: true },
      { value: `no:${who.tag}`, label: t("faces.menu.not", { name }) },
      naming,
    ];
  if (who.look === "yours")
    return [
      naming,
      { value: `no:${who.tag}`, label: t("faces.menu.not", { name }) },
      { value: `clear:${who.tag}`, label: t("faces.menu.clear") },
    ];
  return faces.readable(face) ? [naming] : [];
}

/** The lines of a face's menu (board 147, section 2), by who the face is. */
export function menuItems(face: faces.FileFace, onFile: readonly TagOnFile[]): MenuEntry<FaceCommand>[] {
  const who = faces.whoIs(face);
  const lines = answerLines(face, who);
  if (faces.readable(face) && who.look !== "yours")
    for (const tag of onPicture(face, onFile))
      lines.push({
        value: `yes:${tag.tag}`,
        label: t("faces.menu.is", { name: shownTagName(tag) }),
        hint: t("faces.menu.is.hint"),
      });
  for (const a of face.answers.filter((x) => x.answer === "no"))
    lines.push({ value: `clear:${a.tag}`, label: t("faces.menu.takeBack", { name: nameOf(a.tag) }) });
  const looks: MenuEntry<FaceCommand>[] = faces.readable(face)
    ? [
        "-",
        { value: "find", label: t("faces.menu.find"), disabled: !face.read },
        { value: "all", label: t("faceview.allFaces") },
      ]
    : [];
  return [...lines, ...looks, ...lastLine(face, lines.length + looks.length > 0)];
}

/** The last line of every face's menu, after a divider (board 156): Remove this box for a face the owner drew, else Not a face. */
function lastLine(face: faces.FileFace, divided: boolean): MenuEntry<FaceCommand>[] {
  const line: MenuEntry<FaceCommand> = face.drawn
    ? { value: "remove", label: t("faces.menu.removeBox") }
    : { value: "notFace", label: t("faces.menu.notFace") };
  return divided ? ["-", line] : [line];
}

/** A command of the menu taken apart: what it does, and for which tag (0 for none). */
export function commandOf(command: FaceCommand): {
  act: "name" | "find" | "all" | "notFace" | "remove" | "yes" | "no" | "clear";
  tag: number;
} {
  if (command === "name" || command === "find" || command === "all" || command === "notFace" || command === "remove")
    return { act: command, tag: 0 };
  const [act, tag] = command.split(":");
  return { act: act === "yes" || act === "no" ? act : "clear", tag: Number(tag) };
}

/** A row of a box marked not a face, listed by Show (board 156): its cut-out, the note Not a face, and It is a face. */
export function notFaceRow(
  box: FaceBox,
  file: Pick<FileRow, "id" | "thumbV"> | undefined,
  read: Read,
  markedMs: number,
): RelationItem {
  const src = file && file.thumbV !== "" ? thumbUrl(file.id, file.thumbV, true) : undefined;
  const picture = src === undefined ? {} : { src, place: faceCrop(box, read.width, read.height, ROW_FACE) };
  const detail = markedMs > 0 ? { detail: t("faces.row.markedBy", { date: formatDate(markedMs) }) } : {};
  return { name: t("faces.row.notFace"), action: t("faces.action.isFace"), picture, ...detail };
}
