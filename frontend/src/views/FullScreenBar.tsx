// What full screen shows over the picture (board 35): the name at the top
// left and a small bar at the bottom, after a move of the mouse. Both go
// after 2 seconds still, and while the pointer is not over the bar. On a
// video the bar is the player's (board 256), it is there as full screen opens, a
// key shows it too, and the pointer goes with it.

import type { JSX } from "preact";
import { useEffect, useLayoutEffect, useRef, useState } from "preact/hooks";
import { t } from "../i18n";
import { Button } from "../ui";
import * as player from "../player";
import * as subtitles from "../subtitles";
import { isVideo } from "../videos";
import * as v from "../viewer";
import * as vz from "../viewzoom";
import { percentOf } from "../zoom";
import type { OpenViewerProps } from "./Viewer";
import { VideoBar } from "./VideoBar";
import { positionText, Tool } from "./ViewerBar";

/** How long the overlay stays after the mouse stops. */
export const OVERLAY_MS = 2000;

export interface OverlayProps extends OpenViewerProps {
  /** The pointer is over the bar: it stays. */
  onHold: (held: boolean) => void;
}

/** The zoom in words: Fit, Fill, 100% or a percentage. */
function zoomText(): string {
  const mode = vz.mode.value;
  if (mode !== "custom") return t(`viewer.zoom.${mode}`);
  const picture = v.picture();
  return picture ? t("viewer.zoom.percent", { value: String(percentOf(vz.scale(picture))) }) : "";
}

/** The bar and the name over the picture. */
function Overlay({ id, index, onHold }: OverlayProps): JSX.Element {
  return (
    <>
      <div class="viewer__overlay-name">{v.row(id)?.name}</div>
      <div class="viewer__overlay-bar" onPointerEnter={() => onHold(true)} onPointerLeave={() => onHold(false)}>
        <Button
          variant="plain"
          icon="chevron-left"
          iconOnly
          aria-label={t("viewer.previous")}
          onClick={() => v.step(-1)}
        />
        <span class="viewer__overlay-count">{positionText(index)}</span>
        <Button variant="plain" icon="chevron-right" iconOnly aria-label={t("viewer.next")} onClick={() => v.step(1)} />
        <span class="viewer__rule" />
        <Tool icon="zoom-out" command="zoomOut" />
        <span class="viewer__overlay-count">{zoomText()}</span>
        <Tool icon="zoom-in" command="zoomIn" />
        <span class="viewer__rule" />
        <Tool icon="rotate-right" command="turnRight" />
        <Tool icon="flip-horizontal" command="flipX" />
        <span class="viewer__rule" />
        <Tool icon="exit-full-screen" label={t("viewer.leaveFullScreen")} command="back" />
      </div>
    </>
  );
}

/** Shows the overlay on a move of the mouse anywhere in the window, and with `keys` at once and on a key, until both have been still for OVERLAY_MS. */
function useShownOnMove(held: boolean, keys: boolean): boolean {
  const [shown, setShown] = useState(false);
  const timer = useRef<ReturnType<typeof setTimeout> | undefined>(undefined);
  useEffect(() => {
    const moved = (): void => {
      setShown(true);
      clearTimeout(timer.current);
      timer.current = setTimeout(() => setShown(false), OVERLAY_MS);
    };
    window.addEventListener("mousemove", moved);
    if (keys) {
      window.addEventListener("keydown", moved);
      moved(); // a video's bar is there as full screen opens
    }
    return () => {
      window.removeEventListener("mousemove", moved);
      window.removeEventListener("keydown", moved);
      clearTimeout(timer.current);
    };
  }, [keys]);
  return shown || held;
}

/** The name and the player's bar over a video. */
function VideoOverlay({ id, onHold }: Omit<OverlayProps, "index">): JSX.Element {
  useLayoutEffect(() => {
    subtitles.lifted.value = true;
    return () => {
      subtitles.lifted.value = false;
    };
  }, []);
  return (
    <>
      <div class="viewer__overlay-name">{v.row(id)?.name}</div>
      <div class="viewer__overlay-player" onPointerEnter={() => onHold(true)} onPointerLeave={() => onHold(false)}>
        <VideoBar />
      </div>
    </>
  );
}

/** The overlay of full screen, or nothing while the mouse is still; over a video that plays the pointer is gone then. */
export function FullScreenBar({ id, index }: OpenViewerProps): JSX.Element | null {
  const [held, setHeld] = useState(false);
  const row = v.row(id);
  const video = row !== undefined && isVideo(row) && player.failed.value !== id;
  const shown = useShownOnMove(held, video);
  useLayoutEffect(() => setHeld(false), [video]); // the other bar takes this one's place, and the pointer leaves none
  if (video && shown) return <VideoOverlay id={id} onHold={setHeld} />;
  if (video) return player.playing.value ? <div class="viewer__no-pointer" onClick={player.toggle} /> : null;
  return shown ? <Overlay id={id} index={index} onHold={setHeld} /> : null;
}
