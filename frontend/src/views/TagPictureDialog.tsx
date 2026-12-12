// "The picture of horse" (board 231): the picture with the square on it,
// shaded outside, how the tag will look in the panel and in the lists, the
// size, and where the picture comes from: the files with the tag, the rest
// of the library, or a file on disk. The state is tagpictureedit.ts, the
// square's arithmetic tagsquare.ts. The only markup written here is layout.

import type { JSX } from "preact";
import { useId, useRef } from "preact/hooks";
import type { FileRow } from "../api";
import { errorText, formatNumber, t } from "../i18n";
import { shownTagName } from "../shipped";
import { tagById } from "../tagging";
import { SHOWN_LARGE, SHOWN_SMALL } from "../tagpicture";
import * as edit from "../tagpictureedit";
import * as sq from "../tagsquare";
import {
  Button,
  Dialog,
  EmptyState,
  FaceBox,
  FaceCutout,
  Field,
  FORM_WIDTH,
  InlineError,
  Slider,
  Strip,
  turnedStyle,
  type FaceBoxMove,
} from "../ui";
import type { Size } from "../zoom";
import { NsfwHidden } from "./NsfwHidden";
import { RowPicture } from "./SequenceStrip";

/** The most the stage takes, a side, in CSS px. */
const STAGE = 440;
/** The height of a tile of the strip. */
const TILE = 64;

/** The picture, its size and the square, once all three are there. */
interface Placed {
  source: edit.Source;
  size: Size;
  square: sq.Square;
}

/** What is placed now; null while the picture or its size is on its way. */
function placedOf({ source, square }: edit.Edit): Placed | null {
  return source?.size && square ? { source, size: source.size, square } : null;
}

/** Where the square is and how large, in words. */
function squareText({ square, size }: Placed): string {
  return t("tagpic.square.at", {
    left: formatNumber(Math.round((100 * square.x) / size.width)),
    top: formatNumber(Math.round((100 * square.y) / size.height)),
    size: formatNumber(sq.percentOf(square, size)),
  });
}

/** What the pointer, the wheel and the keys do to the square; a drag keeps the point it took hold of. */
function useSquare(placed: Placed, scale: number, describedBy: string): FaceBoxMove {
  const from = useRef<{ x: number; y: number; square: sq.Square } | null>(null);
  const { square, size } = placed;
  return {
    value: Math.round((100 * (square.x + square.side / 2)) / size.width),
    valueText: squareText(placed),
    describedBy,
    onPointerDown: (event) => {
      if (event.button !== 0 || !(event.currentTarget instanceof HTMLElement)) return;
      event.currentTarget.setPointerCapture(event.pointerId);
      from.current = { x: event.clientX, y: event.clientY, square };
    },
    onPointerMove: (event) => {
      const start = from.current;
      if (!start) return;
      const by = { x: (event.clientX - start.x) / scale, y: (event.clientY - start.y) / scale };
      edit.place(sq.moved(start.square, by.x, by.y, size));
    },
    onPointerUp: () => void (from.current = null),
    onWheel: (event) => {
      event.preventDefault();
      if (event.deltaY !== 0) edit.place(sq.grown(square, event.deltaY < 0 ? 1 : -1, size));
    },
    onKeyDown: (event) => {
      const to = sq.keyed(square, event, size);
      if (!to) return;
      event.preventDefault();
      event.stopPropagation();
      edit.place(to);
    },
  };
}

export interface StageProps {
  placed: Placed;
  /** The id of the line that says how to move the square. */
  hint: string;
}

/** The picture as the owner turned it, fitted in the stage, the square on it and the rest shaded. */
function Stage({ placed, hint }: StageProps): JSX.Element {
  const { source, size, square } = placed;
  const scale = sq.stageScale(size, STAGE);
  const move = useSquare(placed, scale, hint);
  const at = sq.fractions(square, size);
  const width = size.width * scale;
  const height = size.height * scale;
  const side = `${square.side * scale}px`;
  const shade = { left: `${square.x * scale}px`, top: `${square.y * scale}px`, width: side, height: side };
  return (
    <div class="tag-picture__stage" style={{ width: `${width}px`, height: `${height}px` }}>
      <img
        src={source.src}
        alt={source.name}
        draggable={false}
        style={turnedStyle({ width, height, left: 0, top: 0 }, source.turn)}
        onError={edit.notDrawn}
      />
      <div class="tag-picture__shade" data-theme="graphite" style={shade} />
      <FaceBox x={at.x} y={at.y} width={at.w} height={at.h} active move={move} aria-label={t("tagpic.square")} />
    </div>
  );
}

export interface UnsizedProps {
  source: edit.Source | null;
  /** What the strip holds once it was read: nothing, or pictures to choose from. */
  strip: "none" | "some" | null;
}

/** What the strip holds, null while it is read the first time. */
function stripOf({ listed, files }: edit.Edit): UnsizedProps["strip"] {
  if (!listed) return null;
  return files.length > 0 ? "some" : "none";
}

