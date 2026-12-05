// The side of the Descriptions tab (board 96): the chosen picture's whole
// description, board 83's part beside the list: the picture, its name and
// folder, the text with the words searched marked, the fields, the
// made-by line, and Open, Edit and Describe again. Edit turns the text
// into a field with Save and Cancel; your words then stand in place of the
// model's, which is kept under Earlier. And the bar under the list while
// several rows are picked, and the question before describing again over
// your words.

import type { JSX } from "preact";
import * as api from "../api";
import * as describing from "../describing";
import * as dv from "../descriptionsview";
import * as dt from "../descriptiontags";
import { t } from "../i18n";
import { pictureProps } from "../picture";
import { lookInDescriptions } from "../looks";
import { openGroupView } from "../tabs";
import {
  Button,
  Dialog,
  Disclosure,
  Field,
  GridTile,
  Heading,
  Marked,
  MenuButton,
  PropertyList,
  SelectionBar,
  Status,
  type MarkRange,
  type MenuEntry,
} from "../ui";
import { fieldLabel, madeBy } from "./descriptionText";
import { SuggestedTags } from "./DescriptionTags";

const SIDE_PICTURE = 200; // the height of the side's picture

/** The words of the text the row's excerpt marked, by UTF-16 offsets in the whole text. */
function marksIn(row: api.DescriptionRow | undefined, text: string): MarkRange[] {
  if (!row || row.marks.length === 0) return [];
  const at = text.replace(/[\n\r\t]/g, " ").indexOf(row.text);
  return at < 0 ? [] : row.marks.map((m) => ({ start: m.start + at, end: m.end + at }));
}

/** The words of the description shown that are the phrases of the tags it suggests (board 111). */
function tagMarks(file: number): MarkRange[] {
  const now = dt.suggested.value;
  return now?.file === file ? [...now.tags.marks] : [];
}

/** The chosen picture's whole description, or nothing while none is chosen. */
export function DescriptionSide(): JSX.Element | null {
  const now = dv.side.value;
  const row = dv.chosenRow();
  if (!now || !row || row.file !== now.file) return null;
  const picture = dv.pictures.value.get(now.file);
  return (
    <aside class="descriptions__side" aria-label={t("descriptions.side")}>
      <GridTile height={SIDE_PICTURE} title={row.name} alt={row.name} {...pictureProps(picture, true)} />
      <Heading title={row.name} meta={row.dirPath} />
      <SideBody file={now.file} row={row} description={now.description} />
    </aside>
  );
}

export interface SideBodyProps {
  file: number;
  row: api.DescriptionRow;
  description: api.Description;
}

/** The description, or the field that edits it. */
function SideBody({ file, row, description: d }: SideBodyProps): JSX.Element {
  if (dv.editing.value !== null) return <SideEdit />;
  return (
    <>
      <Heading level={3} title={t("viewer.description")} {...menuOf(file, d)} />
      {d.text !== "" ? <Written row={row} description={d} /> : <NotWritten row={row} />}
      <SuggestedTags file={file} />
      <SideActions file={file} description={d} />
      {d.edited && d.earlier.text !== "" ? <Earlier earlier={d.earlier} /> : null}
    </>
  );
}

export interface WrittenProps {
  row: api.DescriptionRow;
  description: api.Description;
}

/** The text, the fields, who wrote it: "Edited by you · date" for your words. */
function Written({ row, description: d }: WrittenProps): JSX.Element {
  const fields = d.fields.map((f) => ({ label: fieldLabel(f.name), value: f.value }));
  return (
    <>
      <span>
        <Marked text={d.text} marks={[...marksIn(row, d.text), ...tagMarks(row.file)]} />
      </span>
      {fields.length > 0 ? <PropertyList items={fields} /> : null}
      <span class="descriptions__made">{madeBy(d)}</span>
    </>
  );
}

export interface NotWrittenProps {
  row: api.DescriptionRow;
}

/** No description: could not be described, with why; or not described yet. */
function NotWritten({ row }: NotWrittenProps): JSX.Element {
  if (row.state === "failed") {
    return (
      <Status tone="danger" icon="alert" detail={row.reason}>
        {t("description.state.failed")}
      </Status>
    );
  }
  return <Status tone="idle">{t("description.state.none")}</Status>;
}

export interface EarlierProps {
  earlier: api.EarlierDescription;
}

/** The model's description under your words, folded. */
function Earlier({ earlier }: EarlierProps): JSX.Element {
  const fields = earlier.fields.map((f) => ({ label: fieldLabel(f.name), value: f.value }));
  return (
    <Disclosure level={3} title={t("descriptions.earlier")} defaultOpen={false} summary={earlier.text}>
      <span>{earlier.text}</span>
      {fields.length > 0 ? <PropertyList items={fields} /> : null}
      <span class="descriptions__made">{madeBy(earlier)}</span>
    </Disclosure>
  );
}

