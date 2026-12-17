// The panel beside the stage (boards 3, 31, 36, 83 and 88): every part a
// Disclosure with its summary while folded and at most one small control at
// its end, in order: File, View (images), Metadata, Location (a photo
// whose metadata gives a place, board 149), Description (images),
// Source, Sequence (a picture in one, board 117), Tags, Collections,
// Colours (images), Note, or in the order the
// owner set in Settings › Viewer, without the parts hidden there (board
// 102); then the extensions' parts (board 196) and Sent; one quiet All keys
// at its foot, which opens the keyboard help: each key is in its control's
// tooltip, no list of them here (board 222). File, Description and Tags are
// open at first; the owner's folds are kept.

import type { JSX } from "preact";
import { copyFile } from "../actions";
import type { FileRow, NsfwFolder } from "../api";
import { nameById } from "../extensionlist";
import { formatDateTime, formatLength, formatNumber, formatSize, t } from "../i18n";
import { hintPartsOf, titleWith } from "../commandtext";
import * as keyhelp from "../keyhelp";
import * as faces from "../faces";
import * as meta from "../metadata";
import * as parts from "../panelparts";
import * as s from "../state";
import * as rows from "../rows";
import * as shellcalls from "../shellcalls";
import { Banner, Button, Disclosure, Field, KeyHints, PropertyList, type KeyHint, type PropertyItem } from "../ui";
import * as si from "../standin";
import * as v from "../viewer";
import { changes } from "../transform";
import { isVideo } from "../videos";
import { kindText } from "./kind";
import { changesText } from "./look";
import { becauseOf } from "./nsfwLines";
import { ViewerDescription } from "./ViewerDescription";
import { ViewerLocation } from "./ViewerLocation";
import { ViewerMetadata } from "./ViewerMetadata";
import { ViewerSource } from "./ViewerSource";
import { ViewerColours } from "./ViewerColours";
import { ViewerSequence } from "./ViewerSequence";
import { ViewerFaces } from "./ViewerFaces";
import { ViewerTags } from "./ViewerTags";
import { ViewerCollections } from "./ViewerCollections";
import { ViewerSent } from "./ViewerSent";
import { ViewerGroup } from "./ViewerGroup";
import { ViewerExtensions } from "./ViewerExtensions";
import { keysShown as reviewKeysShown, ViewerReview } from "./ViewerReview";

export interface ViewerInfoProps {
  /** The file shown. */
  id: number;
}

export interface NoteFieldProps {
  /** The file shown: a note read for another file is not drawn. */
  id: number;
}

export interface FactsProps {
  row: FileRow;
}

export interface FilePartProps {
  /** The file shown. */
  id: number;
  /** The file's row; the part is empty until it has come. */
  row: FileRow | undefined;
  /** Copy path and Open with the default program at the foot of the part: the full viewer's. */
  actions?: boolean;
}

/** The size of the picture in pixels, once it has loaded; a stand-in's is the original's, never the preview's, and empty where the app does not know it (board 81). */
function dimensions(row: FileRow): string {
  const original =
    (row.standIn !== "" || isVideo(row)) && row.width > 0 ? { width: row.width, height: row.height } : undefined;
  const size = original ?? si.loadedSize(row, v.natural.value);
  if (!size || size.width === 0) return "";
  return t("viewer.dimensions", { width: formatNumber(size.width), height: formatNumber(size.height) });
}

/** The folder of the file: from its path once read, since a site, a batch or another screen's list shows files of other folders; the open folder's until then in the full viewer. */
function folderOf(id: number): string | undefined {
  const known = v.filePath.value;
  if (known?.file === id) return s.parentPath(known.path);
  return v.list.value.from === undefined ? s.location.value?.dir.path : "";
}

const time = (ms: number): string => (ms > 0 ? formatDateTime(ms) : "");

/** The picture shown in place of the file, once its detail is read; none for a file the worker reads itself (board 81). */
function standInOf(id: number): si.StandIn | undefined {
  const now = v.standIn.value;
  return now?.file === id && si.isStandIn(now.shown) ? now.shown : undefined;
}

/** The rows of the facts: what is known of the file, and for a stand-in what is shown (board 81). */
function facts(row: FileRow): PropertyItem[] {
  const items: PropertyItem[] = [
    { label: t("viewer.fact.name"), value: row.name },
    { label: t("viewer.fact.folder"), value: folderOf(row.id), mono: true },
    { label: t("details.kind"), value: kindText(row) },
    ...(row.videoMs > 0 ? [{ label: t("video.length"), value: formatLength(row.videoMs) }] : []),
    { label: t("details.size"), value: formatSize(row.size) },
  ];
  if (isVideo(row)) items.push({ label: t("viewer.fact.dimensions"), value: dimensions(row) });
  const unknown = row.standIn !== "" && row.width <= 0; // a PureRef board's
  if (row.kind === "image" && !unknown) items.push({ label: t("viewer.fact.dimensions"), value: dimensions(row) });
  const shown = standInOf(row.id);
  if (shown) items.push({ label: t("standin.shown.label"), value: si.shownText(shown, nameById(row.drawnBy)) });
  items.push({ label: t("viewer.fact.created"), value: time(row.createdMs) });
  items.push({ label: t("details.changed"), value: time(row.modifiedMs) });
  const by = v.nsfwBy.value;
  if (by) items.push({ label: t("nsfw.files"), value: <MarkedFolder folder={by} /> });
  return items;
}