/** In the stage's place until the picture is there: a file whose size is not known yet is drawn to learn it; a tag without files says so, and once the strip has pictures, to choose one. */
function Unsized({ source, strip }: UnsizedProps): JSX.Element {
  if (source) {
    const loaded = (event: Event): void => {
      const img = event.currentTarget;
      if (img instanceof HTMLImageElement) edit.measured({ width: img.naturalWidth, height: img.naturalHeight });
    };
    return (
      <div class="tag-picture__empty">
        <img class="tag-picture__measure" src={source.src} alt="" onLoad={loaded} onError={edit.notDrawn} />
      </div>
    );
  }
  return (
    <div class="tag-picture__empty">
      {strip === null ? null : (
        <EmptyState plain icon="image" title={t(strip === "none" ? "tagpic.noFiles.title" : "tagpic.pick.title")}>
          {strip === "none" ? <NsfwHidden /> : null}
          {t(strip === "none" ? "tagpic.noFiles" : "tagpic.pick")}
        </EmptyState>
      )}
    </div>
  );
}

export interface LookProps {
  name: string;
  placed: Placed;
  hint: string;
}

/** How the tag will look, in the panel and in the lists, and the size of the square. */
function Looks({ name, placed, hint }: LookProps): JSX.Element {
  const { source, size, square } = placed;
  const cut = (side: number) => ({ src: source.src, turn: source.turn, place: sq.placeIn(square, side, size) });
  const percent = sq.percentOf(square, size);
  const least = sq.leastPercent(size);
  return (
    <div class="tag-picture__side">
      <span class="tag-picture__head">{t("tagpic.looks")}</span>
      <div class="tag-picture__look">
        <FaceCutout size={SHOWN_LARGE} {...cut(SHOWN_LARGE)} />
        <span class="tag-picture__words">
          <strong>{name}</strong>
          <span class="hint">{t("tagpic.looks.large")}</span>
        </span>
      </div>
      <div class="tag-picture__look">
        <FaceCutout size={SHOWN_SMALL} shape="round" {...cut(SHOWN_SMALL)} />
        <span>{name}</span>
        <span class="hint">{t("tagpic.looks.small")}</span>
      </div>
      <Slider
        fill
        label={t("tagpic.size")}
        min={least}
        max={100}
        value={percent}
        valueText={t("tagpic.size.value", { size: formatNumber(percent) })}
        disabled={least >= 100}
        onChange={(to) => edit.place(sq.atPercent(square, to, size))}
      />
      <span id={hint} class="hint">
        {t("tagpic.hint")}
      </span>
    </div>
  );
}

export interface FilesProps {
  open: edit.Edit;
}

/** The files to choose from: the tag's, the most recent first, or what a search of the library found. */
function Files({ open }: FilesProps): JSX.Element {
  const { files, finding, listed, total, source } = open;
  const none = finding === null && listed && files.length === 0; // said above, in the picture's place
  const label = t(finding === null ? "tagpic.files" : "tagpic.library");
  const isCurrent = (row: FileRow): boolean => row.id === source?.file;
  return (
    <div class="tag-picture__files">
      {finding === null ? null : (
        <Field
          search
          aria-label={t("tagpic.library.find")}
          placeholder={t("tagpic.library.find")}
          spellcheck={false}
          value={finding}
          onChange={(text) => void edit.find(text)}
        />
      )}
      {none ? null : (
        <span class="tag-picture__head">
          {label} {total > 0 ? <span class="tag-picture__count">{formatNumber(total)}</span> : null}
        </span>
      )}
      {files.length > 0 ? (
        <Strip
          items={files}
          itemKey={(row) => row.id}
          itemName={(row) => row.name}
          isCurrent={isCurrent}
          renderTile={(row, current) => <RowPicture row={row} current={current} height={TILE} />}
          onShow={edit.take}
          aria-label={label}
        />
      ) : finding !== null && finding.trim() !== "" ? (
        <span class="hint">{t("tagpic.library.none")}</span>
      ) : null}
    </div>
  );
}

/** Where else the picture may come from: another file of the library, found here, or a file on disk. */
function Sources({ open }: FilesProps): JSX.Element {
  return (
    <div class="tag-picture__sources">
      <Button size="sm" icon="images" onClick={edit.toggleFinding}>
        {t(open.finding === null ? "tagpic.library.another" : "tagpic.library.back")}
      </Button>
      <Button size="sm" variant="plain" icon="folder" onClick={() => void edit.fromDisk()}>
        {t("tagpic.disk")}
      </Button>
    </div>
  );
}

/** The dialog while a tag is given a picture, or nothing. */
export function TagPictureDialog(): JSX.Element | null {
  const hint = useId();
  const open = edit.edit.value;
  const tag = open ? tagById(open.tag) : undefined;
  if (!open || !tag) return null;
  const name = shownTagName(tag);
  const placed = placedOf(open);
  const why = edit.failed.error.value;
  return (
    <Dialog
      title={t("tagpic.title", { name })}
      width={FORM_WIDTH}
      confirm={t("tagpic.use")}
      confirmDisabled={!placed}
      confirmReason={t("tagpic.use.off")}
      confirmBusy={open.saving}
      cancel={t("tagpic.cancel")}
      onConfirm={() => void edit.save()}
      onCancel={edit.close}
    >
      <div class="tag-picture">
        <div class="tag-picture__top">
          {placed ? <Stage placed={placed} hint={hint} /> : <Unsized source={open.source} strip={stripOf(open)} />}
          {placed ? <Looks name={name} placed={placed} hint={hint} /> : null}
        </div>
        <Files open={open} />
        <Sources open={open} />
        <InlineError>{why ? errorText(why) : null}</InlineError>
      </div>
    </Dialog>
  );
}
