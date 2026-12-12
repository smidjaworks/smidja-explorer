// The text beside the picture in Reading (board 239): the name with its
// menu, the folder, the whole description with the words searched marked,
// its fields, the tags it suggests, who wrote it, and Edit, Open in the
// viewer and Describe again; under Earlier the model's words that yours
// stand in place of. Edit turns the text into a field, with Save and go on.

import type { JSX } from "preact";
import { useEffect, useRef } from "preact/hooks";
import type * as api from "../api";
import { titleWith } from "../commandtext";
import { searchWith } from "../describesearch";
import * as describing from "../describing";
import * as rd from "../descriptionsreading";
import * as dt from "../descriptiontags";
import * as dv from "../descriptionsview";
import { formatNumber, t } from "../i18n";
import { lookInDescriptions } from "../looks";
import {
  Button,
  Disclosure,
  Field,
  Heading,
  Marked,
  MenuButton,
  PropertyList,
  Prose,
  type MarkRange,
  type MenuEntry,
} from "../ui";
import { takeFocus } from "../ui/focus";
import { NoText, type RowProps } from "./DescriptionRowParts";
import { fieldLabel, madeBy } from "./descriptionText";
import { SuggestedTags } from "./DescriptionTags";

const EDIT_LINES = 9; // the height of the field, in lines of text

/** The words of the text the row's excerpt marked, by UTF-16 offsets in the whole text. */
function marksIn(row: api.DescriptionRow, text: string): MarkRange[] {
  if (row.marks.length === 0) return [];
  const at = text.replace(/[\n\r\t]/g, " ").indexOf(row.text);
  return at < 0 ? [] : row.marks.map((m) => ({ start: m.start + at, end: m.end + at }));
}

/** The words of the description shown that are the phrases of the tags it suggests (board 111). */
function tagMarks(file: number): MarkRange[] {
  const now = dt.suggested.value;
  return now?.file === file ? [...now.tags.marks] : [];
}

/** The text of the picture read, once it is there, or the field that edits it. */
export function DescriptionsText(): JSX.Element {
  const row = dv.chosenRow();
  const now = rd.shown.value;
  if (!row) return <div class="descriptions__words" />;
  const d = now?.file === row.file ? now.description : null;
  return (
    <div class="descriptions__words">
      <Heading title={row.name} {...(d ? { end: <More file={row.file} description={d} /> } : {})} />
      <span class="descriptions__path">{row.dirPath}</span>
      {d ? <Body row={row} description={d} /> : null}
    </div>
  );
}

export interface DescribedProps extends RowProps {
  description: api.Description;
}

/** The description, or the field in its place; its fields and who wrote it stay under either. */
function Body({ row, description: d }: DescribedProps): JSX.Element {
  const editing = rd.editing.value !== null;
  return (
    <>
      {editing ? <EditText /> : <Written row={row} description={d} />}
      <Fields fields={d.fields} />
      {editing ? null : <SuggestedTags file={row.file} />}
      {d.text === "" ? null : <span class="descriptions__made">{madeBy(d)}</span>}
      {editing ? null : <Actions file={row.file} description={d} />}
      {d.edited && d.earlier.text !== "" ? <Earlier earlier={d.earlier} /> : null}
    </>
  );
}

/** The whole text, the words searched and the suggested tags' phrases marked; or why there is none. */
function Written({ row, description: d }: DescribedProps): JSX.Element {
  if (d.text === "") return <NoText row={row} />;
  return (
    <Prose variant="reading">
      <Marked text={d.text} marks={[...marksIn(row, d.text), ...tagMarks(row.file)]} />
    </Prose>
  );
}

export interface FieldsProps {
  fields: api.Description["fields"];
}

/** What the model wrote in fields: the subject, the setting, the style; nothing without any. */
function Fields({ fields }: FieldsProps): JSX.Element | null {
  if (fields.length === 0) return null;
  return <PropertyList items={fields.map((f) => ({ label: fieldLabel(f.name), value: f.value }))} />;
}

export interface EarlierProps {
  earlier: api.EarlierDescription;
}

