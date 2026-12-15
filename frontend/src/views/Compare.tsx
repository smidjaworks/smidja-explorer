// Compare (design board 220): over the browser in its tab, the bar (back,
// the title, Fit, Fill and 100%, zoom out and in, Zoom and move together,
// Grey, Open in the viewer, More), the two to four panes side by side,
// four across from the wide breakpoint and two by two below it, and the
// facts table with the facts that differ first, in bold. It takes the keys
// while open, but not from the viewer over it. The only markup written
// here is layout.

import type { JSX } from "preact";
import type { FileRow } from "../api";
import { run } from "../commands";
import { titleWith } from "../commandtext";
import * as cmp from "../compare";
import { factRows, type Compared, type FactRow } from "../comparefacts";
import { commandFor, isTyping } from "../keymap";
import { formatNumber, t } from "../i18n";
import { loadedSize } from "../standin";
import * as s from "../state";
import {
  Button,
  Heading,
  MenuButton,
  SegmentedControl,
  Switch,
  Table,
  type SegmentOption,
  type TableColumn,
  type TableRow,
} from "../ui";
import { cx } from "../ui/cx";
import * as v from "../viewer";
import type { ZoomMode } from "../zoom";
import { ComparePane } from "./ComparePane";
import { questionOpen, useTakesKeys } from "./takesKeys";

/** Enter and Space on a button press the button; they are not Compare's. */
const pressesButton = (event: KeyboardEvent): boolean =>
  (event.key === "Enter" || event.key === " ") && event.target instanceof HTMLButtonElement;

/** A key of Compare runs its command, unless the viewer lies over it, a question is open or the key goes into a text. */
function onKey(event: KeyboardEvent): void {
  if (event.defaultPrevented || v.isOpen() || questionOpen() || pressesButton(event) || isTyping(event.target)) return;
  const command = commandFor("compare", event);
  if (command === undefined) return;
  event.preventDefault();
  run("compare", command);
}

/** Compare over the browser, or nothing while it is closed. */
export function Compare(): JSX.Element | null {
  const files = cmp.files.value;
  return files.length === 0 ? null : <OpenCompare files={files} />;
}

export interface OpenCompareProps {
  files: readonly number[];
}

/** The open comparison: it takes the keys and gives them back after. */
function OpenCompare({ files }: OpenCompareProps): JSX.Element {
  const root = useTakesKeys(onKey, undefined, true);
  return (
    <div class="viewer compare" ref={root} tabIndex={-1} aria-label={t("comparePicked.title", { count: files.length })}>
      <CompareBar count={files.length} />
      <div class={cx("compare__panes", `compare__panes--${files.length}`)}>
        {files.map((id, i) => (
          <ComparePane key={id} id={id} index={i} />
        ))}
      </div>
      <Facts files={files} />
    </div>
  );
}

const zoomOptions = (): SegmentOption<ZoomMode>[] => [
  { value: "fit", label: t("viewer.zoom.fit"), title: titleWith(t("viewer.zoom.fit"), "compare", "fit") },
  { value: "fill", label: t("viewer.zoom.fill"), title: titleWith(t("viewer.zoom.fill"), "compare", "fill") },
  { value: "full", label: t("viewer.zoom.full"), title: titleWith(t("viewer.zoom.full"), "compare", "full") },
];

/** The mode of the active pane's zoom. */
function activeMode(): ZoomMode {
  const id = cmp.activeFile();
  return id === undefined ? "fit" : cmp.zoomAt(id).mode.value;
}

export interface CompareBarProps {
  count: number;
}

type More = "reveal" | "similar" | "takeOut";

/** The More menu on the active file: Show in Explorer, Find similar, Take out. */
function onMore(choice: More): void {
  if (choice === "reveal") cmp.reveal();
  else if (choice === "similar") cmp.findSimilar();
  else {
    const id = cmp.activeFile();
    if (id !== undefined) cmp.takeOut(id);
  }
}

