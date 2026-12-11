// The viewer's Faces (ADR 0065 §8, board 147): a part of the panel like
// every other (board 88), drawn for a photo the face models look at. A row
// per face found: its cut-out, who it is, and its button (a suggestion's
// two, Yes and Not {name}, board 213); the switch that
// draws the boxes on the picture; a face's menu; and the field of This is….
// The only markup written here is layout.

import type { JSX } from "preact";
import type { FileRow, Tag } from "../api";
import { allFacesOf, findWith } from "../facefind";
import * as faces from "../faces";
import { formatNumber, t } from "../i18n";
import * as meta from "../metadata";
import { openModels } from "../tabs";
import * as v from "../viewer";
import { Button, Disclosure, KeyHints, RelationList, Switch, type KeyHint } from "../ui";
import { hintPartsOf, titleOf } from "../commandtext";
import { commandOf, menuItems, notFaceRow, rowOf, type FaceCommand } from "./facesText";
import { focusPoint } from "./focusPoint";
import { MenuAt } from "./MenuAt";
import { TagField } from "./TagField";

export interface ViewerFacesProps {
  /** The file shown, an image. */
  id: number;
  row: FileRow;
}

/** What the part says in place of the rows, by how the file stands; "" when it is looked at and has rows or a face can be drawn. */
function lineOf(read: faces.FileFaces): string {
  if (read.state === "no_model") return t("faces.noModel");
  if (read.state === "waiting") return t("faces.waiting");
  if (read.state === "failed") return t("faces.failed");
  return "";
}

/** The faces found in the photo shown; nothing while no tag is recognised by face, and for a picture that is no photo. */
export function ViewerFaces({ id, row }: ViewerFacesProps): JSX.Element | null {
  const now = faces.shown.value;
  if (now?.file !== id) return null;
  const read = now.data;
  if (read.state === "off" || read.state === "not_photo") return null;
  const line = lineOf(read);
  const count = read.state === "ready" ? read.faces.length : 0;
  return (
    <div class="viewer__faces" onMouseEnter={() => (faces.over.value = true)} onMouseLeave={left}>
      <Disclosure
        title={t("faces.title")}
        open={meta.isOpen("faces")}
        onToggle={(open) => meta.setOpen("faces", open)}
        summary={line !== "" ? line : count === 0 ? t("faces.none") : t("faces.count", { count })}
        {...(count > 0 ? { count: formatNumber(count) } : {})}
      >
        {line === "" ? <Found id={id} row={row} read={read} /> : <span class="viewer__note">{line}</span>}
        {read.state === "no_model" ? (
          <Button size="sm" onClick={openModels}>
            {t("faces.openModels")}
          </Button>
        ) : null}
      </Disclosure>
      <FaceMenu id={id} row={row} read={read} />
    </div>
  );
}

/** The pointer left the part: no row is pointed at. */
function left(): void {
  faces.over.value = false;
  faces.pointed.value = null;
}

export interface FoundProps extends ViewerFacesProps {
  read: faces.FileFaces;
}

/** The rows (or that no face was found), the faces marked not a face, the field while a face is being named, Draw a face, and the switch. */
function Found({ id, row, read }: FoundProps): JSX.Element {
  return (
    <>
      {read.faces.length === 0 ? (
        <span class="viewer__note">{t("faces.none")}</span>
      ) : (
        <Rows id={id} row={row} read={read} />
      )}
      <NotFaces id={id} row={row} read={read} />
      <Naming id={id} read={read} />
      <Drawing />
      <Switch label={t("faces.show")} checked={faces.boxesOn()} onChange={faces.setBoxes} />
    </>
  );
}

/** A row per face: its cut-out, who it is, and one button; the row pointed at marks its box. */
function Rows({ id, row, read }: FoundProps): JSX.Element {
  const list = read.faces;
  const pointed = list.findIndex((f) => f.number === faces.pointed.value);
  const press = (index: number): void => {
    const face = list[index];
    if (face) pressed(id, face);
  };
  const open = (index: number): void => {
    const face = list[index];
    if (face) faces.openMenu(face, focusPoint());
  };
  return (
    <RelationList
      items={list.map((f) => rowOf(f, row, read))}
      onOpen={open}
      onAction={press}
      onDecline={(index) => {
        const face = list[index];
        if (face) void v.answerFace(face, "no");
      }}
      {...(pointed >= 0 ? { active: pointed } : {})}
      onActive={(index) => (faces.pointed.value = index === null ? null : (list[index]?.number ?? null))}
    />
  );
}

