// The zoom and pan of a picture on a stage (board 35, ADR 0042): the mode,
// the scale of a custom zoom, the pan and the size of the stage. Every
// action takes the picture's size as it is drawn (turned); the arithmetic
// is in zoom.ts. The viewer has one (the names exported below); Compare
// has one a pane (board 220), made by zoomOf.

import { batch, signal, type Signal } from "@preact/signals";
import { screenRatio } from "./ui/screenRatio";
import * as z from "./zoom";

/** The display's scaling: CSS pixels to screen pixels; it follows the window to another monitor (board 136). */
export const dpr = (): number => screenRatio.value;

/** One picture's zoom and pan on its stage, and what may be done to them. */
export interface Zoom {
  /** Fit, Fill, 100%, or a scale typed, stepped or wheeled to. */
  mode: Signal<z.ZoomMode>;
  /** The scale of a custom zoom. */
  custom: Signal<number>;
  /** Where the centre of the picture is from the centre of the stage; kept within what the picture allows when read. */
  pan: Signal<z.Point>;
  /** The size of the stage in CSS pixels, once measured. */
  stage: Signal<z.Size>;
  /** The scale the picture is drawn at. */
  scale: (picture: z.Size) => number;
  /** The size of the picture on screen. */
  shown: (picture: z.Size) => z.Size;
  /** True when the picture is larger than the stage: it pans, and the navigator may show. */
  larger: (picture: z.Size) => boolean;
  /** The pan as drawn: within what the picture allows at its scale in this stage. */
  panNow: (picture: z.Size) => z.Point;
  /** Fit, Fill or 100%, centred. */
  setMode: (next: Exclude<z.ZoomMode, "custom">) => void;
  /** Zooms to a scale around a point from the stage's centre; the pixel under it stays. */
  zoomTo: (picture: z.Size, to: number, at?: z.Point, as?: z.ZoomMode) => void;
  /** + : the next step up. */
  zoomIn: (picture: z.Size) => void;
  /** − : the next step down. */
  zoomOut: (picture: z.Size) => void;
  /** Ctrl and the wheel: smoothly, around the pointer. */
  wheel: (picture: z.Size, deltaY: number, at: z.Point) => void;
  /** A typed percentage: applied and true when it is one between 10% and 1600%, false otherwise. */
  typed: (picture: z.Size, text: string) => boolean;
  /** Double-click: from 100% back to Fit; from anything else to 100% at the point clicked. */
  toggleFull: (picture: z.Size, at: z.Point) => void;
  /** A drag or the wheel moved the picture by this much. */
  panBy: (picture: z.Size, by: z.Point) => void;
  /** The navigator: the point of the picture (fractions from its top left) goes to the middle of the stage. */
  centreOn: (picture: z.Size, point: z.Point) => void;
  /** Another file is shown: Fit, Fill and 100% are kept, any other zoom goes back to Fit; centred. */
  nextFile: () => void;
  /** The stage was measured. */
  measuredStage: (size: z.Size) => void;
}

/** A zoom and pan of its own, at Fit and centred. */
export function zoomOf(): Zoom {
  const mode = signal<z.ZoomMode>("fit");
  const custom = signal(1);
  const pan = signal<z.Point>(z.origin);
  const stage = signal<z.Size>({ width: 0, height: 0 });
  const scale = (picture: z.Size): number => z.scaleFor(mode.value, custom.value, picture, stage.value, dpr());
  const shown = (picture: z.Size): z.Size => z.shownSize(picture, scale(picture), dpr());
  const panNow = (picture: z.Size): z.Point => z.clampPan(pan.value, shown(picture), stage.value);
  const zoomTo = (picture: z.Size, to: number, at: z.Point = z.origin, as: z.ZoomMode = "custom"): void => {
    const next = as === "full" ? 1 : z.clampScale(to);
    const moved = z.zoomAround(panNow(picture), scale(picture), next, at);
    batch(() => {
      mode.value = as;
      custom.value = next;
      pan.value = z.clampPan(moved, z.shownSize(picture, next, dpr()), stage.value);
    });
  };
  const setMode = (next: Exclude<z.ZoomMode, "custom">): void =>
    batch(() => {
      mode.value = next;
      pan.value = z.origin;
    });
  return {
    mode,
    custom,
    pan,
    stage,
    scale,
    shown,
    larger: (picture) => z.isLarger(shown(picture), stage.value),
    panNow,
    setMode,
    zoomTo,
    zoomIn: (picture) => zoomTo(picture, z.stepUp(scale(picture))),
    zoomOut: (picture) => zoomTo(picture, z.stepDown(scale(picture))),
    wheel: (picture, deltaY, at) => zoomTo(picture, z.wheelScale(scale(picture), deltaY), at),
    typed: (picture, text) => {
      const next = z.parsePercent(text);
      if (next !== undefined) zoomTo(picture, next);
      return next !== undefined;
    },
    toggleFull: (picture, at) => (mode.value === "full" ? setMode("fit") : zoomTo(picture, 1, at, "full")),
    panBy: (picture, by) => {
      const now = panNow(picture);
      pan.value = z.clampPan({ x: now.x + by.x, y: now.y + by.y }, shown(picture), stage.value);
    },
    centreOn: (picture, point) => void (pan.value = z.panTo(point, shown(picture), stage.value)),
    nextFile: () =>
      batch(() => {
        if (mode.value === "custom") mode.value = "fit";
        pan.value = z.origin;
      }),
    measuredStage: (size) => {
      if (size.width !== stage.value.width || size.height !== stage.value.height) stage.value = size;
    },
  };
}

/** The viewer's zoom and pan. */
export const viewer: Zoom = zoomOf();

export const {
  mode,
  custom,
  pan,
  stage,
  scale,
  shown,
  larger,
  panNow,
  setMode,
  zoomTo,
  zoomIn,
  zoomOut,
  wheel,
  typed,
  toggleFull,
  panBy,
  centreOn,
  nextFile,
  measuredStage,
} = viewer;
