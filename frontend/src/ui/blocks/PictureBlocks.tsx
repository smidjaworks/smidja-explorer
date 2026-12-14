// The picture blocks (components §10): image, a picture the tool made with
// places on it to press, and chart, numbers drawn by the system's Chart.

import type { JSX } from "preact";
import { useState } from "preact/hooks";
import { formatDate, formatNumber, t } from "../../i18n";
import { Chart, type ChartCell, type ChartFocus, type ChartSeries } from "../Chart";
import { ImageMap, type ImageMapHotspot } from "../ImageMap";
import { Lightbox } from "../Lightbox";
import type { BlockEnv, BlockProps } from "./env";
import { pressKey } from "./host";
import { sendAction } from "./parts/ActionButton";
import type { ChartBlock, ImageBlock } from "./types";

/** Where the picture comes from: the app's route, as Go names it; a view drawn straight from its JSON carries its bytes. */
const srcOf = (block: ImageBlock): string => block.src ?? `data:${block.mime};base64,${block.data ?? ""}`;

/** A file's thumbnail as the tooltip's preview: a CSS background that fills it. */
const previewOf = (src: string): string => `center / cover no-repeat url(${JSON.stringify(src)})`;

/** The block's hotspots as ImageMap takes them, one naming a file with its thumbnail. */
function hotspotsOf(block: ImageBlock, env: BlockEnv): ImageMapHotspot[] {
  return (block.hotspots ?? []).map((h) => {
    const src = h.ref === undefined ? undefined : env.file(h.ref)?.src;
    return { shape: h.shape, coords: h.coords, label: h.label, ...(src ? { preview: previewOf(src) } : {}) };
  });
}

/** A coordinate in the picture's pixels, to a tenth. */
const tenth = (n: number): number => Math.round(n * 10) / 10;

export interface ImageWholeProps {
  block: ImageBlock;
  onClose: () => void;
}

/** With zoom, the picture whole over the window: fitted or at 100%, in the viewer's words. */
function ImageWhole({ block, onClose }: ImageWholeProps): JSX.Element {
  return (
    <Lightbox
      src={srcOf(block)}
      alt={block.alt}
      width={block.width}
      height={block.height}
      {...(block.caption ? { caption: block.caption } : {})}
      fitLabel={t("viewer.zoom.fit")}
      actualLabel={t("viewer.zoom.full")}
      sizeLabel={t("viewer.zoom.label")}
      closeLabel={t("ext.image.close")}
      onClose={onClose}
    />
  );
}

/**
 * A picture the tool made, scaled to its place: a hotspot sends its action with {"spot"}, or opens the file it names;
 * with clickable, a press outside the hotspots sends that action with the point in the picture's own pixels. With
 * zoom, a button at its top right opens it whole (a Lightbox), and so does a press on it when it is not clickable.
 */
export function ImageBlockView({ block, env }: BlockProps<ImageBlock>): JSX.Element {
  const [whole, setWhole] = useState(false);
  const clickable = block.clickable;
  const onPoint = (e: MouseEvent): void => {
    const stage = e.currentTarget instanceof Element ? e.currentTarget.querySelector(".ap-imap__stage") : null;
    const box = stage?.getBoundingClientRect();
    if (!clickable || !box || box.width <= 0 || box.height <= 0 || env.busy.has(pressKey(clickable))) return;
    const x = ((e.clientX - box.left) / box.width) * block.width;
    const y = ((e.clientY - box.top) / box.height) * block.height;
    if (x < 0 || y < 0 || x > block.width || y > block.height) return; // on the caption
    env.press({ action: clickable, values: {}, key: pressKey(clickable), point: { x: tenth(x), y: tenth(y) } });
  };
  return (
    <>
      {whole ? <ImageWhole block={block} onClose={() => setWhole(false)} /> : null}
      <ImageInPlace block={block} env={env} onPoint={clickable ? onPoint : undefined} onZoom={() => setWhole(true)} />
    </>
  );
}

export interface ImageInPlaceProps extends BlockProps<ImageBlock> {
  /** With clickable, a press on the picture: the point is sent. */
  onPoint: ((e: MouseEvent) => void) | undefined;
  onZoom: () => void;
}

