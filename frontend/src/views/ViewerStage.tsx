// The stage of the viewer: the picture between the buttons for the file
// before and after, and under it the strip of the files near this one.

import type { JSX } from "preact";
import type { FileRow } from "../api";
import { t } from "../i18n";
import { failedPictures, fullUrl, pictureFailed, pictureUrl } from "../picture";
import * as s from "../state";
import { Button, GridTile } from "../ui";
import { cx } from "../ui/cx";
import * as v from "../viewer";
import { tileType } from "./kind";
import type { OpenViewerProps } from "./Viewer";

const STRIP = 72; // height of a tile of the strip
const PLAIN = 240; // height of the tile that stands for a file without a picture

export interface PictureProps {
  row: FileRow | undefined;
}

export interface StripProps {
  /** The place in the folder of the file shown. */
  index: number;
}

export interface StripTileProps {
  index: number;
  current: boolean;
}

/** Ctrl and the wheel: up shows the picture at its actual size, down fits it again. */
function zoomByWheel(event: WheelEvent): void {
  if (!event.ctrlKey || event.deltaY === 0) return;
  event.preventDefault();
  v.zoom.value = event.deltaY < 0 ? "full" : "fit";
}

/** The file itself: its picture, or its type when it has none or the picture failed. */
function Picture({ row }: PictureProps): JSX.Element {
  if (!row) return <GridTile state="loading" height={PLAIN} />;
  const src = fullUrl(row, failedPictures.value);
  if (src === undefined) return <GridTile kind={tileType(row)} height={PLAIN} name={row.name} />;
  const loaded = (event: Event): void => {
    const img = event.currentTarget;
    if (img instanceof HTMLImageElement) v.measured({ width: img.naturalWidth, height: img.naturalHeight });
  };
  return (
    <img
      key={src}
      class={cx("viewer__picture", v.flip.value && "is-flipped", v.grey.value && "is-grey")}
      src={src}
      alt={row.name}
      draggable={false}
      onLoad={loaded}
      onError={() => pictureFailed(src)}
    />
  );
}

/** The tile of a file of the strip: its thumbnail, its type, or a placeholder until its row is here. */
function StripPicture({ index, current }: StripTileProps): JSX.Element {
  const id = s.ids.value[index];
  const r = id === undefined ? undefined : s.row(id);
  if (!r) return <GridTile state="loading" height={STRIP} />;
  const state = current ? "selected" : "default";
  const src = pictureUrl(r, failedPictures.value);
  if (src === undefined) return <GridTile kind={tileType(r)} state={state} height={STRIP} title={r.name} />;
  return <GridTile src={src} state={state} height={STRIP} title={r.name} onPictureError={() => pictureFailed(src)} />;
}

/** One file of the strip. A click shows it in the stage. */
function StripTile({ index, current }: StripTileProps): JSX.Element {
  return (
    <button type="button" class="viewer__thumb" aria-current={current} onClick={() => v.goTo(index)}>
      <StripPicture index={index} current={current} />
    </button>
  );
}

/** The files near the one shown, in the folder's order. */
function Strip({ index }: StripProps): JSX.Element {
  const { from, to } = v.stripAround(index, s.ids.value.length);
  const positions = Array.from({ length: to - from + 1 }, (_, i) => from + i);
  return (
    <div class="panel viewer__strip" role="group" aria-label={t("viewer.strip.label")}>
      {positions.map((p) => (
        <StripTile key={p} index={p} current={p === index} />
      ))}
    </div>
  );
}

/** The picture between previous and next, over the strip. */
export function ViewerStage({ id, index }: OpenViewerProps): JSX.Element {
  s.rowsVersion.value; // rows arrive after the viewer opens
  const last = s.ids.value.length - 1;
  return (
    <div class="viewer__left">
      <div class="panel viewer__stage">
        <Button
          shape="round"
          icon="chevron-left"
          iconOnly
          aria-label={t("viewer.previous")}
          disabled={index <= 0}
          onClick={() => v.step(-1)}
        />
        <div class={cx("viewer__frame", v.zoom.value === "full" && "is-full")} onWheel={zoomByWheel}>
          <Picture row={s.row(id)} />
        </div>
        <Button
          shape="round"
          icon="chevron-right"
          iconOnly
          aria-label={t("viewer.next")}
          disabled={index >= last}
          onClick={() => v.step(1)}
        />
      </div>
      <Strip index={index} />
    </div>
  );
}