type SideChoice = "copy" | "search" | "remove";

/** The menu at the end of the side's heading: Copy and Search with the description; Remove your words when edited. */
function menuOf(file: number, d: api.Description): { end?: JSX.Element } {
  if (d.text === "") return {};
  const items: MenuEntry<SideChoice>[] = [
    { value: "copy", label: t("description.menu.copy") },
    { value: "search", label: t("description.menu.search") },
    ...(d.edited ? ["-" as const, { value: "remove" as const, label: t("descriptions.removeYours") }] : []),
  ];
  const onSelect = (c: SideChoice): void => {
    if (c === "copy") void describing.copy(d.text);
    else if (c === "search") void describing.searchWith(file, d.text);
    else void dv.removeEdit();
  };
  return {
    end: (
      <MenuButton<SideChoice>
        variant="plain"
        size="xs"
        iconOnly
        icon="chevron-down"
        aria-label={t("description.menu.label")}
        items={items}
        onSelect={onSelect}
      />
    ),
  };
}

export interface SideActionsProps {
  file: number;
  description: api.Description;
}

/** Open, Edit, and Describe again (Describe while there is none). */
function SideActions({ file, description: d }: SideActionsProps): JSX.Element {
  const again = d.text === "" ? t("descriptions.describe") : t("description.menu.again");
  return (
    <div class="descriptions__actions">
      <Button size="sm" variant="primary" onClick={() => lookInDescriptions(file)}>
        {t("descriptions.open")}
      </Button>
      <Button size="sm" onClick={dv.startEdit}>
        {t("descriptions.edit")}
      </Button>
      {describing.inUse() ? (
        <Button size="sm" variant="plain" onClick={() => dv.describeAgain([file])}>
          {again}
        </Button>
      ) : null}
    </div>
  );
}

/** The field that edits the description, with Save and Cancel. */
function SideEdit(): JSX.Element {
  const text = dv.editing.value ?? "";
  return (
    <>
      <Field
        multiline
        label={t("descriptions.edit.label")}
        hint={t("descriptions.edit.hint")}
        value={text}
        onChange={(v) => (dv.editing.value = v)}
      />
      <div class="descriptions__actions">
        <Button size="sm" variant="primary" disabled={text.trim() === ""} onClick={() => void dv.saveEdit()}>
          {t("descriptions.edit.save")}
        </Button>
        <Button size="sm" onClick={dv.cancelEdit}>
          {t("descriptions.edit.cancel")}
        </Button>
      </div>
    </>
  );
}

/** Opens the picked pictures in a browser tab, as a search's results. */
async function openPicked(files: readonly number[]): Promise<void> {
  openGroupView(await api.rows([...files]), {
    title: t("descriptions.picked.title", { count: files.length }),
    body: t("descriptions.picked.body"),
  });
}

/** The bar under the list while several rows are picked: Open as a tab, Describe again, Copy the descriptions. */
export function PickedBar(): JSX.Element | null {
  const count = dv.picked.value.size;
  if (count < 2) return null;
  const files = [...dv.picked.value];
  return (
    <SelectionBar
      moreLabel={t("selection.more")}
      summary={t("descriptions.picked", { count, total: dv.total.value ?? count })}
      aria-label={t("descriptions.picked.label")}
    >
      <Button size="sm" onClick={() => void openPicked(files)}>
        {t("descriptions.picked.open")}
      </Button>
      {describing.inUse() ? (
        <Button size="sm" onClick={() => dv.describeAgain(files)}>
          {t("description.menu.again")}
        </Button>
      ) : null}
      <Button size="sm" onClick={() => void dv.copyPicked()}>
        {t("descriptions.picked.copy")}
      </Button>
      <Button size="sm" variant="primary" onClick={() => (dv.picked.value = new Set())}>
        {t("selection.clear")}
      </Button>
    </SelectionBar>
  );
}

/** "Describe again over your words?" (board 96): the model's new one goes under Earlier; yours stays. */
export function AgainOverYours(): JSX.Element | null {
  const files = dv.againOverYours.value;
  if (!files) return null;
  return (
    <Dialog
      title={t("descriptions.again.title")}
      confirm={t("description.menu.again")}
      cancel={t("descriptions.again.cancel")}
      onConfirm={dv.againAnyway}
      onCancel={dv.keepYours}
    >
      {files.length === 1 ? t("descriptions.again.one") : t("descriptions.again.many", { count: files.length })}
    </Dialog>
  );
}
