// The video played in the viewer (ADR 0082 §2, board 256): what the one
// <video> on the stage does and is asked to do. The element reports here,
// and the bar, the keys and the full screen read and act here, so the state
// is never in two places. The viewer plays one video at a time, and leaving
// it takes its element away.

import { batch, signal } from "@preact/signals";
import * as boot from "./boot";
import { updateSettings } from "./settings";

/** Shift+Left and Shift+Right go this far, in seconds. */
export const SEEK_SECONDS = 5;
/** The sound's level is stored this long after the slider last moved. */
export const VOLUME_MS = 400;

/** It plays now. */
export const playing = signal(false);
/** The place in the video, in seconds. */
export const at = signal(0);
/** How long it is, in seconds; 0 until it is known. */
export const length = signal(0);
/** It was played since it was opened: until then the picture has the button Play. */
export const started = signal(false);
/** It stopped at its end. */
export const ended = signal(false);
/** The video the web engine cannot play, by its file: it does not open, or it has no picture (HEVC, ProRes); 0 for none. */
export const failed = signal(0);
/** The sound is off, until the app closes. */
export const muted = signal(false);
/** The level the slider was last moved to; undefined until it is, then the stored one counts. */
const moved = signal<number | undefined>(undefined);

/** How loud videos play, 0 to 100. */
export const volume = (): number => moved.value ?? boot.info.value?.settings?.videoVolume ?? 100;

/** The place each video was left at, until the app closes. */
const places = new Map<number, number>();

let video: HTMLVideoElement | null = null;
let file = 0;
let storing: ReturnType<typeof setTimeout> | undefined;

/** Puts the level and Mute on the element. */
function sound(): void {
  if (!video) return;
  video.volume = volume() / 100;
  video.muted = muted.value;
}

/** A video's element is on the stage: nothing plays until it is asked to. length is what its row says, in seconds. */
export function attach(el: HTMLVideoElement, id: number, seconds: number): void {
  video = el;
  file = id;
  batch(() => {
    playing.value = false;
    started.value = false;
    ended.value = false;
    failed.value = 0;
    at.value = places.get(id) ?? 0;
    length.value = seconds;
  });
  sound();
}

/** The element goes: its place is kept, it falls silent and lets go of the file. */
export function detach(el: HTMLVideoElement): void {
  el.pause();
  if (video !== el) return;
  keepPlace();
  video = null;
  el.removeAttribute("src");
  el.load(); // ends the reading of the file, so it can be moved or deleted
  playing.value = false;
}

/** Remembers the place, none at the start or the end. */
function keepPlace(): void {
  if (failed.value === file || ended.value || at.value < 1) places.delete(file);
  else places.set(file, at.value);
}

/** A video can be played, paused and sought now. */
export const ready = (): boolean => video !== null && failed.value !== file;

// ---- what the element says ----

/** The video is open: its length and whether it has a picture are known; the place it was left at is found again. */
export function opened(el: HTMLVideoElement): void {
  if (el !== video) return;
  if (el.videoWidth === 0) return fail(el);
  if (Number.isFinite(el.duration)) length.value = el.duration;
  if (at.value > 0 && at.value < length.value) el.currentTime = at.value;
  else at.value = 0;
}

/** It moved on. */
export function moving(el: HTMLVideoElement): void {
  if (el === video && el.readyState > 0) at.value = el.currentTime;
}

/** It plays or stands. */
export function turned(el: HTMLVideoElement): void {
  if (el !== video) return;
  batch(() => {
    playing.value = !el.paused && !el.ended;
    ended.value = el.ended;
    if (playing.value) started.value = true;
  });
}

/** It cannot be played. */
export function fail(el: HTMLVideoElement): void {
  if (el !== video) return;
  el.pause();
  batch(() => {
    failed.value = file;
    playing.value = false;
  });
}

// ---- what is asked of it ----

/** Space, the bar and a click on the picture: plays or pauses; at its end it plays again from the start. */
export function toggle(): void {
  if (!video || !ready()) return;
  if (!video.paused && !video.ended) return video.pause();
  // Refused when the element goes or is paused before it starts; a file that cannot be played says so by its error.
  video.play().catch(() => undefined);
}

/** Pauses: the window was hidden or minimised. */
export const pause = (): void => video?.pause();

/** Goes to a place, in seconds, within the video. */
export function seek(to: number): void {
  if (!video || !ready() || length.value === 0) return;
  const place = Math.min(Math.max(0, to), length.value);
  batch(() => {
    at.value = place;
    ended.value = false;
  });
  if (video.readyState > 0) video.currentTime = place; // else it goes there once it is open
}

/** Five seconds back or on. */
export const seekBy = (by: -1 | 1): void => seek(at.value + by * SEEK_SECONDS);

/** M and the bar's speaker. */
export function toggleMute(): void {
  muted.value = !muted.value;
  sound();
}

/** The slider of the sound: heard at once, kept for the next video; moving it up ends Mute. */
export function setVolume(next: number): void {
  moved.value = Math.min(100, Math.max(0, Math.round(next)));
  if (next > 0) muted.value = false;
  sound();
  clearTimeout(storing);
  storing = setTimeout(() => void updateSettings({ videoVolume: volume() }), VOLUME_MS);
}

// Hidden to the tray or minimised, the page is hidden and the video pauses (rule 7).
document.addEventListener("visibilitychange", () => {
  if (document.hidden) pause();
});
