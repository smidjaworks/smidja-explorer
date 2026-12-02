// The panel beside the stage: what the file is, what can be done with it,
// the metadata it carries, where it came from, its tags and its note
// (boards 5, 31 and 36).

import type { JSX } from "preact";
import { copyFile } from "../actions";
import type { FileRow } from "../api";
import { formatDateTime, formatNumber, formatSize, t } from "../i18n";
import * as meta from "../metadata";
import * as s from "../state";
import { Badge, Button, Disclosure, Field, PropertyList, type PropertyItem, Heading } from "../ui";
import * as v from "../viewer";
import { changes } from "../transform";
import { kindText } from "./kind";
import { changesText } from "./look";
import { ViewerMetadata } from "./ViewerMetadata";
import { ViewerSource } from "./ViewerSource";
import { ViewerColours } from "./ViewerColours";
import { ViewerSuggestions } from "./ViewerSuggestions";

import { ViewerTags } from "./TagEditor";
import { ViewerCollections } from "./ViewerCollections";
import { fromName } from "./ViewerBar";
import { ViewerReview } from "./ViewerReview";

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
  /** The file's row; the part is empty until it has come. */
  row: FileRow | undefined;
}

/** The size of the picture in pixels, once it has loaded. */
function dimensions(): string {
  const size = v.natural.value;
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

/** The rows of the facts: what is known of the file. */
function facts(row: FileRow): PropertyItem[] {
  const items: PropertyItem[] = [
    { label: t("viewer.fact.name"), value: row.name },
    { label: t("viewer.fact.folder"), value: folderOf(row.id), mono: true },
    { label: t("details.kind"), value: kindText(row) },
    { label: t("details.size"), value: formatSize(row.size) },
  ];
  if (row.kind === "image") items.push({ label: t("viewer.fact.dimensions"), value: dimensions() });
  items.push({ label: t("viewer.fact.created"), value: time(row.createdMs) });
  items.push({ label: t("details.changed"), value: time(row.modifiedMs) });
  return items;
}

/** What is known of the file. */
function Facts({ row }: FactsProps): JSX.Element {
  return <PropertyList items={facts(row)} />;
}

/** The folded file part on one line: kind, size and, for a picture, its dimensions. */
function summary(row: FileRow): string {
  return meta.joined([kindText(row), formatSize(row.size), row.kind === "image" ? dimensions() : ""]);
}

/** The file's part of the panel, which folds to its summary. */
function FilePart({ row }: FilePartProps): JSX.Element {
  return (
    <Disclosure
      title={t("viewer.file")}
      open={meta.panel.value.file}
      onToggle={(open) => meta.setOpen("file", open)}
      summary={row ? summary(row) : ""}
    >
      {row ? <Facts row={row} /> : null}
    </Disclosure>
  );
}

/** What the view does that the file does not: the turn kept for it and the flips of the moment, with Reset (board 35). */
function ViewPart(): JSX.Element {
  const made = changes(v.look());
  return (
    <section class="viewer__view" aria-label={t("viewer.view")}>
      <Heading level={3} flush title={t("viewer.view")} />
      <span>{made.length > 0 ? t("viewer.view.changed", { changes: changesText(made) }) : t("viewer.view.plain")}</span>
      <div class="viewer__actions">
        <Button size="sm" disabled={made.length === 0} onClick={v.resetLook}>
          {t("viewer.view.reset")}
        </Button>
      </div>
      <span class="viewer__view-hint">{t("viewer.view.hint")}</span>
    </section>
  );
}

/** The note of the file, in a fold: open whenever the file has a note, else as the owner left it. Until the note has been read the field is empty; typing then starts a new note. */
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
      <Field multiline aria-label={t("viewer.note")} hint={t("viewer.note.hint")} value={text} onChange={v.setNote} />
    </Disclosure>
  );
}

export interface LookInfoProps extends ViewerInfoProps {
  row: FileRow | undefined;
  from: v.ViewerFrom;
}

/** The look-only viewer's panel (board 57): File, Metadata and Source as in the full one; from Review, the group's item; the keys. */
function LookInfo({ id, row, from }: LookInfoProps): JSX.Element {
  return (
    <aside class="panel viewer__info">
      <FilePart row={row} />
      {row ? <ViewerMetadata id={id} kind={row.kind} /> : null}
      <ViewerSource id={id} />
      {from === "review" ? <ViewerReview id={id} /> : null}
      <LookKeys from={from} />
    </aside>
  );
}

export interface LookKeysProps {
  from: v.ViewerFrom;
}

/** The keys of the look-only viewer: step, tick in Review, and back to the screen. */
function LookKeys({ from }: LookKeysProps): JSX.Element {
  return (
    <div class="viewer__keys">
      <Heading level={3} flush title={t("viewer.keys")} />
      <div class="viewer__look-keys">
        <span>
          <Badge variant="key">{t("viewer.key.left")}</Badge> <Badge variant="key">{t("viewer.key.right")}</Badge>{" "}
          {t("viewer.look.keys.step")}
        </span>
        {v.list.value.tick ? (
          <span>
            <Badge variant="key">{t("viewer.key.space")}</Badge> {t("viewer.look.keys.tick")}
          </span>
        ) : null}
        <span>
          <Badge variant="key">{t("viewer.key.esc")}</Badge> {t("viewer.back", { name: fromName(from) })}
        </span>
      </div>
    </div>
  );
}

/** The panel of the file: the full viewer's, or the look-only one's. */
export function ViewerInfo({ id }: ViewerInfoProps): JSX.Element {
  s.rowsVersion.value; // the facts come with the row
  const row = v.row(id);
  const from = v.list.value.from;
  if (from !== undefined) return <LookInfo id={id} row={row} from={from} />;
  return (
    <aside class="panel viewer__info">
      <FilePart row={row} />
      <div class="viewer__actions">
        <Button size="sm" onClick={() => void copyFile(id)}>
          {t("action.copyPath")}
        </Button>
        <Button size="sm" onClick={() => void s.openFile(id)}>
          {t("viewer.openExternal")}
        </Button>
      </div>
      {row?.kind === "image" ? <ViewPart /> : null}
      {row ? <ViewerMetadata id={id} kind={row.kind} /> : null}
      <ViewerSource id={id} />
      <ViewerTags />
      <ViewerCollections id={id} />
      <ViewerSuggestions id={id} />
      {row?.kind === "image" ? <ViewerColours id={id} name={row.name} /> : null}
      <NoteField id={id} />
      <div class="viewer__keys">
        <Heading level={3} flush title={t("viewer.keys")} />
        <span>{t("viewer.keys.hint")}</span>
      </div>
    </aside>
  );
}
