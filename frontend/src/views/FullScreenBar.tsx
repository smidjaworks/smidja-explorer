// What full screen shows over the picture (board 35): the name at the top
// left and a small bar at the bottom, after a move of the mouse. Both go
// after 2 seconds still, and while the pointer is not over the bar.

import type { JSX } from "preact";
import { useEffect, useRef, useState } from "preact/hooks";
import { formatNumber, t } from "../i18n";
import * as s from "../state";
import { Button } from "../ui";
import * as v from "../viewer";
import * as vz from "../viewzoom";
import { percentOf } from "../zoom";
import type { OpenViewerProps } from "./Viewer";
import { Tool } from "./ViewerBar";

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
  const position = { index: formatNumber(index + 1), total: formatNumber(s.ids.value.length) };
  return (
    <>
      <div class="viewer__overlay-name">{s.row(id)?.name}</div>
      <div class="viewer__overlay-bar" onPointerEnter={() => onHold(true)} onPointerLeave={() => onHold(false)}>
        <Button
          variant="plain"
          icon="chevron-left"
          iconOnly
          aria-label={t("viewer.previous")}
          onClick={() => v.step(-1)}
        />
        <span class="viewer__overlay-count">{t("viewer.position", position)}</span>
        <Button variant="plain" icon="chevron-right" iconOnly aria-label={t("viewer.next")} onClick={() => v.step(1)} />
        <span class="viewer__rule" />
        <Tool icon="zoom-out" label={t("viewer.zoom.out")} command="zoomOut" />
        <span class="viewer__overlay-count">{zoomText()}</span>
        <Tool icon="zoom-in" label={t("viewer.zoom.in")} command="zoomIn" />
        <span class="viewer__rule" />
        <Tool icon="rotate-right" label={t("viewer.turnRight")} command="turnRight" />
        <Tool icon="flip-horizontal" label={t("viewer.flipX")} command="flipX" />
        <span class="viewer__rule" />
        <Tool icon="exit-full-screen" label={t("viewer.leaveFullScreen")} command="back" />
      </div>
    </>
  );
}

/** Shows the overlay on a move of the mouse anywhere in the window, until it has been still for OVERLAY_MS. */
function useShownOnMove(held: boolean): boolean {
  const [shown, setShown] = useState(false);
  const timer = useRef<ReturnType<typeof setTimeout> | undefined>(undefined);
  useEffect(() => {
    const moved = (): void => {
      setShown(true);
      clearTimeout(timer.current);
      timer.current = setTimeout(() => setShown(false), OVERLAY_MS);
    };
    window.addEventListener("mousemove", moved);
    return () => {
      window.removeEventListener("mousemove", moved);
      clearTimeout(timer.current);
    };
  }, []);
  return shown || held;
}

/** The overlay of full screen, or nothing while the mouse is still. */
export function FullScreenBar({ id, index }: OpenViewerProps): JSX.Element | null {
  const [held, setHeld] = useState(false);
  const shown = useShownOnMove(held);
  return shown ? <Overlay id={id} index={index} onHold={setHeld} /> : null;
}
