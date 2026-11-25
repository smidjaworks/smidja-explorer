// The panel beside the stage: what the file is, what can be done with it,
// its tags and its note.

import type { JSX } from "preact";
import { copyFile } from "../actions";
import type { FileRow } from "../api";
import { formatDateTime, formatNumber, formatSize, t } from "../i18n";
import * as s from "../state";
import { Button, Field, PropertyList, type PropertyItem } from "../ui";
import * as v from "../viewer";
import { kindText } from "./kind";
import { ViewerTags } from "./TagEditor";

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

/** The size of the picture in pixels, once it has loaded. */
function dimensions(): string {
  const size = v.natural.value;
  if (!size || size.width === 0) return "";
  return t("viewer.dimensions", { width: formatNumber(size.width), height: formatNumber(size.height) });
}

const time = (ms: number): string => (ms > 0 ? formatDateTime(ms) : "");

/** The rows of the facts: what is known of the file. */
function facts(row: FileRow): PropertyItem[] {
  const items: PropertyItem[] = [
    { label: t("viewer.fact.name"), value: row.name },
    { label: t("viewer.fact.folder"), value: s.location.value?.dir.path, mono: true },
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
      <h2 class="viewer__heading">{t("viewer.file")}</h2>
      {row ? <Facts row={row} /> : null}
      <div class="viewer__actions">
        <Button size="sm" onClick={() => void copyFile(id)}>
          {t("action.copyPath")}
        </Button>
        <Button size="sm" onClick={() => void s.openFile(id)}>
          {t("viewer.openExternal")}
        </Button>
      </div>
      <ViewerTags />
      <NoteField id={id} />
      <div class="viewer__keys">
        <span class="section-label">{t("viewer.keys")}</span>
        <span>{t("viewer.keys.hint")}</span>
      </div>
    </aside>
  );
}
