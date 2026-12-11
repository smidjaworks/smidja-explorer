// A part's faces in the People tab (board 163): FaceCutouts at 96 px in a
// wrapping grid, each a tile of Review: its tick at the top left where the
// part has ticks, a suggested face dashed with the match's score on its
// badge, the cursor's ring on the face the keys are on. A click puts the
// cursor there, with Ctrl ticks it, with Shift ticks a run; a double click
// opens its photo; a right click opens its menu (FacesMenu.tsx). Under it,
// Show more while the part has more. Only layout is written here.

import type { JSX } from "preact";
import type * as api from "../api";
import * as fp from "../faceparts";
import { nameOf } from "../faceview";
import { formatNumber, formatPercent, t } from "../i18n";
import { lookInFaces } from "../looks";
import { Checkbox } from "../ui";
import { FaceCut } from "./FaceCut";
import { ShowMore } from "./ShowMore";

/** The side of a face in the grid. */
const GRID_FACE = 96;

export interface FaceGridProps {
  part: fp.Part;
  label: string;
}

/** The faces of a part, from the place of its first face through every part. */
export function FaceGrid({ part, label }: FaceGridProps): JSX.Element {
  const from = fp.startOf(part.key);
  return (
    <div class="faces__grid" role="group" aria-label={label}>
      {part.faces.map((f, i) => (
        <GridFace key={fp.keyOf(f)} face={f} part={part} index={from + i} />
      ))}
    </div>
  );
}

export interface GridFaceProps {
  face: api.ShownFace;
  part: fp.Part;
  /** Its place counted through every part. */
  index: number;
}

/** What a face is called, and its tooltip: who it is, and for a confirmed face whether the owner said so or it was taken from a photo (board 163, Q5). */
function faceName(face: api.ShownFace, part: fp.Part, index: number): string {
  const values = { index: formatNumber(index - fp.startOf(part.key) + 1), total: formatNumber(part.total) };
  if (part.key === "suggested")
    return t("faceview.face.suggested", { name: nameOf(face.tag), score: formatPercent(face.score) });
  if (part.key === "confirmed")
    return t(face.said ? "faceview.face.yours" : "faceview.face.taken", { name: nameOf(part.set.tag), ...values });
  return t("faceview.face", values);
}

/** A click on a face: with Shift a run of ticks, with Ctrl its tick; the cursor goes there. */
function faceClick(index: number, ticks: boolean): (e: MouseEvent) => void {
  return (e) => {
    if (ticks && e.shiftKey) return fp.tickRun(index);
    if (ticks && e.ctrlKey) fp.toggleTick(index);
    fp.moveTo(index);
  };
}

/** A click on a face's tick: with Shift a run in place of its own tick; the cursor goes there. */
function boxClick(index: number): (e: MouseEvent) => void {
  return (e) => {
    if (!e.shiftKey) return fp.moveTo(index);
    e.preventDefault();
    fp.tickRun(index);
  };
}

/** One face of the grid. */
function GridFace({ face, part, index }: GridFaceProps): JSX.Element {
  const ticks = fp.tickable(part);
  const name = faceName(face, part, index);
  const cursor = fp.cursor.value === index;
  const ticked = fp.ticks.value.has(fp.keyOf(face));
  return (
    <span
      class={cursor ? "faces__cell is-cursor" : "faces__cell"}
      title={name}
      data-index={index}
      onDblClick={() => lookInFaces(index)}
    >
      <FaceCut
        file={face.file}
        box={face.box}
        width={face.width}
        height={face.height}
        size={GRID_FACE}
        suggested={part.key === "suggested"}
        {...(part.key === "suggested" ? { badge: formatPercent(face.score) } : {})}
        aria-label={ticks && ticked ? t("faceview.face.ticked", { name }) : name}
        onClick={faceClick(index, ticks)}
      >
        {ticks ? (
          <span onClickCapture={boxClick(index)}>
            <Checkbox onPicture checked={ticked} aria-label={name} onChange={() => fp.toggleTick(index)} />
          </span>
        ) : null}
      </FaceCut>
    </span>
  );
}

export interface MoreOfProps {
  part: fp.Part;
}

/** "Show 24 more suggested", "Show 200 more confirmed", or of a group's faces. */
export function MoreOf({ part }: MoreOfProps): JSX.Element | null {
  const label = (count: number): string => {
    if (part.key === "suggested") return t("faceview.more.suggested", { count });
    if (part.key === "confirmed") return t("faceview.more.confirmed", { count });
    return t("faceview.more", { count });
  };
  return (
    <ShowMore
      left={part.total - part.faces.length}
      page={fp.PAGE}
      label={label}
      onMore={() => void fp.more(part.key)}
    />
  );
}