export interface MarkedFolderProps {
  folder: NsfwFolder;
}

/** The folder the file is NSFW by (board 232): a press opens it, where its mark can be taken off. */
function MarkedFolder({ folder }: MarkedFolderProps): JSX.Element {
  const open = (event: MouseEvent): void => {
    event.preventDefault();
    v.close();
    void s.openDir(folder.id);
  };
  return (
    <a class="viewer__link" href="#" title={folder.path} onClick={open}>
      {becauseOf(folder.name)}
    </a>
  );
}

export interface SmallPreviewProps {
  shown: si.StandIn;
}

/** A preview under 512 pixels on its long side: why, and what helps (board 81). */
function SmallPreview({ shown }: SmallPreviewProps): JSX.Element {
  return (
    <Banner tone="warn" title={t("standin.small.title")}>
      {si.smallText(shown)}
    </Banner>
  );
}

/** What is known of the file; a small preview says so. */
function Facts({ row }: FactsProps): JSX.Element {
  const shown = standInOf(row.id);
  return (
    <>
      <PropertyList items={facts(row)} />
      {shown && si.isSmall(shown) ? <SmallPreview shown={shown} /> : null}
    </>
  );
}

/** The folded file part on one line: kind, size, a video's length and, for a picture or a video, its dimensions; "preview" last for a stand-in. */
function summary(row: FileRow): string {
  const shown = standInOf(row.id);
  return meta.joined([
    kindText(row),
    formatSize(row.size),
    row.videoMs > 0 ? formatLength(row.videoMs) : "",
    row.kind === "image" || isVideo(row) ? dimensions(row) : "",
    shown ? si.summaryWord(shown) : "",
  ]);
}

export interface FileActionsProps {
  id: number;
}

/** Copy path and Open with the default program, inside the File part. */
function FileActions({ id }: FileActionsProps): JSX.Element {
  return (
    <div class="viewer__actions">
      <Button size="sm" onClick={() => void copyFile(id)}>
        {t("action.copyPath")}
      </Button>
      <Button size="sm" onClick={() => void shellcalls.openFile(id)}>
        {t("viewer.openExternal")}
      </Button>
    </div>
  );
}

/** The file's part of the panel, open at first, which folds to its summary. */
function FilePart({ id, row, actions = false }: FilePartProps): JSX.Element {
  return (
    <Disclosure
      title={t("viewer.file")}
      open={meta.panel.value.file}
      onToggle={(open) => meta.setOpen("file", open)}
      summary={row ? summary(row) : ""}
    >
      {row ? <Facts row={row} /> : null}
      {actions ? <FileActions id={id} /> : null}
    </Disclosure>
  );
}

/** What the view does that the file does not: the turn kept for it and the flips of the moment, with Reset; folded at first to "As the file is" or the changes (boards 35 and 88). */
function ViewPart(): JSX.Element {
  const made = changes(v.look());
  return (
    <Disclosure
      title={t("viewer.view")}
      open={meta.panel.value.view}
      onToggle={(open) => meta.setOpen("view", open)}
      summary={made.length > 0 ? changesText(made) : t("viewer.view.summary")}
    >
      <span>{made.length > 0 ? t("viewer.view.changed", { changes: changesText(made) }) : t("viewer.view.plain")}</span>
      <div class="viewer__actions">
        <Button size="sm" disabled={made.length === 0} onClick={v.resetLook}>
          {t("viewer.view.reset")}
        </Button>
      </div>
      <span class="viewer__view-hint">{t("viewer.view.hint")}</span>
    </Disclosure>
  );
}

/** The note of the file, in a fold: open whenever the file has a note, else as the owner left it. Until the note has been read the field is empty and takes no typing; once saved, its hint says so. */
function NoteField({ id }: NoteFieldProps): JSX.Element {
  const note = v.note.value;
  const text = note?.file === id ? note.text : "";
  return (
    <Disclosure
      title={t("viewer.note")}
      open={v.noteOpen(id)}
      onToggle={(open) => v.setNoteOpen(id, open)}
      summary={text.split("\n")[0] ?? ""}
    >
      <Field
        multiline
        aria-label={t("viewer.note")}
        hint={v.noteSaved.value === id ? t("viewer.note.saved") : t("viewer.note.hint")}
        value={text}
        readOnly={!v.noteRead(id)}
        onChange={v.setNote}
      />
    </Disclosure>
  );
}

export interface LookInfoProps extends ViewerInfoProps {
  row: FileRow | undefined;
  from: v.ViewerFrom;
}

/** The parts the look-only viewer has (board 57). */
const LOOK_PARTS: readonly parts.Part[] = ["file", "metadata", "location", "source"];

