// The Descriptions tab as Lines (board 239): a virtual Table of rows of two
// lines (ListRow lines 2), each the picture small, the name, two lines of
// the description, the folder and when; the model has a column only when the
// list has more than one, how alike a sentence is one while it is searched
// by its meaning.

import type { JSX } from "preact";
import { useLayoutEffect, useMemo, useRef } from "preact/hooks";
import type { DescriptionRow } from "../api";
import { scrolled, topOf } from "../descriptionslook";
import * as rd from "../descriptionsreading";
import * as dv from "../descriptionsview";
import { formatShortDateTime, t } from "../i18n";
import { pictureProps } from "../picture";
import { GridTile, Table, type ListCell, type TableColumn, type TableRow } from "../ui";
import { useListFocus } from "./focusOn";
import {
  byMeaning,
  DescribeButton,
  folderOf,
  hasNone,
  likeness,
  reasonOf,
  RowText,
  writerOf,
  type RowProps,
} from "./DescriptionRowParts";

const PICTURE = 48; // the height of a line's picture: two thumb-xs, as a row of two lines holds it

type Column = "pic" | "name" | "desc" | "folder" | "model" | "made" | "score";

/** The columns that are not always there. */
interface Extra {
  model: boolean;
  score: boolean;
}

/** Whether the pictures were described by more than one: several models, or a model and you. */
function severalWriters(): boolean {
  const c = dv.counts.value;
  return (c?.models.length ?? 0) + ((c?.edited ?? 0) > 0 ? 1 : 0) > 1;
}

/** The columns of the list, as board 239 draws them. */
function columnsOf({ model, score }: Extra): TableColumn<Column>[] {
  const all: (TableColumn<Column> | false)[] = [
    { key: "pic", label: "", width: "var(--column-count)" },
    { key: "name", label: t("descriptions.col.name"), width: "minmax(0, var(--column-sm))" },
    { key: "desc", label: t("descriptions.col.description"), width: "minmax(var(--column-sm), 1fr)" },
    { key: "folder", label: t("descriptions.col.folder"), width: "var(--column-word)" },
    model && { key: "model", label: t("descriptions.col.model"), width: "var(--column-word)" },
    { key: "made", label: t("descriptions.col.made"), width: "var(--column-word)", align: "end", mono: true },
    score && {
      key: "score",
      label: t("descriptions.col.score"),
      width: "var(--column-short)",
      align: "end",
      mono: true,
    },
  ];
  return all.filter((c) => c !== false);
}

/** The description's cell: two lines of the text; or why there is none, with the button that asks for it. */
function TextCell({ row }: RowProps): JSX.Element {
  if (!hasNone(row)) return <RowText row={row} />;
  const why = row.state === "failed" ? reasonOf(row) : t("description.state.none");
  return (
    <div class="descriptions__state">
      <span title={why}>{why}</span>
      <DescribeButton row={row} />
    </div>
  );
}

/** A line's picture, loading until its file is read. */
function LinePicture({ row }: RowProps): JSX.Element {
  const file = dv.pictures.value.get(row.file);
  const state = file ? "default" : "loading";
  return <GridTile height={PICTURE} state={state} title={row.name} alt={row.name} {...pictureProps(file)} />;
}

/** The cells of a row. */
function cellsOf(row: DescriptionRow, { model, score }: Extra): ListCell[] {
  const all: (ListCell | false)[] = [
    { text: <LinePicture row={row} /> },
    { text: <span title={row.name}>{row.name}</span> },
    { text: <TextCell row={row} />, ...(hasNone(row) ? {} : { lines: 2 as const }) },
    { text: <span title={row.dirPath}>{folderOf(row.dirPath)}</span> },
    model && { text: writerOf(row) },
    { text: row.madeMs > 0 ? formatShortDateTime(row.madeMs) : "" },
    score && { text: likeness(row) },
  ];
  return all.filter((c) => c !== false);
}

/** One row as it is drawn; an earlier model's muted, one that failed in danger. */
function drawRow(place: number, row: DescriptionRow, extra: Extra): TableRow {
  return {
    key: place,
    cells: cellsOf(row, extra),
    ...(dv.picked.value.has(row.file) ? { selected: true } : {}),
    ...(row.state === "earlier" ? { muted: true } : {}),
    ...(row.state === "failed" ? { tone: "danger" as const } : {}),
  };
}

/** A row's key: its place. */
const itself = (place: number): number => place;

export interface DescriptionsLinesProps {
  total: number;
}

/** The lines, a screen of them at a time, scrolled to where they were left. */
export function DescriptionsLines({ total }: DescriptionsLinesProps): JSX.Element {
  const box = useRef<HTMLDivElement>(null);
  const focus = useListFocus(box, '.ap-table__body [tabindex="0"]');
  const places = useMemo(() => Array.from({ length: total }, (_, i) => i), [total]);
  const extra: Extra = { model: severalWriters(), score: byMeaning() };
  const columns = columnsOf(extra);
  const blank = columns.map(() => ""); // a row not read yet
  const rows = dv.rows.value;
  const draw = (place: number): TableRow => {
    const row = rows.get(place);
    return row ? drawRow(place, row, extra) : { key: place, cells: blank };
  };
  useLayoutEffect(() => {
    const table = box.current?.querySelector(".ap-table");
    if (table) table.scrollTop = topOf("lines");
  }, []);
  return (
    <div
      class="descriptions__lines"
      ref={box}
      onScrollCapture={(e) => {
        if (e.target instanceof HTMLElement) scrolled("lines", e.target.scrollTop);
      }}
    >
      <Table
        aria-label={t("descriptions.list")}
        virtual
        lines={2}
        columns={columns}
        rows={places}
        draw={draw}
        rowKey={itself}
        chosen={dv.cursor.value}
        onChoose={(place, extend) => (extend ? dv.flip(place) : dv.choose(place))}
        onPick={dv.pickPlaces}
        onOpen={(place) => void rd.openAt(place)}
        onRange={(first, last) => {
          dv.want(first, last);
          focus();
        }}
      />
    </div>
  );
}
