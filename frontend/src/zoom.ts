// The arithmetic of the viewer's zoom and pan (board 35, ADR 0042). Pure:
// sizes in, sizes out. A scale is screen pixels per pixel of the file, the
// display's scaling taken out: 1 is 100%. Sizes on screen are CSS pixels; a
// pan is where the centre of the picture is from the centre of the stage.

/** A width and a height. */
export interface Size {
  width: number;
  height: number;
}

/** A point, or a move, in CSS pixels. */
export interface Point {
  x: number;
  y: number;
}

/** The part of the picture on screen, as fractions of the picture from its top left. */
export interface Frame {
  left: number;
  top: number;
  width: number;
  height: number;
}

/** Fit: the whole picture, never above 100%. Fill: the stage covered. Full: 100%. Custom: any other scale. */
export type ZoomMode = "fit" | "fill" | "full" | "custom";

export const MIN_SCALE = 0.1;
export const MAX_SCALE = 16;
/** What + and − go through. */
export const STEPS: readonly number[] = [0.1, 0.25, 0.33, 0.5, 0.67, 1, 1.5, 2, 3, 4, 8, 16];
/** Above this scale the pixels are drawn sharp, so they can be studied. */
export const SHARP_ABOVE = 2;
/** How much one notch of the wheel (100 of deltaY) zooms. */
const NOTCH = 1.2;
/** Two scales this close are the same step. */
const SAME = 0.001;

export const origin: Point = { x: 0, y: 0 };

/** A scale kept between 10% and 1600%. */
export const clampScale = (scale: number): number => Math.min(MAX_SCALE, Math.max(MIN_SCALE, scale));

/** The size of the picture on screen at a scale: its own pixels times the scale, divided by the display's scaling. */
export function shownSize(picture: Size, scale: number, dpr: number): Size {
  return { width: (picture.width * scale) / dpr, height: (picture.height * scale) / dpr };
}

/** The scales at which the picture just fits the stage across and down. */
function ratios(picture: Size, stage: Size, dpr: number): [number, number] | undefined {
  if (picture.width <= 0 || picture.height <= 0 || stage.width <= 0 || stage.height <= 0) return undefined;
  return [(stage.width * dpr) / picture.width, (stage.height * dpr) / picture.height];
}

/** The scale that shows the whole picture in the stage, never above 100%. */
export function fitScale(picture: Size, stage: Size, dpr: number): number {
  const r = ratios(picture, stage, dpr);
  return r ? Math.min(1, ...r) : 1;
}

/** The scale that covers the stage; the edges of the picture may be cut. */
export function fillScale(picture: Size, stage: Size, dpr: number): number {
  const r = ratios(picture, stage, dpr);
  return r ? Math.max(...r) : 1;
}

/** The scale a mode stands for; `custom` is the scale of a custom zoom. */
export function scaleFor(mode: ZoomMode, custom: number, picture: Size, stage: Size, dpr: number): number {
  if (mode === "fit") return fitScale(picture, stage, dpr);
  if (mode === "fill") return fillScale(picture, stage, dpr);
  return mode === "full" ? 1 : custom;
}

/** The next step above a scale; the largest when there is none. */
export const stepUp = (scale: number): number => STEPS.find((s) => s > scale + SAME) ?? MAX_SCALE;

/** The next step below a scale; the smallest when there is none. */
export const stepDown = (scale: number): number => [...STEPS].reverse().find((s) => s < scale - SAME) ?? MIN_SCALE;

/** The scale after the wheel turned by deltaY with Ctrl held: up zooms in, smoothly. */
export const wheelScale = (scale: number, deltaY: number): number => clampScale(scale * NOTCH ** (-deltaY / 100));

/** The scale as a whole percentage. */
export const percentOf = (scale: number): number => Math.round(scale * 100);

