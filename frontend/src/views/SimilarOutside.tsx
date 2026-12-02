// Find similar's tab with an image from outside the library as its header
// (design board 72): its small picture from Go's memory, the title and the
// line under it, "Save it to a folder…" for one image not in the library,
// "Not in the library" beside the scope; while it is read, a line says so,
// and when it cannot be, a banner says why in place of the files. The only
// markup written here is layout.

import type { JSX } from "preact";
import * as api from "../api";
import { cardOff } from "../findsimilar";
import { t } from "../i18n";
import * as outside from "../outside";
import { failedPictures, pictureFailed, pictureUrl } from "../picture";
import * as similar from "../similar";
import { openModels } from "../tabs";
import { Banner, Button, GridTile, Heading, Status } from "../ui";
import { outsideBody, outsideOffText, outsideTitle } from "./similarText";

export interface OutsideHeadProps {
  search: similar.SimilarSearch;
  img: api.OutsideImage;
}

/** How tall the picture of one image is, as the board draws it. */
const PICTURE_HEIGHT = 72;

/** The heading of a tab searching with an outside image: one image beside its picture, several over their pictures. */
export function OutsideHead({ search, img }: OutsideHeadProps): JSX.Element {
  const found = search.found?.files.length;
  const heading = (
    <Heading
      title={outsideTitle(img)}
      {...(found === undefined ? {} : { count: t("similar.count", { count: found }) })}
    >
      {outsideBody(img)}
    </Heading>
  );
  if (img.count > 1) {
    return (
      <div class="similar__many">
        {heading}
        <Pictures search={search} img={img} />
      </div>
    );
  }
  return (
    <div class="similar__head">
      <span class="similar__asked">
        <OutsidePicture img={img} n={0} height={PICTURE_HEIGHT} />
      </span>
      <span class="similar__heading">{heading}</span>
      {img.savable ? (
        <Button size="sm" onClick={() => void outside.save(img)}>
          {t("outside.save")}
        </Button>
      ) : null}
    </div>
  );
}

export interface OutsidePictureProps {
  img: api.OutsideImage;
  /** Which of the images not in the library. */
  n: number;
  /** A fixed height; without one the tile is square. */
  height?: number;
}

/** A small picture of an outside image, from Go's memory once it is read; an empty tile before. */
function OutsidePicture({ img, n, height }: OutsidePictureProps): JSX.Element {
  const shape = height === undefined ? { ratio: "1" } : { height };
  const src = img.read && n < img.pictures ? api.outsidePictureUrl(img.id, n) : undefined;
  const alt = img.name || t("outside.picture");
  return <GridTile state="selected" alt={alt} title={alt} {...shape} {...(src === undefined ? {} : { src })} />;
}

/** The pictures of several images searched together: those of the library, then those from outside. */
function Pictures({ search, img }: OutsideHeadProps): JSX.Element {
  const rows = search.rows.slice(0, similar.SHOWN_ASKED);
  const others = Array.from({ length: Math.min(img.outside, similar.SHOWN_ASKED - rows.length) }, (_, n) => n);
  return (
    <div class="similar__chosen">
      {rows.map((row) => {
        const src = pictureUrl(row, failedPictures.value);
        return (
          <GridTile
            key={row.id}
            state="selected"
            ratio="1"
            title={row.name}
            alt={row.name}
            {...(src === undefined ? {} : { src, onPictureError: () => pictureFailed(src) })}
          />
        );
      })}
      {others.map((n) => (
        <OutsidePicture key={`o${n}`} img={img} n={n} />
      ))}
    </div>
  );
}

/** "Not in the library" beside the scope: nothing of the image is written to disk. */
export function OutsideKept(): JSX.Element {
  return <Status detail={t("outside.kept.detail")}>{t("outside.kept")}</Status>;
}

export interface OutsideStateProps {
  search: similar.SimilarSearch;
  img: api.OutsideImage;
}

/** The reasons an outside image's tab shows in place of the files. */
const STOPS: readonly string[] = [api.REASON_NO_EMBEDDER, similar.REASON_CANNOT_READ, similar.REASON_OUTSIDE_GONE];

/** Whether the tab shows OutsideState in place of the files: while the image is read, or when it could not be searched with. */
export const outsideStops = (search: similar.SimilarSearch, img: api.OutsideImage): boolean =>
  STOPS.includes(search.failed) || (!img.read && search.failed === "");

/** In place of the files: the line while the image is read, or why it could not be searched with; nothing once it is read. */
export function OutsideState({ search, img }: OutsideStateProps): JSX.Element | null {
  if (search.failed === api.REASON_NO_EMBEDDER) {
    return (
      <Banner action={t("outside.openModels")} onAction={openModels}>
        {outsideOffText(cardOff() ? "noCard" : "noModel")}
      </Banner>
    );
  }
  if (search.failed === similar.REASON_CANNOT_READ) return <Banner tone="danger">{t("outside.cannotRead")}</Banner>;
  if (search.failed === similar.REASON_OUTSIDE_GONE) return <Banner tone="warn">{t("outside.gone")}</Banner>;
  if (img.read || search.failed !== "") return null;
  return (
    <div class="similar__state">
      <Status>{t("outside.reading")}</Status>
    </div>
  );
}
