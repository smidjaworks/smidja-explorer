// The Descriptions tab (board 96): every described picture, read and
// searched. The top has the count, the search, Words or Meaning, the order
// and the four filters; under it a virtual Table of the pictures with
// their descriptions on one line, the words searched marked, and the
// chosen one's whole description at the side. Ctrl and Shift pick several
// rows; the bar under the list then offers Open as a tab, Describe again
// and Copy the descriptions. Enter or a double click opens the picture in
// the viewer, F2 edits its description, Ctrl K finds.

import type { JSX } from "preact";
import type { DescriptionRow, FileRow } from "../api";
import { handle, run, type CommandId } from "../commands";
import * as describing from "../describing";
import * as dv from "../descriptionsview";
import { formatPercent, formatShortDateTime, t, textFor } from "../i18n";
import { hintPartsOf } from "../commandtext";
import { commandFor } from "../keymap";
import { nameOf } from "../modelnames";
import { pictureProps } from "../picture";
import { lookInDescriptions } from "../looks";
import { closeDescriptions, descriptionsShown } from "../tabs";
import {
  GridTile,
  KeyHints as Hints,
  Marked,
  Status,
  Table,
  type ListCell,
  type TableColumn,
  type TableRow,
} from "../ui";
import { DescriptionsEmpty, DescriptionsTop } from "./DescriptionsTop";
import { DescriptionSide, PickedBar, AgainOverYours } from "./DescriptionSide";
import { Problem } from "./Problem";
import { NeedsModel, ToolFailed, ToolTab } from "./ToolTab";
import { toolKeys, unpickOrClose } from "./takesKeys";
import { LikeTags } from "./DescriptionTags";

type Column = "pic" | "name" | "desc" | "folder" | "model" | "made" | "score";

/** The picture, the name, the description, the folder, the model and when, as board 96 draws them; the estimate with Meaning. */
function columns(meaning: boolean): TableColumn<Column>[] {
  const cols: TableColumn<Column>[] = [
    { key: "pic", label: "", width: "40px" },
    { key: "name", label: t("descriptions.col.name"), width: "minmax(0, 1fr)" },
    { key: "desc", label: t("descriptions.col.description"), width: "minmax(0, 2.6fr)" },
    { key: "folder", label: t("descriptions.col.folder"), width: "minmax(0, 0.9fr)" },
    { key: "model", label: t("descriptions.col.model"), width: "var(--column-word)" },
    { key: "made", label: t("descriptions.col.made"), width: "var(--column-word)", align: "end", mono: true },
  ];
  if (meaning)
    cols.push({
      key: "score",
      label: t("descriptions.col.score"),
      width: "var(--column-short)",
      align: "end",
      mono: true,
    });
  return cols;
}
const PICTURE = 24; // the height of a row's picture (board 96)

/** Opens the chosen picture in the look-only viewer over the tab (board 57). */
function openChosen(): void {
  const row = dv.chosenRow();
  if (row) lookInDescriptions(row.file);
}

/** What each key of the tab does: F2 edits the chosen description. */
handle("descriptions", {
  find: () => dv.findFocus.value++,
  previous: () => dv.choose(dv.cursor.value - 1),
  next: () => dv.choose(dv.cursor.value + 1),
  open: openChosen,
  openTab: openChosen,
  rename: dv.startEdit,
});

/** A key of the tab: the same keys as the Batches tab's (board 52). */
const onKey = toolKeys({
  close: unpickOrClose(dv.unpick, closeDescriptions),
  inField: (event) => commandFor("descriptions", event) === "find",
  act: (event) => {
    const command = commandFor("descriptions", event);
    if (command === undefined) return;
    event.preventDefault();
    run("descriptions", command);
  },
});

/** The Descriptions tab over the browser while it is shown, or nothing. */
export function Descriptions(): JSX.Element | null {
  return descriptionsShown() ? <OpenDescriptions /> : null;
}

/** The open tab: what it needs first without a description model, else the top, the list and the side. */
function OpenDescriptions(): JSX.Element {
  return (
    <ToolTab name="descriptions" onKey={onKey}>
      <Problem />
      <LoadFailed />
      <DescriptionsTop />
      {describing.inUse() || (dv.counts.value?.described ?? 0) > 0 ? <DescriptionsMain /> : <NeedsDescriber />}
      <AgainOverYours />
    </ToolTab>
  );
}

/** No description model in use and nothing described (board 96): download one in Models. */
function NeedsDescriber(): JSX.Element {
  return (
    <NeedsModel title={t("descriptions.needs.title")} cardTitle={t("descriptions.needs.card")}>
      {t("descriptions.needs.body")}
    </NeedsModel>
  );
}

/** A read of the list that failed, with Try again (board 75). */
function LoadFailed(): JSX.Element | null {
  const failed = dv.loadFailed.error.value;
  if (!failed) return null;
  return <ToolFailed title={t("descriptions.failed")} error={failed} onRetry={() => void dv.load()} />;
}

