// One pane of Compare (design board 220): its number and name with Take
// out, then the viewer's picture surface on a zoom of its own: the picture
// placed by the one transform, its zoom in a corner, the pointer's wheel,
// drag and double-click as in the viewer (stagePointer.ts). A picture that
// cannot be shown says why, as the viewer does (board 181).

import type { JSX, RefObject } from "preact";
import { useLayoutEffect, useRef } from "preact/hooks";
import type { FileRow } from "../api";
import * as cmp from "../compare";
import { formatNumber, t } from "../i18n";
import { failedFullUrl, failedPictures, fullUrl, pictureFailed } from "../picture";
import { pictureTransform } from "../transform";
import { asTurn } from "../transform";
import { Button, GridTile } from "../ui";
import { cx } from "../ui/cx";
import { dpr } from "../viewzoom";
import { percentOf, SHARP_ABOVE } from "../zoom";
import { tileType } from "./kind";
import { usePointer } from "./stagePointer";
import { FailedPicture } from "./ViewerStage";

const PLAIN = 240; // height of the tile that stands for a file without a picture

export interface ComparePaneProps {
  /** The file shown. */
  id: number;
  /** Its place among the files compared, from 0. */
  index: number;
}

/** Keeps the size of a pane's stage known to its zoom. */
function useStageSize(id: number): RefObject<HTMLDivElement | null> {
  const box = useRef<HTMLDivElement>(null);
  useLayoutEffect(() => {
    const el = box.current!;
    const zoom = cmp.zoomAt(id);
    const measure = (): void => zoom.measuredStage({ width: el.clientWidth, height: el.clientHeight });
    measure();
    const watch = new ResizeObserver(measure);
    watch.observe(el);
    return () => watch.disconnect();
  }, [id]);
  return box;
}

export interface PanePictureProps {
  row: FileRow;
}

/** The picture, placed once its size is known; why it failed; or its type when it has none. */
function PanePicture({ row }: PanePictureProps): JSX.Element {
  const failed = failedFullUrl(row, failedPictures.value);
  if (failed !== undefined) return <FailedPicture row={row} url={failed} />;
  const src = fullUrl(row, failedPictures.value);
  if (src === undefined) return <GridTile kind={tileType(row)} height={PLAIN} name={row.name} />;
  const natural = cmp.naturals.value.get(row.id);
  const picture = cmp.pictureOf(row.id);
  const zoom = cmp.zoomAt(row.id);
  const scale = picture ? zoom.scale(picture) : 1;
  const look = { turn: asTurn(row.turn), flipX: false, flipY: false };
  const loaded = (event: Event): void => {
    const img = event.currentTarget;
    if (img instanceof HTMLImageElement) cmp.measured(row.id, { width: img.naturalWidth, height: img.naturalHeight });
  };
  return (
    <img
      key={src}
      class={cx(
        "viewer__picture",
        !natural && "is-loading",
        scale > SHARP_ABOVE && "is-sharp",
        cmp.grey.value && "is-grey",
      )}
      style={
        natural && picture
          ? {
              width: `${natural.width / dpr()}px`,
              height: `${natural.height / dpr()}px`,
              transform: pictureTransform(look, scale, zoom.panNow(picture)),
            }
          : undefined
      }
      src={src}
      alt={row.name}
      draggable={false}
      onLoad={loaded}
      onError={() => pictureFailed(src)}
    />
  );
}

/** The zoom of a pane, as a percentage in its corner. */
function zoomText(id: number): string {
  const picture = cmp.pictureOf(id);
  return picture ? t("viewer.zoom.percent", { value: String(percentOf(cmp.zoomAt(id).scale(picture))) }) : "";
}

/** A file compared: its number and name, Take out, and its picture zoomed and moved. */
export function ComparePane({ id, index }: ComparePaneProps): JSX.Element {
  const row = cmp.rowOf(id);
  const measure = useStageSize(id);
  const pointer = usePointer(cmp.paneTarget(id));
  const name = row?.name ?? "";
  const isActive = cmp.active.value === index;
  return (
    <section class={cx("panel compare__pane", isActive && "is-active")} aria-label={name}>
      <div class="compare__head">
        <span class="compare__number">{formatNumber(index + 1)}</span>
        <span class="compare__name" title={name}>
          {name}
        </span>
        <Button
          size="sm"
          variant="plain"
          icon="close"
          iconOnly
          aria-label={t("comparePicked.takeOutOf", { name })}
          title={t("comparePicked.takeOut")}
          onClick={() => cmp.takeOut(id)}
        />
      </div>
      <div class="viewer__stage compare__stage">
        <div ref={measure} class={cx("viewer__frame", pointer.pans && "is-pannable")} {...pointer.handlers}>
          {row ? <PanePicture row={row} /> : <GridTile state="loading" height={PLAIN} />}
        </div>
        <span class="compare__zoom">{zoomText(id)}</span>
      </div>
    </section>
  );
}
