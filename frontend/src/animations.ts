// The animated previews of the tiles (ADR 0068, board 150), of animated
// pictures and of videos (ADR 0082, board 253): which files are animated,
// whether the tiles may play, and what a tile is given to play one. Which
// tile plays, and when, is the tile's own (ui/tileplays.ts).

import { signal } from "@preact/signals";
import type { FileRow } from "./api";
import { animUrl, failedPictures, pictureFailed } from "./picture";
import { info } from "./boot";
import { live } from "./live";
import { updateSettings } from "./settings";

const REDUCED = "(prefers-reduced-motion: reduce)";

/** The system asks for less motion; it is followed while the app runs. */
const reduced = signal(false);

/** Reads the system's reduced motion and follows its changes; returns the call that stops following. */
export function watchMotion(): () => void {
  if (typeof window.matchMedia !== "function") return () => undefined;
  const media = window.matchMedia(REDUCED);
  const read = (): void => void (reduced.value = media.matches);
  read();
  media.addEventListener("change", read);
  return () => media.removeEventListener("change", read);
}

/** The setting "Play animations in the grid": on until the owner turns it off. */
export const playSetting = (): boolean => info.value?.settings?.playAnimations ?? true;

/** Stores the setting; the tiles follow once the Go side has it. */
export async function setPlaySetting(on: boolean): Promise<void> {
  if (on !== playSetting()) await updateSettings({ playAnimations: on });
}

/** The setting "Play videos in the grid" (board 253): on until the owner turns it off. */
export const playVideosSetting = (): boolean => info.value?.settings?.playVideos ?? true;

/** Stores the setting of the videos; the tiles follow once the Go side has it. */
export async function setPlayVideosSetting(on: boolean): Promise<void> {
  if (on !== playVideosSetting()) await updateSettings({ playVideos: on });
}

/** The tiles may play: the setting is on and the system does not ask for less motion. */
export const animationsOn = (): boolean => playSetting() && !reduced.value;

/** The tiles of videos may play: their own setting, and motion allowed. */
export const videosOn = (): boolean => playVideosSetting() && !reduced.value;

/** A file that plays: a GIF or a WebP of two frames or more. */
export const isAnimated = (r: Pick<FileRow, "animMs">): boolean => r.animMs > 0;

/** A video that plays its preview: one read already, with a picture and a length (ADR 0082). */
const isPlayable = (r: Plays): boolean => r.kind === "video" && r.videoMs > 0 && r.width > 0 && r.thumbV !== "";

/** What says whether a file plays. */
type Plays = Pick<FileRow, "id" | "kind" | "animMs" | "videoMs" | "width" | "thumbV">;

/** Whether the tile of a file may play now, by the setting that fits it. */
const mayPlay = (r: Plays): boolean => (isAnimated(r) ? animationsOn() : isPlayable(r) && videosOn());

/** What a tile is given to play a file. */
export interface TileAnimation {
  animation?: string;
  playing?: boolean;
  onAnimationError?: () => void;
}

/**
 * A tile's animation of a file, a video's being its preview, to spread on a GridTile: nothing for a
 * file that does not play, while the tiles may not play, and after its animation failed, until the
 * folder is opened again. cursor plays it without the pointer.
 */
export function animationProps(r: Plays, cursor: boolean): TileAnimation {
  if (!mayPlay(r)) return {};
  const animation = animUrl(r.id, r.thumbV);
  if (failedPictures.value.has(animation)) return {};
  return { animation, playing: cursor, onAnimationError: () => pictureFailed(animation) };
}

// Kept up to date with the system (live.ts): the system's reduced motion keeps the tiles still.
live("animations", { listen: () => void watchMotion() });
