// The panel beside the stage (boards 3, 31, 36, 83 and 88): every part a
// Disclosure with its summary while folded and at most one small control at
// its end, in order: File, View (images), Metadata, Location (a photo
// whose metadata gives a place, board 149), Description (images),
// Source, Sequence (a picture in one, board 117), Tags, Collections,
// Colours (images), Note, or in the order the
// owner set in Settings › Viewer, without the parts hidden there (board
// 102); then the extensions' parts (board 196) and Sent; the keys hint at
// its foot. File, Description and Tags are open at
// first; the owner's folds are kept.

import type { JSX } from "preact";
import { copyFile } from "../actions";
import type { FileRow } from "../api";
import { formatDateTime, formatNumber, formatSize, t } from "../i18n";
import type { CommandId } from "../commands";
import { hintPartsOf, labelOf } from "../commandtext";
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
import { kindText } from "./kind";
import { changesText } from "./look";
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
import { ViewerExtensions } from "./ViewerExtensions";
import { fromName } from "./ViewerBar";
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

/** The size of the picture in pixels, once it has loaded; a stand-in's is the original's, never the preview's (board 81). */
function dimensions(row: FileRow): string {
  const size = standInOf(row.id) && row.width > 0 ? { width: row.width, height: row.height } : v.natural.value;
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
    { label: t("details.size"), value: formatSize(row.size) },
  ];
  if (row.kind === "image") items.push({ label: t("viewer.fact.dimensions"), value: dimensions(row) });
  const shown = standInOf(row.id);
  if (shown) items.push({ label: t("standin.shown.label"), value: si.shownText(shown) });
  items.push({ label: t("viewer.fact.created"), value: time(row.createdMs) });
  items.push({ label: t("details.changed"), value: time(row.modifiedMs) });
  return items;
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

/** The folded file part on one line: kind, size and, for a picture, its dimensions; "preview" last for a stand-in. */
function summary(row: FileRow): string {
  const shown = standInOf(row.id);
  return meta.joined([
    kindText(row),
    formatSize(row.size),
    row.kind === "image" ? dimensions(row) : "",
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

/** The look-only viewer's panel (board 57): File, Metadata, Location and Source as in the full one, in the owner's order, and Faces over the Faces view (board 151); from Review, the group's item; the keys, once: Review's part names them while it draws its own. */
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
      {from === "review" && reviewKeysShown(id) ? null : <LookKeys from={from} />}
    </aside>
  );
}

export interface LookKeysProps {
  from: v.ViewerFrom;
}

/** The keys of the look-only viewer at the panel's foot, no heading: step, tick in Review, and back to the screen. */
function LookKeys({ from }: LookKeysProps): JSX.Element {
  const items: KeyHint[] = [
    {
      keys: [...hintPartsOf("viewer", "previous"), ...hintPartsOf("viewer", "next")],
      text: t("viewer.look.keys.step"),
    },
    ...(v.list.value.tick ? [{ keys: [t("key.name.space")], text: t("viewer.look.keys.tick") }] : []),
    ...faceKeys(),
    { keys: hintPartsOf("viewer", "back"), text: t("viewer.back", { name: fromName(from) }) },
  ];
  return (
    <div class="viewer__keys">
      <KeyHints layout="column" items={items} aria-label={t("viewer.look.keys")} />
    </div>
  );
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

/** A row of the viewer's main keys: its commands, one or a pair, and the row's own words for a pair. */
interface MainKey {
  ids: readonly [CommandId<"viewer">, ...CommandId<"viewer">[]];
  text?: "viewer.look.keys.step" | "viewer.keys.turn" | "viewer.keys.flip";
}

/** The viewer's main keys, as board 3 draws them; every other key is in the keyboard help. */
const MAIN_KEYS: readonly MainKey[] = [
  { ids: ["previous", "next"], text: "viewer.look.keys.step" },
  { ids: ["fit"] },
  { ids: ["full"] },
  { ids: ["turnRight", "turnLeft"], text: "viewer.keys.turn" },
  { ids: ["flipX", "flipY"], text: "viewer.keys.flip" },
  { ids: ["tag"] },
  { ids: ["fullScreen"] },
  { ids: ["back"] },
];

/** The viewer's main keys at the foot of its panel, in one column, then ? for every key in the keyboard help (board 13). */
function ViewerKeys(): JSX.Element {
  const items: KeyHint[] = MAIN_KEYS.map(({ ids, text }) => ({
    keys: ids.flatMap((id) => hintPartsOf("viewer", id)),
    text: text === undefined ? labelOf("viewer", ids[0]) : t(text),
  }));
  items.push({ keys: hintPartsOf("keysHelp", "toggle"), text: t("viewer.keys.all") });
  return (
    <div class="viewer__keys">
      <KeyHints layout="column" items={items} aria-label={t("viewer.keys.hint")} />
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
      <ViewerKeys />
    </aside>
  );
}
