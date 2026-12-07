// The zoom and pan of the viewer (board 35, ADR 0042): the mode, the scale
// of a custom zoom, the pan and the size of the stage. Every action takes
// the picture's size as the viewer draws it (turned); the arithmetic is in
// zoom.ts.

import { batch, signal } from "@preact/signals";
import { screenRatio } from "./ui/screenRatio";
import * as z from "./zoom";

/** Fit, Fill, 100%, or a scale typed, stepped or wheeled to. */
export const mode = signal<z.ZoomMode>("fit");
/** The scale of a custom zoom. */
export const custom = signal(1);
/** Where the centre of the picture is from the centre of the stage; kept within what the picture allows when read. */
export const pan = signal<z.Point>(z.origin);
/** The size of the stage in CSS pixels, once measured. */
export const stage = signal<z.Size>({ width: 0, height: 0 });

/** The display's scaling: CSS pixels to screen pixels; it follows the window to another monitor (board 136). */
export const dpr = (): number => screenRatio.value;

/** The scale the picture is drawn at. */
export function scale(picture: z.Size): number {
  return z.scaleFor(mode.value, custom.value, picture, stage.value, dpr());
}

/** The size of the picture on screen. */
export const shown = (picture: z.Size): z.Size => z.shownSize(picture, scale(picture), dpr());

/** True when the picture is larger than the stage: it pans, and the navigator may show. */
export const larger = (picture: z.Size): boolean => z.isLarger(shown(picture), stage.value);

/** The pan as drawn: within what the picture allows at its scale in this stage. */
export const panNow = (picture: z.Size): z.Point => z.clampPan(pan.value, shown(picture), stage.value);

/** Fit, Fill or 100%, centred. */
export function setMode(next: Exclude<z.ZoomMode, "custom">): void {
  batch(() => {
    mode.value = next;
    pan.value = z.origin;
  });
}

/** Zooms to a scale around a point from the stage's centre; the pixel under it stays. */
export function zoomTo(picture: z.Size, to: number, at: z.Point = z.origin, as: z.ZoomMode = "custom"): void {
  const from = scale(picture);
  const next = as === "full" ? 1 : z.clampScale(to);
  const moved = z.zoomAround(panNow(picture), from, next, at);
  batch(() => {
    mode.value = as;
    custom.value = next;
    pan.value = z.clampPan(moved, z.shownSize(picture, next, dpr()), stage.value);
  });
}

/** + : the next step up. */
export const zoomIn = (picture: z.Size): void => zoomTo(picture, z.stepUp(scale(picture)));

/** − : the next step down. */
export const zoomOut = (picture: z.Size): void => zoomTo(picture, z.stepDown(scale(picture)));

/** Ctrl and the wheel: smoothly, around the pointer. */
export const wheel = (picture: z.Size, deltaY: number, at: z.Point): void =>
  zoomTo(picture, z.wheelScale(scale(picture), deltaY), at);

/** A typed percentage: applied and true when it is one between 10% and 1600%, false otherwise. */
export function typed(picture: z.Size, text: string): boolean {
  const next = z.parsePercent(text);
  if (next === undefined) return false;
  zoomTo(picture, next);
  return true;
}

/** Double-click: from 100% back to Fit; from anything else to 100% at the point clicked. */
export function toggleFull(picture: z.Size, at: z.Point): void {
  if (mode.value === "full") setMode("fit");
  else zoomTo(picture, 1, at, "full");
}

/** A drag or the wheel moved the picture by this much. */
export function panBy(picture: z.Size, by: z.Point): void {
  const now = panNow(picture);
  pan.value = z.clampPan({ x: now.x + by.x, y: now.y + by.y }, shown(picture), stage.value);
}

/** The navigator: the point of the picture (fractions from its top left) goes to the middle of the stage. */
export function centreOn(picture: z.Size, point: z.Point): void {
  pan.value = z.panTo(point, shown(picture), stage.value);
}

/** Another file is shown: Fit, Fill and 100% are kept, any other zoom goes back to Fit; centred. */
export function nextFile(): void {
  batch(() => {
    if (mode.value === "custom") mode.value = "fit";
    pan.value = z.origin;
  });
}

/** The stage was measured. */
export function measuredStage(size: z.Size): void {
  if (size.width !== stage.value.width || size.height !== stage.value.height) stage.value = size;
}