/** The line "1 marked not a face" with Show (board 156), and while shown a row per box with It is a face. */
function NotFaces({ id, row, read }: FoundProps): JSX.Element | null {
  const boxes = read.notFaces;
  if (boxes.length === 0) return null;
  const listed = faces.notListed.value;
  return (
    <>
      <div class="viewer__face-line">
        <span class="viewer__note">{t("faces.notFaces", { count: boxes.length })}</span>
        <Button size="xs" variant="plain" onClick={faces.toggleNotListed}>
          {t(listed ? "faces.notFaces.hide" : "faces.notFaces.show")}
        </Button>
      </div>
      {listed ? (
        <RelationList
          items={boxes.map((box, i) => notFaceRow(box, row, read, read.notFacesMs[i] ?? 0))}
          onAction={(index) => {
            const box = boxes[index];
            if (box) void faces.markIsFace(id, box);
          }}
        />
      ) : null}
    </>
  );
}

/** Draw a face (Shift P) at the part's end; while drawing, that a face is drawn, the note of a box too small, and Stop. */
function Drawing(): JSX.Element {
  if (faces.drawing.value === null)
    return (
      <Button size="sm" icon="plus" title={titleOf("viewer", "drawFace")} onClick={faces.toggleDrawing}>
        {t("faces.draw")}
      </Button>
    );
  return (
    <>
      <div class="viewer__face-line">
        <span class="viewer__note">{t(faces.drawNote.value ? "faces.drawing.small" : "faces.drawing")}</span>
        <Button size="xs" variant="plain" onClick={faces.stopDrawing}>
          {t("faces.drawing.stop")}
        </Button>
      </div>
      <KeyHints items={drawKeys()} layout="column" aria-label={t("faces.drawing")} />
    </>
  );
}

/** The keys while a face is drawn: the drag draws the box, Escape stops. */
const drawKeys = (): KeyHint[] => [
  { keys: [t("key.name.drag")], text: t("faces.drawing.keys.drag") },
  { keys: hintPartsOf("viewer", "back"), text: t("faces.drawing.keys.stop") },
];

/** A row's button: Yes says yes to the suggestion; Change (also on a face the picture's tag names, already the person) and This is… open the field. */
function pressed(id: number, face: faces.FileFace): void {
  const who = faces.whoIs(face);
  if (who.look === "suggested") void v.answerFace(face, "yes");
  else faces.startNaming(face.number);
}

export interface NamingProps {
  id: number;
  read: faces.FileFaces;
}

/** This is…: a field that chooses a person, or makes one of the name typed; Escape or Cancel puts it away. */
function Naming({ id, read }: NamingProps): JSX.Element | null {
  const face = read.faces.find((f) => f.number === faces.naming.value);
  if (!face) return null;
  const onKey = (e: KeyboardEvent): void => {
    if (e.key !== "Escape") return;
    e.stopPropagation();
    faces.stopNaming();
  };
  return (
    <div class="viewer__face-name" onKeyDown={onKey}>
      <TagField
        on={new Set(face.answers.filter((a) => a.answer === "yes").map((a) => a.tag))}
        allowNew={false}
        only="person"
        autoFocus
        labelShown
        label={t("faces.field.label")}
        placeholder={t("faces.field.placeholder")}
        newRow={(name) => ({ label: t("faces.field.new", { name }), hint: t("faces.field.new.hint") })}
        onAdd={(who: Tag | string) => void faces.name(id, face, who)}
      />
      <Button size="xs" variant="plain" onClick={faces.stopNaming}>
        {t("faces.field.cancel")}
      </Button>
    </div>
  );
}

/** Runs a line of a face's menu. */
function run(command: FaceCommand, id: number, row: FileRow, read: faces.FileFaces, face: faces.FileFace): void {
  const { act, tag } = commandOf(command);
  if (act === "name") faces.startNaming(face.number);
  else if (act === "notFace") void faces.markNotFace(id, face);
  else if (act === "remove") void faces.removeDrawn(id, face);
  else if (act === "find") void findWith(row, read, face);
  else if (act === "all") void allFacesOf(id, face.number);
  else if (act === "clear") {
    const answer = face.answers.find((a) => a.tag === tag);
    if (answer) void faces.takeBack(id, answer);
  } else void faces.say(id, face, tag, act);
}

/** The menu of the face asked about, while it is open: from its row or its box on the picture. */
function FaceMenu({ id, row, read }: FoundProps): JSX.Element | null {
  const open = faces.menu.value;
  const face = open ? read.faces.find((f) => f.number === open.face) : undefined;
  if (!open || !face) return null;
  const drawn = faces.justDrawn.value === face.number;
  return (
    <MenuAt
      at={open.at}
      label={t("faces.menu.label")}
      items={menuItems(face, v.fileTags.value?.file === id ? v.fileTags.value.tags : [])}
      onSelect={(c) => run(c, id, row, read, face)}
      onClose={faces.closeMenu}
      {...(drawn ? { onEscape: () => void faces.removeDrawn(id, face).finally(faces.closeMenu) } : {})}
    />
  );
}
