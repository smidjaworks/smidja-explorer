// The faces on the picture the viewer shows (board 147): a layer with the
// drawn picture's box on the stage, a FaceBox per face in it, placed by
// faceplace.ts so it follows the zoom, the pan, the turns and the flips
// while its lines and names keep their size. A box opens its face's menu;
// the pointer on a box marks its row in the part. The only markup written
// here is layout.

import type { CSSProperties, JSX } from "preact";
import type { FaceBox as FaceBoxValue } from "../api";
import { boxBetween, drawnBox, layerOf, pictureBox } from "../faceplace";
import * as faces from "../faces";
import { t } from "../i18n";
import { FaceBox, pointOf, type Point } from "../ui";
import * as v from "../viewer";
import * as vz from "../viewzoom";
import { boxLabel, boxName, lookOf } from "./facesText";
import { focusPoint } from "./focusPoint";

export interface FaceLayerProps {
  /** The file shown. */
  id: number;
}

/** Where the layer goes: the drawn picture's box, centred on the stage and moved by the pan. */
function placed(): CSSProperties | null {
  const picture = v.picture();
  if (!picture) return null;
  const layer = layerOf(picture, vz.dpr(), vz.scale(picture), vz.panNow(picture));
  return {
    width: `${layer.width}px`,
    height: `${layer.height}px`,
    transform: `translate(-50%, -50%) translate(${layer.centre.x}px, ${layer.centre.y}px)`,
  };
}

/** A press on the layer is not a drag of the picture, and two are not a zoom. */
const kept = (event: Event): void => event.stopPropagation();

/** The boxes marked not a face drawn now: while Show lists them (board 156). */
const notShown = (id: number): readonly FaceBoxValue[] => (faces.notListed.value ? faces.notFacesOf(id) : []);

/** The boxes of the faces of the file shown, and a face being drawn; nothing while they are not drawn or the picture has not loaded. */
export function FaceLayer({ id }: FaceLayerProps): JSX.Element | null {
  const list = faces.facesOf(id);
  const marked = notShown(id);
  const strong = faces.openedIn(id);
  const drawing = faces.drawing.value !== null;
  if (!drawing && list.length + marked.length === 0) return null;
  if (!drawing && !faces.boxesDrawn() && strong === null && marked.length === 0) return null;
  const style = placed();
  if (!style) return null;
  const look = v.look();
  return (
    <div
      class={drawing ? "viewer__face-layer viewer__face-layer--drawing" : "viewer__face-layer"}
      style={style}
      role="group"
      aria-label={t(drawing ? "faces.drawing.layer" : "faces.layer")}
      {...(drawing ? drawHandlers(id) : {})}
    >
      {list.map((face) => (
        <FaceMark key={face.number} face={face} box={drawnBox(face.box, look)} strong={strong === face.number} />
      ))}
      {marked.map((box, i) => (
        <NotFaceMark key={`not${i}`} box={drawnBox(box, look)} />
      ))}
      <DrawnNow />
    </div>
  );
}

/** Where a pointer event is on the layer, as fractions of the picture as drawn. */
function fractionOf(event: PointerEvent): Point {
  const target = event.currentTarget;
  if (!(target instanceof Element)) return { x: 0, y: 0 };
  const rect = target.getBoundingClientRect();
  return { x: (event.clientX - rect.left) / rect.width, y: (event.clientY - rect.top) / rect.height };
}

/** What the layer does with the pointer while a face is drawn. */
interface DrawHandlers {
  onPointerDown: (event: PointerEvent) => void;
  onPointerMove: (event: PointerEvent) => void;
  onPointerUp: (event: PointerEvent) => void;
}

/** The pointer on the layer while a face is drawn (board 156): a press starts the box, the drag sizes it, letting go keeps it in the picture's own frame. */
function drawHandlers(id: number): DrawHandlers {
  return {
    onPointerDown: (event: PointerEvent) => {
      event.stopPropagation();
      if (event.currentTarget instanceof Element) event.currentTarget.setPointerCapture(event.pointerId);
      faces.pressAt(fractionOf(event));
    },
    onPointerMove: (event: PointerEvent) => faces.dragTo(fractionOf(event)),
    onPointerUp: (event: PointerEvent) => {
      event.stopPropagation();
      const now = faces.drawing.value;
      if (now === null || now === "on") return;
      const drawn = boxBetween(now.from, fractionOf(event));
      void faces.letGo(id, pictureBox(drawn, v.look()), pointOf(event));
    },
  };
}

/** The box being drawn: a face no one is named for, in its strong state. */
function DrawnNow(): JSX.Element | null {
  const now = faces.drawing.value;
  if (now === null || now === "on") return null;
  const box = boxBetween(now.from, now.to);
  return (
    <span class="viewer__face viewer__face--mark">
      <FaceBox x={box.x} y={box.y} width={box.w} height={box.h} look="none" active aria-label={t("faces.box.drawn")} />
    </span>
  );
}

export interface NotFaceMarkProps {
  /** The box as fractions of the picture as drawn. */
  box: FaceBoxValue;
}

/** A box marked not a face while Show lists it: dotted, as a face not read; a mark, never pressed. */
function NotFaceMark({ box }: NotFaceMarkProps): JSX.Element {
  return (
    <span class="viewer__face viewer__face--mark">
      <FaceBox
        x={box.x}
        y={box.y}
        width={box.w}
        height={box.h}
        look="unread"
        active={false}
        aria-label={t("faces.box.notFace")}
      />
    </span>
  );
}

export interface FaceMarkProps {
  face: faces.FileFace;
  /** The face's box as fractions of the picture as drawn. */
  box: ReturnType<typeof drawnBox>;
  /** Drawn strong while nothing is pointed at: the face the viewer was opened on (board 151). */
  strong: boolean;
}

/** One face's box: a button that opens its menu at the pointer, marked while its row is pointed at. */
function FaceMark({ face, box, strong }: FaceMarkProps): JSX.Element {
  const who = faces.whoIs(face);
  const label = boxLabel(who);
  const atPointer = (event: MouseEvent): void => {
    event.preventDefault();
    event.stopPropagation();
    faces.openMenu(face, pointOf(event));
  };
  return (
    <span
      class="viewer__face"
      onMouseOver={() => (faces.pointed.value = face.number)}
      onMouseOut={() => (faces.pointed.value = null)}
      onPointerDown={kept}
      onDblClick={kept}
      onContextMenu={atPointer}
    >
      <FaceBox
        x={box.x}
        y={box.y}
        width={box.w}
        height={box.h}
        look={lookOf(who)}
        active={faces.pointed.value === face.number || (faces.pointed.value === null && strong)}
        aria-label={boxName(who)}
        {...(label === "" ? {} : { label })}
        onClick={(): void => faces.openMenu(face, focusPoint())}
      />
    </span>
  );
}
