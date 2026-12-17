// The stage of the viewer (boards 3 and 35): the picture, zoomed, panned,
// turned and flipped, with previous and next over it, the line that says
// what the view changes, and the navigator; under it the strip of the
// sequence's steps when the file is one (board 117), then the strip of the
// files near this one.

import type { CSSProperties, JSX, RefObject } from "preact";
import { useEffect, useLayoutEffect, useRef } from "preact/hooks";
import type * as api from "../api";
import type { FileRow } from "../api";
import { t } from "../i18n";
import { titleWith } from "../commandtext";
import { allOn, byId, nameById } from "../extensionlist";
import { openPage } from "../extensionsview";
import { failedFullUrl, failedPictures, fullUrl, pictureFailed } from "../picture";
import * as pf from "../picturefailure";
import * as si from "../standin";
import * as rows from "../rows";
import * as shellcalls from "../shellcalls";
import { changes, pictureTransform } from "../transform";
import { isVideo } from "../videos";
import { Button, EmptyState, GridTile, letGo, menuPointOf, Strip } from "../ui";
import { cx } from "../ui/cx";
import * as v from "../viewer";
import * as vz from "../viewzoom";
import { SHARP_ABOVE, type Size } from "../zoom";
import { extension, tileType } from "./kind";
import { changesText } from "./look";
import { FaceLayer } from "./FaceLayer";
import { Navigator } from "./Navigator";
import { RowPicture, SequenceStrip } from "./SequenceStrip";
import { usePointer } from "./stagePointer";
import type { OpenViewerProps } from "./Viewer";
import { ViewerMenu } from "./ViewerMenu";
import { VideoStage } from "./ViewerVideo";
import { watchSize } from "../ui/watchSize";

const STRIP = 72; // height of a tile of the strip
const PLAIN = 240; // height of the tile that stands for a file without a picture

export interface PictureProps {
  row: FileRow | undefined;
}

export interface NoPreviewProps {
  row: FileRow;
}

export interface FailedPictureProps {
  row: FileRow;
  /** The address that failed, asked for again by Try again. */
  url: string;
}

export interface ImageProps {
  row: FileRow;
  src: string;
}

