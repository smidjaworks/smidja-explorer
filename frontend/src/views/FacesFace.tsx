// The right of the Faces tab (board 163, Q9), as Review's file pane: the
// photo of the face under the cursor with the boxes of its faces, the face
// under the cursor strong; who the face is and why (for a confirmed face,
// whether the owner said so or it was taken from a confirmed photo, Q5);
// the other faces in the photo, a suggested one with Confirm; Open in the
// viewer and Find pictures with this face. Only layout is written here.

import type { JSX } from "preact";
import * as api from "../api";
import { findWithShown } from "../facefind";
import * as fp from "../faceparts";
import * as faces from "../faces";
import * as fv from "../faceview";
import { formatDate, formatNumber, formatPercent, t } from "../i18n";
import { lookInFaces } from "../looks";
import { pictureProps } from "../picture";
import { attempt } from "../problem";
import { Button, FaceBox, GridTile, Heading, PropertyList, RelationList, type PropertyItem } from "../ui";
import { boxLabel, boxName, lookOf, rowOf } from "./facesText";

/** The face under the cursor, or an empty pane while there is none. */
export function FacesFace(): JSX.Element {
  const at = fp.cursor.value;
  const face = fp.faceAt(at);
  const part = fp.partOf(at);
  return (
    <section class="panel review__file faces__face" aria-label={t("faceview.thisFace")}>
      {face && part ? <Photo face={face} /> : null}
      {face && part ? <ThisFace face={face} part={part} /> : null}
      {face ? <InPhoto face={face} /> : null}
      {face ? <Actions face={face} index={at} /> : null}
    </section>
  );
}

export interface FaceProps {
  face: api.ShownFace;
}

/** The photo's faces read, when they are of this face's photo. */
function photoFaces(face: api.ShownFace): api.FileFaces | undefined {
  const read = fp.photo.value;
  return read?.file === face.file.id && read.faces.state === "ready" ? read.faces : undefined;
}

/** The photo, as the detector read it, with a box round each face; the face under the cursor strong. */
function Photo({ face }: FaceProps): JSX.Element {
  const read = photoFaces(face);
  const ratio = face.width > 0 && face.height > 0 ? `${face.width} / ${face.height}` : "4 / 3";
  return (
    <GridTile
      ratio={ratio}
      name={face.file.name}
      title={face.file.name}
      onDblClick={() => lookInFaces(fp.cursor.value)}
      {...pictureProps(face.file, true)}
    >
      {(read?.faces ?? []).map((f) => {
        const who = faces.whoIs(f);
        return (
          <FaceBox
            key={f.number}
            x={f.box.x}
            y={f.box.y}
            width={f.box.w}
            height={f.box.h}
            look={lookOf(who)}
            label={boxLabel(who)}
            active={f.number === face.number}
            aria-label={boxName(who) || t("faces.box.none")}
          />
        );
      })}
    </GridTile>
  );
}

export interface ThisFaceProps extends FaceProps {
  part: fp.Part;
}

/** Who the face is, for its part. */
function whoText(face: api.ShownFace, part: fp.Part): string {
  if (part.key === "suggested")
    return t("faceview.who.suggested", { name: fv.nameOf(face.tag), score: formatPercent(face.score) });
  if (part.key === "confirmed") return face.said ? t("faceview.who.yours") : t("faceview.who.taken");
  return t("faces.row.none");
}

/** This face: who, why, and its photo. */
function ThisFace({ face, part }: ThisFaceProps): JSX.Element {
  const items: PropertyItem[] = [
    { label: t("faceview.who"), value: whoText(face, part) },
    ...(part.key === "suggested" && face.like > 0
      ? [{ label: t("faceview.why"), value: t("faceview.why.like", { count: face.like }) }]
      : []),
    {
      label: t("faceview.photo"),
      value: t("faceview.photo.value", { name: face.file.name, date: formatDate(face.file.modifiedMs) }),
    },
  ];
  return (
    <>
      <Heading level={4} title={t("faceview.thisFace")} />
      <PropertyList items={items} />
    </>
  );
}

/** Confirm on a face of the photo the match suggests: the owner's yes, as in the viewer; the list is read again. */
async function confirmIn(file: number, f: api.FileFace): Promise<void> {
  if (f.suggested === 0) return;
  if (await attempt(() => api.setFace(file, f.suggested, f.box, "yes"))) await fv.load();
}

/** The faces of the photo, the one under the cursor drawn as under the pointer; a suggested one with Confirm. */
function InPhoto({ face }: FaceProps): JSX.Element | null {
  const read = photoFaces(face);
  if (!read) return null;
  const items = read.faces.map((f) => {
    const row = rowOf(f, face.file, read, false);
    return faces.whoIs(f).look === "suggested" ? { ...row, action: t("faces.action.confirm") } : row;
  });
  const active = read.faces.findIndex((f) => f.number === face.number);
  return (
    <>
      <Heading level={4} title={t("faceview.inPhoto")} count={formatNumber(read.faces.length)} />
      <RelationList
        items={items}
        onAction={(i) => {
          const f = read.faces[i];
          if (f) void confirmIn(face.file.id, f);
        }}
        {...(active >= 0 ? { active } : {})}
      />
    </>
  );
}

export interface ActionsProps extends FaceProps {
  index: number;
}

/** Open in the viewer, and Find pictures with this face. */
function Actions({ face, index }: ActionsProps): JSX.Element {
  return (
    <div class="review__actions review__file-actions">
      <Button size="sm" variant="quiet" onClick={() => lookInFaces(index)}>
        {t("review.file.open")}
      </Button>
      {face.reason === "" && face.width > 0 ? (
        <Button size="sm" variant="quiet" onClick={() => void findWithShown(face)}>
          {t("faceview.findWith")}
        </Button>
      ) : null}
    </div>
  );
}