/** A typed zoom as a scale: a number with or without %; undefined when it is not one or lies outside 10% to 1600%. */
export function parsePercent(text: string): number | undefined {
  const found = /^\s*(\d+(?:[.,]\d+)?)\s*%?\s*$/.exec(text);
  if (!found?.[1]) return undefined;
  const scale = Number(found[1].replace(",", ".")) / 100;
  return scale >= MIN_SCALE && scale <= MAX_SCALE ? scale : undefined;
}

/** True when the picture is larger than the stage across or down: then it pans. */
export const isLarger = (shown: Size, stage: Size): boolean =>
  shown.width > stage.width + 0.5 || shown.height > stage.height + 0.5;

/** An offset along one side: within the room the picture has, and none when it is smaller than the stage. */
function clampAxis(offset: number, picture: number, stage: number): number {
  const room = (picture - stage) / 2;
  if (room <= 0) return 0;
  return Math.min(room, Math.max(-room, offset));
}

/** A pan as far as it may go: no gap at an edge the picture could fill, centred along a side where it is smaller. */
export function clampPan(pan: Point, shown: Size, stage: Size): Point {
  return { x: clampAxis(pan.x, shown.width, stage.width), y: clampAxis(pan.y, shown.height, stage.height) };
}

/** The pan after a zoom from one scale to another around a point (from the stage's centre): the pixel under it stays. */
export function zoomAround(pan: Point, from: number, to: number, at: Point): Point {
  const k = from > 0 ? to / from : 1;
  return { x: at.x - (at.x - pan.x) * k, y: at.y - (at.y - pan.y) * k };
}

/** Where one side of the stage begins on the picture, and how much of it shows, as fractions. */
function seen(offset: number, picture: number, stage: number): [number, number] {
  if (picture <= 0) return [0, 1];
  const part = Math.min(stage, picture) / picture;
  return [0.5 - offset / picture - part / 2, part];
}

/** The part of the picture in the stage, for the navigator's frame. */
export function visibleFrame(pan: Point, shown: Size, stage: Size): Frame {
  const [left, width] = seen(pan.x, shown.width, stage.width);
  const [top, height] = seen(pan.y, shown.height, stage.height);
  return { left, top, width, height };
}

/** The pan that puts a point of the picture (fractions from its top left) in the middle of the stage, as far as it may go. */
export function panTo(centre: Point, shown: Size, stage: Size): Point {
  return clampPan({ x: shown.width * (0.5 - centre.x), y: shown.height * (0.5 - centre.y) }, shown, stage);
}

/** A picture and the stage it is on. */
export interface Placed {
  picture: Size;
  stage: Size;
}

/** A zoom as it is drawn: its mode, its scale and its pan. */
export interface ZoomState {
  mode: ZoomMode;
  scale: number;
  pan: Point;
}

/** A pan along one side, the same fraction of another size. */
const share = (offset: number, from: number, to: number): number => (from > 0 ? (offset / from) * to : 0);

/**
 * The zoom another picture takes to follow one (board 220, Zoom and move
 * together): Fit and Fill as they are; any other scale in proportion to
 * each one's Fit, so two sizes of one picture line up; the pan at the same
 * place of each picture in proportion, as far as it may go.
 */
export function follow(lead: Placed & ZoomState, other: Placed, dpr: number): ZoomState {
  const fitOther = fitScale(other.picture, other.stage, dpr);
  const kept = lead.mode === "fit" || lead.mode === "fill";
  let scale = clampScale((lead.scale * fitOther) / fitScale(lead.picture, lead.stage, dpr));
  if (lead.mode === "fit") scale = fitOther;
  if (lead.mode === "fill") scale = fillScale(other.picture, other.stage, dpr);
  const from = shownSize(lead.picture, lead.scale, dpr);
  const to = shownSize(other.picture, scale, dpr);
  const pan = { x: share(lead.pan.x, from.width, to.width), y: share(lead.pan.y, from.height, to.height) };
  return { mode: kept ? lead.mode : "custom", scale, pan: clampPan(pan, to, other.stage) };
}