export interface FolderStripProps {
  /** The place in the folder of the file shown. */
  index: number;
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

export interface UndrawnProps {
  row: FileRow;
  why: si.Undrawn;
}

/** A file the extension that draws its format has no picture of (board 249): not reached yet, none in it, or not readable; while the extension is off, the way to its page. */
function Undrawn({ row, why }: UndrawnProps): JSX.Element {
  const e = byId(row.drawnBy);
  const off = why === "waiting" && e !== undefined && !(e.on && allOn.value);
  const name = nameById(row.drawnBy);
  const act = off
    ? { action: t("standin.undrawn.openPage"), onAction: () => openPage(row.drawnBy) }
    : { action: t("viewer.openExternal"), onAction: () => void shellcalls.openFile(row.id) };
  return (
    <EmptyState plain icon="file" title={t(`standin.undrawn.${why}.title`)} {...act}>
      {t(off ? "standin.undrawn.off" : `standin.undrawn.${why}`, { name })}
    </EmptyState>
  );
}

/** The type of a file as the words of a failure write it: ".jpg", or the tile's type for a name without an extension. */
const typeOf = (row: FileRow): string => {
  const ext = extension(row.name);
  return ext === "" ? tileType(row) : `.${ext.toLowerCase()}`;
};

/** The title and words of a picture that failed, by why; the unknown's title while Go has not said. */
function failureText(row: FileRow, why: api.PictureFailure | undefined): { title: string; body?: string } {
  if (why === undefined) return { title: t("viewer.failed.unknown.title") };
  const type = typeOf(row);
  if (why === "damaged") return { title: t("viewer.failed.damaged.title"), body: t("viewer.failed.damaged", { type }) };
  if (why === "format") return { title: t("viewer.failed.format.title", { type }), body: t("viewer.failed.format") };
  return { title: t(`viewer.failed.${why}.title`), body: t(`viewer.failed.${why}`) };
}

/** An image whose full picture failed (board 181): why, asked of Go once, with Try again for a file gone or unreadable, else Open with the default program. */
export function FailedPicture({ row, url }: FailedPictureProps): JSX.Element {
  useEffect(() => void pf.ask(row.id), [row.id, url]);
  const why = pf.reasonOf(row.id);
  const text = failureText(row, why);
  const again = pf.retries(why);
  const action =
    why === undefined
      ? {}
      : {
          action: t(again ? "done.tryAgain" : "viewer.openExternal"),
          onAction: () => (again ? pf.tryAgain(row.id, url) : void shellcalls.openFile(row.id)),
        };
  return (
    <EmptyState plain icon="image" title={text.title} {...action}>
      {text.body}
    </EmptyState>
  );
}

/** The file itself: a video played, its picture, why the picture failed, its type when it has none, or why a file has no embedded preview. */
function Picture({ row }: PictureProps): JSX.Element {
  if (!row) return <GridTile state="loading" height={PLAIN} />;
  if (isVideo(row)) return <VideoStage row={row} />;
  const undrawn = si.undrawnOf(row);
  if (undrawn) return <Undrawn row={row} why={undrawn} />;
  if (si.hasNoPreview(row)) return <NoPreview row={row} />;
  const failed = failedFullUrl(row, failedPictures.value);
  if (failed !== undefined) return <FailedPicture row={row} url={failed} />;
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

/** One file of the strip: its thumbnail, turned as kept, or its type; a placeholder until its row is here. */
function stripTile(index: number, current: boolean): JSX.Element {
  const id = v.ids()[index];
  const r = id === undefined ? undefined : v.row(id);
  return r ? <RowPicture row={r} current={current} height={STRIP} /> : <GridTile state="loading" height={STRIP} />;
}

/** The name of the file at a place of the folder, once its row is here. */
function nameAt(index: number): string | undefined {
  const id = v.ids()[index];
  return id === undefined ? undefined : v.row(id)?.name;
}

/** The files near the one shown, in the folder's order; a click, or Left and Right on a tile, shows one. */
function FolderStrip({ index }: FolderStripProps): JSX.Element {
  const { from, to } = v.stripAround(index, v.ids().length);
  const positions = Array.from({ length: to - from + 1 }, (_, i) => from + i);
  return (
    <div class="panel viewer__strip">
      <Strip
        items={positions}
        itemKey={(p) => p}
        itemName={nameAt}
        isCurrent={(p) => p === index}
        renderTile={stripTile}
        onShow={(p) => v.goTo(p)}
        centred
        aria-label={t("viewer.strip.label")}
      />
    </div>
  );
}

/** Keeps the size of the stage known to the zoom. */
function useStageSize(): RefObject<HTMLDivElement | null> {
  const box = useRef<HTMLDivElement>(null);
  useLayoutEffect(() => {
    const el = box.current!;
    const measure = (): void => vz.measuredStage({ width: el.clientWidth, height: el.clientHeight });
    return watchSize(el, measure);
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
  const onContextMenu = (event: MouseEvent): void => {
    event.preventDefault();
    v.openMenu(id, menuPointOf(event));
  };
  return (
    <div class="viewer__left">
      <div class="panel viewer__stage">
        <div
          ref={measure}
          class={cx("viewer__frame", pointer.pans && "is-pannable")}
          {...pointer.handlers}
          onContextMenu={onContextMenu}
        >
          <Picture row={row} />
          {v.list.value.from === undefined || v.list.value.from === "faces" ? <FaceLayer id={id} /> : null}
        </div>
        <div class="viewer__step viewer__step--previous" onPointerUp={letGo}>
          <Button
            shape="round"
            icon="chevron-left"
            iconOnly
            aria-label={t("viewer.previous")}
            title={titleWith(t("viewer.previous"), "viewer", "previous")}
            disabled={index <= 0}
            onClick={() => v.step(-1)}
          />
        </div>
        <div class="viewer__step viewer__step--next" onPointerUp={letGo}>
          <Button
            shape="round"
            icon="chevron-right"
            iconOnly
            aria-label={t("viewer.next")}
            title={titleWith(t("viewer.next"), "viewer", "next")}
            disabled={index >= last}
            onClick={() => v.step(1)}
          />
        </div>
        {row && isVideo(row) ? null : <Changes />}
        {row ? <Navigator row={row} /> : null}
        <ViewerMenu />
      </div>
      <SequenceStrip id={id} />
      {v.filming() ? null : <FolderStrip index={index} />}
    </div>
  );
}
