// The navigator (board 35): while the picture is larger than the stage, the
// whole picture small at the bottom right, with a frame round the part on
// screen. A press or a drag in it moves the view there. N hides it.

import type { JSX } from "preact";
import { useRef } from "preact/hooks";
import type { FileRow } from "../api";
import { t } from "../i18n";
import * as meta from "../metadata";
import { failedPictures, pictureUrl } from "../picture";
import { turnTransform, turnedSize } from "../transform";
import * as v from "../viewer";
import * as vz from "../viewzoom";
import { visibleFrame, type Size } from "../zoom";

/** The longest side of the small picture, in CSS pixels. */
const SIDE = 140;

export interface NavigatorProps {
  row: FileRow;
}

export interface NavigatorMapProps {
  src: string;
  /** The picture as drawn, turned. */
  picture: Size;
}

const px = (n: number): string => `${n}px`;
const pct = (n: number): string => `${n * 100}%`;

/** The size of the small picture: the drawn picture's shape, its longest side SIDE. */
function boxOf(picture: Size): Size {
  const k = SIDE / Math.max(picture.width, picture.height, 1);
  return { width: picture.width * k, height: picture.height * k };
}

/** The point of the picture under the pointer, as fractions of the box. */
function pointIn(event: PointerEvent): { x: number; y: number } | undefined {
  const el = event.currentTarget;
  if (!(el instanceof Element)) return undefined;
  const r = el.getBoundingClientRect();
  return { x: (event.clientX - r.left) / r.width, y: (event.clientY - r.top) / r.height };
}

/** The small picture, turned and flipped as the stage draws it, with the frame of the part on screen. */
function NavigatorMap({ src, picture }: NavigatorMapProps): JSX.Element {
  const dragging = useRef(false);
  const box = boxOf(picture);
  const look = v.look();
  const inner = turnedSize(box, look.turn); // the thumbnail before it is turned
  const frame = visibleFrame(vz.panNow(picture), vz.shown(picture), vz.stage.value);
  const go = (event: PointerEvent): void => {
    const at = pointIn(event);
    if (at) vz.centreOn(picture, at);
  };
  const down = (event: PointerEvent): void => {
    if (!(event.currentTarget instanceof Element)) return;
    event.currentTarget.setPointerCapture(event.pointerId);
    dragging.current = true;
    go(event);
  };
  return (
    <div
      class="viewer__map"
      style={{ width: px(box.width), height: px(box.height) }}
      onPointerDown={down}
      onPointerMove={(e) => dragging.current && go(e)}
      onPointerUp={() => (dragging.current = false)}
    >
      <img
        src={src}
        alt=""
        draggable={false}
        style={{ width: px(inner.width), height: px(inner.height), transform: turnTransform(look) }}
      />
      <div
        class="viewer__map-frame"
        style={{ left: pct(frame.left), top: pct(frame.top), width: pct(frame.width), height: pct(frame.height) }}
      />
    </div>
  );
}

/** The navigator, or nothing while the picture fits the stage, N has hidden it, or it has no thumbnail. */
export function Navigator({ row }: NavigatorProps): JSX.Element | null {
  const picture = v.picture();
  const src = pictureUrl(row, failedPictures.value);
  if (!picture || src === undefined || meta.panel.value.navigatorOff || !vz.larger(picture)) return null;
  return (
    <div class="viewer__navigator" role="group" aria-label={t("viewer.navigator")}>
      <NavigatorMap src={src} picture={picture} />
    </div>
  );
}