/** The look-only viewer's panel (board 57): File, Metadata, Location and Source as in the full one, in the owner's order, and Faces over the Faces view (board 151); from Review, the group's item; the answering keys, once: Review's part names them while it draws its own; All keys at the foot (board 222). */
function LookInfo({ id, row, from }: LookInfoProps): JSX.Element {
  return (
    <aside class="panel viewer__info">
      {parts
        .drawnParts()
        .filter((p) => LOOK_PARTS.includes(p) || (from === "faces" && p === "faces"))
        .map((p) => (
          <PanelPart key={p} part={p} id={id} row={row} actions={false} />
        ))}
      {from === "review" ? <ViewerReview id={id} /> : null}
      {from === "review" && reviewKeysShown(id) ? null : <AnswerKeys />}
      <AllKeys />
    </aside>
  );
}

/** The look-only viewer's answering keys beside what they answer, no heading: tick in a list that ticks, Yes, Not and Next face from People; none elsewhere. Stepping and going back are in their controls' tooltips (board 222). */
function AnswerKeys(): JSX.Element | null {
  const items: KeyHint[] = [
    ...(v.list.value.tick ? [{ keys: [t("key.name.space")], text: t("viewer.look.keys.tick") }] : []),
    ...faceKeys(),
  ];
  if (items.length === 0) return null;
  return <KeyHints layout="column" items={items} aria-label={t("viewer.look.keys")} />;
}

/** Y, R and Tab in the viewer opened from People (board 213): the answers named for the person suggested on the face opened, and Next face. */
function faceKeys(): KeyHint[] {
  const id = v.file();
  if (!v.walksFaces() || id === undefined) return [];
  const name = faces.suggestedOnOpened(id);
  const answers: KeyHint[] = [
    { keys: hintPartsOf("viewer", "faceYes"), text: t("faces.menu.yes", { name }) },
    { keys: hintPartsOf("viewer", "faceNot"), text: t("faces.menu.not", { name }) },
  ];
  return [
    ...(name === "" ? [] : answers),
    { keys: hintPartsOf("viewer", "nextFace"), text: t("viewer.look.keys.nextFace") },
  ];
}

/** All keys at the panel's foot: one quiet button that opens the keyboard help, as ? does (board 222). */
function AllKeys(): JSX.Element {
  const label = t("viewer.keys.all");
  return (
    <div class="viewer__keys">
      <Button
        size="sm"
        variant="plain"
        icon="help"
        title={titleWith(label, "keysHelp", "toggle")}
        onClick={keyhelp.show}
      >
        {label}
      </Button>
    </div>
  );
}

export interface PanelPartProps extends FilePartProps {
  part: parts.Part;
}

/** Whether the file is a picture: the parts only a picture has wait for its row. */
const isImage = (row: FileRow | undefined): row is FileRow => row?.kind === "image";

/** How each part of the panel is drawn; a part a file does not have is nothing. */
const PART_DRAW: Readonly<Record<parts.Part, (p: PanelPartProps) => JSX.Element | null>> = {
  file: ({ id, row, actions }) => <FilePart id={id} row={row} actions={actions ?? false} />,
  view: ({ row }) => (isImage(row) ? <ViewPart /> : null),
  metadata: ({ id, row }) => (row ? <ViewerMetadata id={id} kind={row.kind} /> : null),
  location: ({ id, row }) => (isImage(row) ? <ViewerLocation id={id} /> : null),
  description: ({ id, row }) => (isImage(row) ? <ViewerDescription id={id} /> : null),
  source: ({ id }) => <ViewerSource id={id} />,
  sequence: ({ id, row }) => (isImage(row) ? <ViewerSequence id={id} /> : null),
  group: ({ id }) => <ViewerGroup id={id} />,
  tags: ({ id }) => <ViewerTags id={id} />,
  faces: ({ id, row }) => (isImage(row) ? <ViewerFaces id={id} row={row} /> : null),
  collections: ({ id }) => <ViewerCollections id={id} />,
  colours: ({ id, row }) => (isImage(row) ? <ViewerColours id={id} name={row.name} /> : null),
  note: ({ id }) => <NoteField id={id} />,
};

/** One part of the panel, as the owner ordered them (board 102). */
function PanelPart(props: PanelPartProps): JSX.Element | null {
  const draw = PART_DRAW[props.part];
  return draw(props);
}

/** The panel of the file: the full viewer's, or the look-only one's. */
export function ViewerInfo({ id }: ViewerInfoProps): JSX.Element {
  void rows.rowsVersion.value; // the facts come with the row
  const row = v.row(id);
  const from = v.list.value.from;
  if (from !== undefined) return <LookInfo id={id} row={row} from={from} />;
  return (
    <aside class="panel viewer__info">
      {parts.drawnParts().map((p) => (
        <PanelPart key={p} part={p} id={id} row={row} actions />
      ))}
      <ViewerExtensions id={id} kind={row?.kind ?? ""} />
      <ViewerSent id={id} />
      <AllKeys />
    </aside>
  );
}
