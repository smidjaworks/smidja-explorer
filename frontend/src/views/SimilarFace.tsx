// Find pictures with this face (board 147, Q4) in find similar's tab: the
// face asked about beside the heading, cut out of its picture; why nothing
// can be looked for; the pictures found, each with the face that matched
// and how alike it is. The only markup written here is layout.

import type { JSX } from "preact";
import * as api from "../api";
import type { FileRow, SimilarFolder } from "../api";
import { t } from "../i18n";
import { lookInSimilar } from "../looks";
import * as similar from "../similar";
import { Banner, TabState } from "../ui";
import { FaceCut } from "./FaceCut";
import { FoundBar } from "./FoundBar";
import { FoundTiles, type TileCaption } from "./FoundTiles";
import { NsfwHidden } from "./NsfwHidden";
import { alikeText } from "./similarText";
import { NeedsModel, TabFailed } from "./ToolTab";

/** The side of the face asked about, as tall as the picture asked about is elsewhere. */
const ASKED_FACE = 72;
/** The side of the face that matched, in a tile's caption: one line of it. */
const FOUND_FACE = 20;

export interface AskedFaceProps {
  row: FileRow;
  look: similar.FaceLook;
}

/** The face asked about, cut out of its picture. */
export function AskedFace({ row, look }: AskedFaceProps): JSX.Element {
  return (
    <FaceCut
      file={row}
      box={look.box}
      width={look.width}
      height={look.height}
      size={ASKED_FACE}
      aria-label={t("similar.face.asked")}
    />
  );
}

/** A found file's caption: the face that matched, and how alike it is. */
function captionOf(row: FileRow, box: api.FaceBox | undefined, share: number): TileCaption {
  const score = alikeText(share);
  const title = t("similar.face.matched", { score });
  return {
    title,
    label: (
      <span class="similar__face">
        {box ? <FaceCut file={row} box={box} size={FOUND_FACE} large={false} aria-label={title} /> : null}
        {score}
      </span>
    ),
  };
}

export interface FaceBodyProps {
  tab: number;
  search: similar.SimilarSearch;
  look: similar.FaceLook;
  folder: SimilarFolder | undefined;
}

export interface StoppedProps {
  tab: number;
  search: similar.SimilarSearch;
}

/** Why no face can be looked for. */
function Stopped({ tab, search }: StoppedProps): JSX.Element {
  if (search.failed === api.REASON_NO_FACE_MODELS) {
    return (
      <NeedsModel panel={false} title={t("similar.face.needs")} cardTitle={t("similar.needsCard")}>
        {t("faces.noModel")}
      </NeedsModel>
    );
  }
  if (search.failed === api.REASON_FACE_NOT_READ) return <Banner tone="warn">{t("similar.face.notRead")}</Banner>;
  return (
    <TabFailed title={t("similar.failed")} error={search.failure ?? null} onRetry={() => void similar.look(tab)} />
  );
}

/** The pictures with a face like the one asked about, most alike first. */
export function FaceBody({ tab, search, look, folder }: FaceBodyProps): JSX.Element {
  const found = search.found;
  if (search.failed !== "" || search.failure) return <Stopped tab={tab} search={search} />;
  if (!found) return <TabState title={t("similar.loading")} />;
  return (
    <>
      {similar.partlyRead(found) ? (
        <Banner tone="warn">{t("similar.face.partly", { read: found.read, count: found.inScope })}</Banner>
      ) : null}
      {found.files.length === 0 ? (
        <TabState state="empty" icon="images" title={t("similar.face.none")}>
          <NsfwHidden />
          {t("similar.face.noneBody")}
        </TabState>
      ) : (
        <FoundTiles
          rows={found.files}
          captions={found.files.map((row, i) => captionOf(row, look.boxes[i], found.similarity[i] ?? 0))}
          selection={search.selection}
          folder={folder}
          listKey="face"
          aria-label={t("similar.grid")}
          onClick={(i, held) => similar.click(tab, i, held)}
          onMove={(i, extend) => similar.moveTo(tab, i, extend)}
          onOpen={(r) => lookInSimilar(tab, r.id)}
          onMenu={(i, at) => similar.openMenu(tab, i, at)}
        />
      )}
      <FoundBar
        rows={similar.selectedFiles(tab)}
        total={found.files.length}
        folder={folder}
        onClear={() => void similar.clearSelection(tab)}
      />
    </>
  );
}