/** Back, the title, and the tools. */
function CompareBar({ count }: CompareBarProps): JSX.Element {
  const back = s.location.value?.dir.name ?? t("comparePicked.backPlain");
  return (
    <div class="panel viewer__bar">
      <Button
        icon="chevron-left"
        title={titleWith(t("viewer.back", { name: back }), "compare", "back")}
        onClick={cmp.close}
      >
        {back}
      </Button>
      <span class="viewer__name">{t("comparePicked.title", { count })}</span>
      <div class="viewer__tools">
        <ZoomTools />
        <span class="viewer__rule" />
        <Switch
          label={t("comparePicked.together")}
          title={titleWith(t("comparePicked.together"), "compare", "together")}
          checked={cmp.together.value}
          onChange={cmp.setTogether}
        />
        <Switch
          label={t("viewer.grey")}
          title={titleWith(t("viewer.grey"), "compare", "grey")}
          checked={cmp.grey.value}
          onChange={(on) => (cmp.grey.value = on)}
        />
        <span class="viewer__rule" />
        <Button title={titleWith(t("comparePicked.openViewer"), "compare", "open")} onClick={cmp.openInViewer}>
          {t("comparePicked.openViewer")}
        </Button>
        <MoreMenu />
      </div>
    </div>
  );
}

/** Fit, Fill or 100%, and zoom out and in, on the active pane. */
function ZoomTools(): JSX.Element {
  return (
    <div class="viewer__group">
      <SegmentedControl
        aria-label={t("viewer.zoom.label")}
        options={zoomOptions()}
        value={activeMode()}
        onChange={(mode) => mode !== "custom" && cmp.setMode(mode)}
      />
      <Button
        variant="plain"
        icon="zoom-out"
        iconOnly
        aria-label={t("command.viewer.zoomOut")}
        title={titleWith(t("command.viewer.zoomOut"), "compare", "zoomOut")}
        onClick={() => cmp.zoomStep(-1)}
      />
      <Button
        variant="plain"
        icon="zoom-in"
        iconOnly
        aria-label={t("command.viewer.zoomIn")}
        title={titleWith(t("command.viewer.zoomIn"), "compare", "zoomIn")}
        onClick={() => cmp.zoomStep(1)}
      />
    </div>
  );
}

/** More, on the active file. */
function MoreMenu(): JSX.Element {
  return (
    <MenuButton<More>
      label={t("comparePicked.more")}
      variant="plain"
      icon="more"
      items={[
        { value: "reveal", label: t("action.reveal") },
        { value: "similar", label: t("action.findSimilar") },
        { value: "takeOut", label: t("comparePicked.takeOut") },
      ]}
      onSelect={onMore}
    />
  );
}

/** A row's size in pixels, or the picture's as it loaded where the row does not know it yet; a preview's size is not the file's. */
function sizedRow(row: FileRow): FileRow {
  const natural = loadedSize(row, cmp.naturals.value.get(row.id));
  return row.width > 0 || !natural ? row : { ...row, width: natural.width, height: natural.height };
}

/** The files with their rows, those read; with their details once read. */
function comparedOf(files: readonly number[]): Compared[] {
  return files.flatMap((id) => {
    const row = cmp.rowOf(id);
    return row ? [{ row: sizedRow(row), detail: cmp.details.value.get(id) }] : [];
  });
}

/** The fact's name, then each file's value: bold where they differ, the row mute where they do not. */
function factRow(r: FactRow): TableRow {
  return {
    key: r.id,
    muted: !r.differs,
    cells: [
      t(`comparePicked.fact.${r.id}`),
      ...r.values.map((v) => (r.differs ? { text: <strong>{v.text}</strong> } : v.text)),
    ],
  };
}

export interface FactsProps {
  files: readonly number[];
}

/** The facts of the files compared, those that differ first, with Only what differs. */
function Facts({ files }: FactsProps): JSX.Element {
  const compared = comparedOf(files);
  const columns: TableColumn<string>[] = [
    { key: "fact", label: t("comparePicked.fact"), width: "minmax(0, 0.7fr)" },
    ...compared.map((c, i) => ({
      key: `f${i}`,
      label: t("comparePicked.column", { number: formatNumber(i + 1), name: c.row.name }),
      width: "minmax(0, 1fr)",
    })),
  ];
  return (
    <div class="panel compare__facts">
      <Heading
        level={2}
        title={t("comparePicked.facts")}
        end={
          <Switch
            label={t("comparePicked.onlyDiffer")}
            title={titleWith(t("comparePicked.onlyDiffer"), "compare", "differ")}
            checked={cmp.onlyDiffer.value}
            onChange={(on) => (cmp.onlyDiffer.value = on)}
          />
        }
      >
        {t("comparePicked.factsHint")}
      </Heading>
      <Table
        aria-label={t("comparePicked.factsLabel")}
        columns={columns}
        rows={factRows(compared, cmp.onlyDiffer.value)}
        draw={factRow}
        wrap
      />
    </div>
  );
}