/** The picture in its place, an ImageMap; with zoom its button opens it whole, and a press on it too unless it is clickable. */
function ImageInPlace({ block, env, onPoint, onZoom }: ImageInPlaceProps): JSX.Element {
  const spots = block.hotspots ?? [];
  const onHotspot = (i: number): void => {
    const h = spots[i];
    if (h?.action) sendAction(env, h.action, { spot: h.spot ?? i }, `spot${i}`);
    else if (h?.ref !== undefined) env.openFile(h.ref);
  };
  return (
    <div class="xb-view" {...(onPoint ? { onClick: onPoint } : {})}>
      <ImageMap
        src={srcOf(block)}
        alt={block.alt}
        width={block.width}
        height={block.height}
        hotspots={hotspotsOf(block, env)}
        onHotspot={onHotspot}
        {...(block.caption ? { caption: block.caption } : {})}
        {...(block.zoom === true ? { zoomLabel: t("ext.image.zoom"), onZoom, zoomOnPicture: !onPoint } : {})}
      />
    </div>
  );
}

type AxisType = NonNullable<NonNullable<ChartBlock["x"]>["type"]>;

/** How an axis writes its values: a time as a date (Unix milliseconds), a number in the owner's language, a category as it is. */
function writer(type: AxisType): (v: string | number) => string {
  return (v) => {
    if (typeof v !== "number") return v;
    return type === "time" ? formatDate(v) : type === "number" ? formatNumber(v) : String(v);
  };
}

/** A heatmap's cells from the block's series: a series is a row, its points the row's cells by x, written as its axis writes. */
function cellsOf(
  block: ChartBlock,
  writeX: (v: string | number) => string,
): { cells: ChartCell[]; from: ChartFocus[] } {
  const cells: ChartCell[] = [];
  const from: ChartFocus[] = [];
  block.series.forEach((s, series) =>
    s.points.forEach((pt, point) => {
      cells.push({ x: writeX(pt.x), y: s.name, v: pt.y });
      from.push({ series, point });
    }),
  );
  return { cells, from };
}

/** The words of a Chart: its button and its table's columns. */
const chartWords = (): {
  tableLabel: string;
  labels: { series: string; row: string; value: string; x: string; y: string };
} => ({
  tableLabel: t("ext.chart.table"),
  labels: {
    series: t("ext.chart.series"),
    row: t("ext.chart.row"),
    value: t("ext.chart.value"),
    x: t("ext.chart.x"),
    y: t("ext.chart.value"),
  },
});

/** The chart's title and its axes' labels, each only when the block gives one. */
const chartTitles = (block: ChartBlock): { title?: string; xLabel?: string; yLabel?: string } => ({
  ...(block.title ? { title: block.title } : {}),
  ...(block.x?.label ? { xLabel: block.x.label } : {}),
  ...(block.y?.label ? { yLabel: block.y.label } : {}),
});

/**
 * Numbers drawn by the system's Chart in its own colours: a point with an action sends it with {"series", "x", "y"},
 * one naming a file opens it; every point is read as "<series>, <x>: <y>", and Show as table gives the same numbers.
 */
export function ChartBlockView({ block, env }: BlockProps<ChartBlock>): JSX.Element {
  const heat = block.kind === "heatmap";
  const series: readonly ChartSeries[] = block.series;
  const writeX = writer(block.x?.type ?? (block.kind === "bar" ? "category" : "number"));
  const { cells, from } = heat ? cellsOf(block, writeX) : { cells: [], from: [] };
  const onPoint = (at: ChartFocus): void => {
    const { series: si, point: pi } = heat ? (from[at.point] ?? at) : at;
    const s = block.series[si];
    const pt = s?.points[pi];
    if (!s || !pt) return;
    if (pt.action) sendAction(env, pt.action, { series: s.name, x: pt.x, y: pt.y }, `${si}-${pi}`);
    else if (pt.ref !== undefined) env.openFile(pt.ref);
  };
  const pressable = block.series.some((s) => s.points.some((pt) => pt.action !== undefined || pt.ref !== undefined));
  return (
    <Chart
      kind={block.kind}
      {...(heat ? { cells } : { series })}
      {...chartTitles(block)}
      stacked={block.stacked === true}
      formatX={heat ? String : writeX}
      formatY={writer(block.y?.type === "time" ? "time" : "number")}
      pointName={(name, x, y) => t("ext.chart.point", { series: name, x, y })}
      {...(pressable ? { onPoint } : {})}
      {...chartWords()}
      aria-label={block.title ?? env.heading ?? t("ext.chart.label")}
    />
  );
}