/** The model's description under your words, folded. */
function Earlier({ earlier }: EarlierProps): JSX.Element {
  return (
    <Disclosure
      level={3}
      look="panel"
      title={t("descriptions.earlier")}
      count={formatNumber(1)}
      defaultOpen={false}
      summary={earlier.text}
    >
      <span>{earlier.text}</span>
      <Fields fields={earlier.fields} />
      <span class="descriptions__made">{madeBy(earlier)}</span>
    </Disclosure>
  );
}

export interface OfFileProps {
  file: number;
  description: api.Description;
}

type MoreChoice = "copy" | "search" | "remove";

/** The menu at the end of the name: Copy and Search with the description; Remove your words when edited. */
function More({ file, description: d }: OfFileProps): JSX.Element | null {
  if (d.text === "") return null;
  const items: MenuEntry<MoreChoice>[] = [
    { value: "copy", label: t("description.menu.copy") },
    { value: "search", label: t("description.menu.search") },
    ...(d.edited ? ["-" as const, { value: "remove" as const, label: t("descriptions.removeYours") }] : []),
  ];
  const onSelect = (c: MoreChoice): void => {
    if (c === "copy") void describing.copy(d.text);
    else if (c === "search") rd.leave(() => void searchWith(file, d.text));
    else rd.leave(() => void rd.removeEdit());
  };
  return (
    <MenuButton<MoreChoice>
      variant="plain"
      size="sm"
      iconOnly
      icon="chevron-down"
      align="end"
      aria-label={t("description.menu.label")}
      items={items}
      onSelect={onSelect}
    />
  );
}

/** Edit, Open in the viewer, and Describe again; a picture without a description has its button in the text's place. */
function Actions({ file, description: d }: OfFileProps): JSX.Element {
  return (
    <div class="descriptions__actions">
      <Button
        size="sm"
        variant="primary"
        title={titleWith(t("descriptions.edit"), "descriptionsReading", "rename")}
        onClick={rd.startEdit}
      >
        {t("descriptions.edit")}
      </Button>
      <Button
        size="sm"
        title={titleWith(t("descriptions.keys.open"), "descriptionsReading", "open")}
        onClick={() => lookInDescriptions(file)}
      >
        {t("descriptions.keys.open")}
      </Button>
      {describing.inUse() && d.text !== "" ? (
        <Button size="sm" variant="plain" onClick={() => dv.describeAgain([file])}>
          {t("description.menu.again")}
        </Button>
      ) : null}
    </div>
  );
}

/** The field that edits the text, the keys in it, and what can be done with it. */
function EditText(): JSX.Element {
  const box = useRef<HTMLDivElement>(null);
  useEffect(() => void takeFocus(box.current?.querySelector("textarea")), [dv.cursor.value]);
  return (
    <div class="descriptions__edit" ref={box}>
      <Field
        multiline
        rows={EDIT_LINES}
        label={t("descriptions.edit.label")}
        hint={t("descriptions.edit.hint")}
        value={rd.editing.value ?? ""}
        onChange={(text) => (rd.editing.value = text)}
      />
      <EditActions blank={(rd.editing.value ?? "").trim() === ""} />
    </div>
  );
}

export interface EditActionsProps {
  /** The field holds no words: nothing to save. */
  blank: boolean;
}

/** Save and go on, Save, Cancel. */
function EditActions({ blank }: EditActionsProps): JSX.Element {
  const saveNext = t("descriptions.keys.saveNext");
  return (
    <div class="descriptions__actions">
      <Button
        size="sm"
        variant="primary"
        disabled={blank}
        title={titleWith(saveNext, "descriptionsReading", "saveNext")}
        onClick={() => void rd.saveNext()}
      >
        {saveNext}
      </Button>
      <Button size="sm" disabled={blank} onClick={() => void rd.saveEdit()}>
        {t("descriptions.edit.save")}
      </Button>
      <Button size="sm" variant="plain" onClick={rd.cancelEdit}>
        {t("descriptions.edit.cancel")}
      </Button>
    </div>
  );
}
