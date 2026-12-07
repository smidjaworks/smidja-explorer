// The faces on the picture the viewer shows (board 147): a layer with the
// drawn picture's box on the stage, a FaceBox per face in it, placed by
// faceplace.ts so it follows the zoom, the pan, the turns and the flips
// while its lines and names keep their size. A box opens its face's menu;
// the pointer on a box marks its row in the part. The only markup written
// here is layout.

import type { CSSProperties, JSX } from "preact";
import { drawnBox, layerOf } from "../faceplace";
import * as faces from "../faces";
import { t } from "../i18n";
import { FaceBox, pointOf } from "../ui";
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

/** The boxes of the faces of the file shown; nothing while they are not drawn or the picture has not loaded. */
export function FaceLayer({ id }: FaceLayerProps): JSX.Element | null {
  const list = faces.facesOf(id);
  const strong = faces.openedIn(id);
  if (list.length === 0 || (!faces.boxesDrawn() && strong === null)) return null;
  const style = placed();
  if (!style) return null;
  const look = v.look();
  return (
    <div class="viewer__face-layer" style={style} role="group" aria-label={t("faces.layer")}>
      {list.map((face) => (
        <FaceMark key={face.number} face={face} box={drawnBox(face.box, look)} strong={strong === face.number} />
      ))}
    </div>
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
  const menu = faces.readable(face) || face.answers.length > 0;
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
        {...(menu ? { onClick: (): void => faces.openMenu(face, focusPoint()) } : {})}
      />
    </span>
  );
}
