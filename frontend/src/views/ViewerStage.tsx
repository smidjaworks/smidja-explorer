// The stage of the viewer (boards 3 and 35): the picture, zoomed, panned,
// turned and flipped, with previous and next over it, the line that says
// what the view changes, and the navigator; under it the strip of the
// sequence's steps when the file is one (board 117), then the strip of the
// files near this one.

import type { CSSProperties, JSX, RefObject } from "preact";
import { useLayoutEffect, useRef } from "preact/hooks";
import type { FileRow } from "../api";
import { t } from "../i18n";
import { failedPictures, fullUrl, pictureFailed, pictureUrl } from "../picture";
import * as si from "../standin";
import * as rows from "../rows";
import * as shellcalls from "../shellcalls";
import { asTurn, changes, pictureTransform } from "../transform";
import { Button, EmptyState, GridTile } from "../ui";
import { cx } from "../ui/cx";
import * as v from "../viewer";
import * as vz from "../viewzoom";
import { SHARP_ABOVE, type Size } from "../zoom";
import { plainTitle, tileType } from "./kind";
import { changesText, tileTurn } from "./look";
import { FaceLayer } from "./FaceLayer";
import { Navigator } from "./Navigator";
import { SequenceStrip } from "./SequenceStrip";
import { usePointer } from "./stagePointer";
import type { OpenViewerProps } from "./Viewer";

const STRIP = 72; // height of a tile of the strip
const PLAIN = 240; // height of the tile that stands for a file without a picture

export interface PictureProps {
  row: FileRow | undefined;
}

export interface NoPreviewProps {
  row: FileRow;
}

export interface ImageProps {
  row: FileRow;
  src: string;
}

export interface StripProps {
  /** The place in the folder of the file shown. */
  index: number;
}

export interface StripTileProps {
  index: number;
  current: boolean;
}

/** Where the picture is drawn and how large: its own size in CSS pixels, then the one transform. */
function placed(natural: Size, picture: Size): CSSProperties {
  const dpr = vz.dpr();
  return {
    width: `${natural.width / dpr}px`,
    height: `${natural.height / dpr}px`,
    transform: pictureTransform(v.look(), vz.scale(picture), vz.panNow(picture)),
  };
}

/** The original, drawn once its size is known. */
function Image({ row, src }: ImageProps): JSX.Element {
  const natural = v.natural.value;
  const picture = v.picture();
  const loaded = (event: Event): void => {
    const img = event.currentTarget;
    if (img instanceof HTMLImageElement) v.measured({ width: img.naturalWidth, height: img.naturalHeight });
  };
  const sharp = picture !== null && vz.scale(picture) > SHARP_ABOVE;
  return (
    <img
      key={src}
      class={cx("viewer__picture", !natural && "is-loading", sharp && "is-sharp", v.grey.value && "is-grey")}
      style={natural && picture ? placed(natural, picture) : undefined}
      src={src}
      alt={row.name}
      draggable={false}
      onLoad={loaded}
      onError={() => pictureFailed(src)}
    />
  );
}

/** A file of its format that carries no embedded preview, in its format's words, with Open with the default program (board 81, rule 6). */
function NoPreview({ row }: NoPreviewProps): JSX.Element {
  const known = v.standIn.value;
  const adapter = known?.file === row.id ? known.shown.adapter : "";
  return (
    <EmptyState
      plain
      icon="file"
      title={t("standin.none.title")}
      action={t("viewer.openExternal")}
      onAction={() => void shellcalls.openFile(row.id)}
    >
      {si.noPreviewText(adapter)}
    </EmptyState>
  );
}

/** The file itself: its picture, its type when it has none or the picture failed, or why a file has no embedded preview. */
function Picture({ row }: PictureProps): JSX.Element {
  if (!row) return <GridTile state="loading" height={PLAIN} />;
  if (si.hasNoPreview(row)) return <NoPreview row={row} />;
  const src = fullUrl(row, failedPictures.value);
  if (src === undefined) return <GridTile kind={tileType(row)} height={PLAIN} name={row.name} />;
  return <Image row={row} src={src} />;
}

/** "Turned 90° right · Flipped left to right", with Reset; nothing while the picture is drawn as the file is. */
function Changes(): JSX.Element | null {
  const made = changes(v.look());
  if (made.length === 0) return null;
  return (
    <div class="viewer__changes">
      <span>{changesText(made)}</span>
      <Button size="xs" onClick={v.resetLook}>
        {t("viewer.reset")}
      </Button>
    </div>
  );
}

/** The tile of a file of the strip: its thumbnail, turned as kept, its type, or a placeholder until its row is here. */
function StripPicture({ index, current }: StripTileProps): JSX.Element {
  const id = v.ids()[index];
  const r = id === undefined ? undefined : v.row(id);
  if (!r) return <GridTile state="loading" height={STRIP} />;
  const state = current ? "selected" : "default";
  const src = si.hasNoPreview(r) ? undefined : pictureUrl(r, failedPictures.value);
  if (src === undefined) return <GridTile kind={tileType(r)} state={state} height={STRIP} title={plainTitle(r)} />;
  return (
    <GridTile
      src={src}
      state={state}
      height={STRIP}
      title={r.name}
      onPictureError={() => pictureFailed(src)}
      {...tileTurn(asTurn(r.turn))}
    />
  );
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
  const { from, to } = v.stripAround(index, v.ids().length);
  const positions = Array.from({ length: to - from + 1 }, (_, i) => from + i);
  return (
    <div class="panel viewer__strip" role="group" aria-label={t("viewer.strip.label")}>
      {positions.map((p) => (
        <StripTile key={p} index={p} current={p === index} />
      ))}
    </div>
  );
}

/** Keeps the size of the stage known to the zoom. */
function useStageSize(): RefObject<HTMLDivElement | null> {
  const box = useRef<HTMLDivElement>(null);
  useLayoutEffect(() => {
    const el = box.current!;
    const measure = (): void => vz.measuredStage({ width: el.clientWidth, height: el.clientHeight });
    measure();
    const watch = new ResizeObserver(measure);
    watch.observe(el);
    return () => watch.disconnect();
  }, []);
  return box;
}

/** The picture under previous and next, the line of changes and the navigator, over the strip. */
export function ViewerStage({ id, index }: OpenViewerProps): JSX.Element {
  void rows.rowsVersion.value; // rows arrive after the viewer opens
  const last = v.ids().length - 1;
  const row = v.row(id);
  const measure = useStageSize();
  const pointer = usePointer();
  return (
    <div class="viewer__left">
      <div class="panel viewer__stage">
        <div ref={measure} class={cx("viewer__frame", pointer.pans && "is-pannable")} {...pointer.handlers}>
          <Picture row={row} />
          {v.list.value.from === undefined || v.list.value.from === "faces" ? <FaceLayer id={id} /> : null}
        </div>
        <div class="viewer__step viewer__step--previous">
          <Button
            shape="round"
            icon="chevron-left"
            iconOnly
            aria-label={t("viewer.previous")}
            disabled={index <= 0}
            onClick={() => v.step(-1)}
          />
        </div>
        <div class="viewer__step viewer__step--next">
          <Button
            shape="round"
            icon="chevron-right"
            iconOnly
            aria-label={t("viewer.next")}
            disabled={index >= last}
            onClick={() => v.step(1)}
          />
        </div>
        <Changes />
        {row ? <Navigator row={row} /> : null}
      </div>
      <SequenceStrip id={id} />
      {v.filming() ? null : <Strip index={index} />}
    </div>
  );
}
