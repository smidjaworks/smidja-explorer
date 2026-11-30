// The panel beside the stage: what the file is, what can be done with it,
// the metadata it carries, where it came from, its tags and its note
// (boards 5, 31 and 36).

import type { JSX } from "preact";
import { copyFile } from "../actions";
import type { FileRow } from "../api";
import { formatDateTime, formatNumber, formatSize, t } from "../i18n";
import * as meta from "../metadata";
import * as s from "../state";
import { Button, Disclosure, Field, PropertyList, type PropertyItem } from "../ui";
import * as v from "../viewer";
import { changes } from "../transform";
import { kindText } from "./kind";
import { changesText } from "./look";
import { ViewerMetadata } from "./ViewerMetadata";
import { ViewerSource } from "./ViewerSource";
import { ViewerSuggestions } from "./ViewerSuggestions";
import { ViewerTags } from "./TagEditor";
import { ViewerCollections } from "./ViewerCollections";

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

/** The folder of the file: from its path once read, since a site or a batch shows files of other folders; the open folder's until then. */
function folderOf(id: number): string | undefined {
  const known = v.filePath.value;
  return known?.file === id ? s.parentPath(known.path) : s.location.value?.dir.path;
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
      <span class="section-label">{t("viewer.view")}</span>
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

/** The note of the file. Until it has been read the field is empty; typing then starts a new note. */
function NoteField({ id }: NoteFieldProps): JSX.Element {
  const note = v.note.value;
  return (
    <Field
      multiline
      label={t("viewer.note")}
      hint={t("viewer.note.hint")}
      value={note?.file === id ? note.text : ""}
      onChange={v.setNote}
    />
  );
}

/** The panel of the file. */
export function ViewerInfo({ id }: ViewerInfoProps): JSX.Element {
  s.rowsVersion.value; // the facts come with the row
  const row = s.row(id);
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
      <NoteField id={id} />
      <div class="viewer__keys">
        <span class="section-label">{t("viewer.keys")}</span>
        <span>{t("viewer.keys.hint")}</span>
      </div>
    </aside>
  );
}