/** The list and the side, or what stands in for them. */
function DescriptionsMain(): JSX.Element {
  return (
    <section class="panel descriptions__panel" aria-label={t("descriptions.list")}>
      <div class="descriptions__body">
        <div class="descriptions__list">
          <LikeTags />
          <DescriptionsBody />
          <PickedBar />
        </div>
        <DescriptionSide />
      </div>
      <KeyHints />
    </section>
  );
}

/** The list, or reading, nothing described yet, nothing matching. */
function DescriptionsBody(): JSX.Element | null {
  const total = dv.total.value;
  if (total === null) return dv.loadFailed.error.value ? null : <Status>{t("descriptions.reading")}</Status>;
  if (total === 0) return <DescriptionsEmpty none={(dv.counts.value?.described ?? 0) === 0} />;
  return <DescriptionTable total={total} />;
}

/** The description cell: the reason a picture could not be described, in danger; the text with the words searched marked. */
function descCell(row: DescriptionRow): ListCell {
  if (row.state === "failed")
    return { text: textFor(`description.failed.${row.reason}`) ?? t("description.failed.other") };
  if (row.state === "none") return { text: t("descriptions.noneRow") };
  const text = `${row.cutStart ? "… " : ""}${row.text}${row.cutEnd ? " …" : ""}`;
  const shift = row.cutStart ? 2 : 0;
  const marks = row.marks.map((m) => ({ start: m.start + shift, end: m.end + shift }));
  return { text: <Marked text={text} marks={marks} /> };
}

/** Who wrote it: you, the model in use, or "Earlier: …". */
function modelOf(row: DescriptionRow): string {
  if (row.edited) return t("descriptions.byYou");
  if (row.model === "") return "";
  return row.current ? nameOf(row.model) : t("descriptions.earlierModel", { name: nameOf(row.model) });
}

/** The cells of a row. */
function cellsOf(row: DescriptionRow, picture: FileRow | undefined, meaning: boolean): TableRow["cells"] {
  const cells: TableRow["cells"] = [
    { text: <RowPicture row={picture} /> },
    row.name,
    descCell(row),
    row.dirPath,
    modelOf(row),
    row.madeMs > 0 ? formatShortDateTime(row.madeMs) : "",
  ];
  return meaning ? [...cells, formatPercent(row.score)] : cells;
}

/** One row, empty until its page is read; an earlier model's muted, one that failed in danger. */
function drawRow(place: number, row: DescriptionRow | undefined, meaning: boolean): TableRow {
  if (!row) return { key: place, cells: columns(meaning).map(() => "") };
  const picked = dv.picked.value.has(row.file);
  return {
    key: place,
    cells: cellsOf(row, dv.pictures.value.get(row.file), meaning),
    ...(picked ? { selected: true } : {}),
    ...(row.state === "earlier" ? { muted: true } : {}),
    ...(row.state === "failed" ? { tone: "danger" as const } : {}),
  };
}

export interface DescriptionTableProps {
  total: number;
}

/** The table, a screen of rows at a time; a new query starts it again at the top. */
function DescriptionTable({ total }: DescriptionTableProps): JSX.Element {
  const places = Array.from({ length: total }, (_, i) => i);
  const meaning = dv.query.value.by === "meaning" && dv.query.value.text.trim() !== "";
  const rows = dv.rows.value;
  return (
    <Table
      key={JSON.stringify(dv.query.value)}
      aria-label={t("descriptions.list")}
      virtual
      columns={columns(meaning)}
      rows={places}
      draw={(place) => drawRow(place, rows.get(place), meaning)}
      chosen={dv.cursor.value}
      onChoose={(place, extend) => (extend ? dv.flip(place) : dv.choose(place))}
      onPick={dv.pickPlaces}
      onOpen={(place) => {
        const row = rows.get(place);
        if (row) lookInDescriptions(row.file);
      }}
      onRange={(first, last) => dv.want(first, last)}
    />
  );
}

export interface RowPictureProps {
  row: FileRow | undefined;
}

/** A row's picture, 24 pixels tall, loading until it is read. */
function RowPicture({ row }: RowPictureProps): JSX.Element {
  return (
    <GridTile
      height={PICTURE}
      state={row ? "default" : "loading"}
      title={row?.name ?? ""}
      alt={row?.name ?? ""}
      {...pictureProps(row)}
    />
  );
}

/** The key of a command of the tab, as the strip draws it. */
const key = (id: CommandId<"descriptions">): string[] => hintPartsOf("descriptions", id);

/** What the keys do, under the list, from the bindings of the tab's commands. */
function KeyHints(): JSX.Element {
  const items = [
    { keys: [...key("previous"), ...key("next")], text: t("descriptions.keys.choose") },
    { keys: key("open"), text: t("descriptions.keys.open") },
    { keys: key("rename"), text: t("descriptions.keys.edit") },
    { keys: key("find"), text: t("descriptions.keys.find") },
  ];
  return <Hints items={items} aria-label={t("descriptions.keys.label")} />;
}
