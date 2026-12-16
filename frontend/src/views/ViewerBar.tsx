// The bar of the viewer (boards 3, 35, 41 and 79): back to the folder, which
// file this is, the zoom, the turn and flips, grey and full screen, the
// heart of favourites and "Add to a collection", Find similar and Like this
// palette after it.

import type { JSX } from "preact";
import * as coll from "../collections";
import { labelOf, titleOf, titleWith } from "../commandtext";
import { formatNumber, t } from "../i18n";
import * as palettes from "../palettes";
import { allowDelete } from "../settings";
import * as s from "../state";
import * as rows from "../rows";
import * as filtering from "../filtering";
import * as shellcalls from "../shellcalls";
import { Button, SegmentedControl, Status, Switch, type IconName, type SegmentOption } from "../ui";
import * as v from "../viewer";
import * as vz from "../viewzoom";
import { isVideo } from "../videos";
import type { ZoomMode } from "../zoom";
import { PickerButton } from "./CollectionPicker";
import { nameOf } from "./Collections";
import type { OpenViewerProps } from "./Viewer";
import { ZoomField } from "./ZoomField";

export interface FindButtonProps {
  id: number;
}

/** Find similar on the file shown (board 25); on Layout while the image model cannot run (board 221). */
function FindButton(): JSX.Element {
  return (
    <Button title={titleOf("viewer", "similar")} onClick={v.findSimilar}>
      {t("action.findSimilar")}
    </Button>
  );
}

/** Like this palette, right after Find similar (board 79); for images only, disabled until the colours are read. */
function LikeButton({ id }: FindButtonProps): JSX.Element | null {
  if (v.row(id)?.kind !== "image") return null;
  const now = palettes.shown.value;
  const ready = now?.file === id && now.palette?.made === true && now.palette.swatches.length > 0;
  return (
    <Button
      icon="palette"
      disabled={!ready}
      reason={t("palette.like.off")}
      title={titleWith(t("palette.like.title"), "viewer", "palette")}
      onClick={v.likePalette}
    >
      {t("action.likePalette")}
    </Button>
  );
}

/** Fit, Fill and 100%, each with its key in its tooltip (board 222). */
function zoomOptions(): SegmentOption<ZoomMode>[] {
  return (["fit", "fill", "full"] as const).map((value) => ({
    value,
    label: labelOf("viewer", value),
    title: titleOf("viewer", value),
  }));
}

/** Fit, Fill or 100%; a custom zoom chooses none of them. */
function choose(mode: ZoomMode): void {
  if (mode !== "custom") vz.setMode(mode);
}

/** The size of the picture: Fit, Fill, 100%, and − and + round the field that says and takes the zoom. */
function ZoomTools(): JSX.Element {
  return (
    <div class="viewer__group">
      <SegmentedControl
        aria-label={t("viewer.zoom.label")}
        options={zoomOptions()}
        value={vz.mode.value}
        onChange={choose}
      />
      <Tool icon="zoom-out" command="zoomOut" />
      <ZoomField />
      <Tool icon="zoom-in" command="zoomIn" />
    </div>
  );
}

export interface ToolProps {
  icon: IconName;
  command: v.ViewerCommand;
  /** What it does, when not the command's label. */
  label?: string;
}

/** An icon button that runs a command of the viewer; the tooltip adds the command's key. */
export function Tool({ icon, command, label = labelOf("viewer", command) }: ToolProps): JSX.Element {
  return (
    <Button
      variant="plain"
      icon={icon}
      iconOnly
      aria-label={label}
      title={titleWith(label, "viewer", command)}
      onClick={() => v.run(command)}
    />
  );
}

/** The turns and the flips. */
function LookTools(): JSX.Element {
  return (
    <div class="viewer__group">
      <Tool icon="rotate-left" command="turnLeft" />
      <Tool icon="rotate-right" command="turnRight" />
      <Tool icon="flip-horizontal" command="flipX" />
      <Tool icon="flip-vertical" command="flipY" />
    </div>
  );
}

export interface FavouriteToggleProps {
  id: number;
}

/** The heart: one toggle, outlined while the file is out of favourites, filled and pressed while it is in (board 41). */
export function FavouriteToggle({ id }: FavouriteToggleProps): JSX.Element {
  const on = coll.favourites.value.has(id);
  return (
    <Button
      variant="plain"
      icon={on ? "heart-filled" : "heart"}
      pressed={on}
      title={titleWith(t(on ? "favourite.remove" : "favourite.add"), "viewer", "favourite")}
      onClick={v.toggleFavourite}
    >
      {t("favourite.label")}
    </Button>
  );
}

/** "12 of 38", or "12 of 38 in hatsune miku" for a list with a name of its own (board 57). */
export function positionText(index: number): string {
  const position = { index: formatNumber(index + 1), total: formatNumber(v.ids().length) };
  const name = v.list.value.name ?? "";
  return name === "" ? t("viewer.position", position) : t("viewer.position.in", { ...position, list: name });
}

/** The name of the screen a look-only viewer goes back to: the open folder's for a file its folder does not show. */
export const fromName = (from: v.ViewerFrom): string =>
  from === "folder" ? (s.location.value?.dir.name ?? "") : t(`viewer.from.${from}`);

/** The bar over the stage: the full viewer's, or the look-only one's. */
export function ViewerBar({ id, index }: OpenViewerProps): JSX.Element {
  void rows.rowsVersion.value; // the name comes with the row
  const from = v.list.value.from;
  return from === undefined ? <FullBar id={id} index={index} /> : <LookBar id={id} index={index} from={from} />;
}

export interface LookBarProps extends OpenViewerProps {
  from: v.ViewerFrom;
}

/** The look-only viewer's bar (board 57): back to its screen, which file of the list, Look only, the view's tools, Show in Explorer and Open in its folder. */
function LookBar({ id, index, from }: LookBarProps): JSX.Element {
  const screen = fromName(from);
  const drawn = !isVideoShown(id);
  return (
    <div class="panel viewer__bar">
      <Button
        icon="chevron-left"
        title={titleWith(t("viewer.back", { name: screen }), "viewer", "back")}
        onClick={v.close}
      >
        {screen}
      </Button>
      <span class="viewer__name">{v.row(id)?.name}</span>
      <span class="viewer__position">{positionText(index)}</span>
      <Status icon="eye" {...(from === "review" ? { detail: t("viewer.look.review") } : {})}>
        {t("viewer.look")}
      </Status>
      <div class="viewer__tools">
        {drawn ? (
          <>
            <ZoomTools />
            <span class="viewer__rule" />
            <LookTools />
            <span class="viewer__rule" />
          </>
        ) : null}
        <Button variant="quiet" onClick={() => void shellcalls.revealFile(id)}>
          {t("action.reveal")}
        </Button>
        {from === "folder" ? null : (
          <Button variant="quiet" icon="folder" onClick={v.openInFolder}>
            {t("viewer.openInFolder")}
          </Button>
        )}
      </div>
    </div>
  );
}

/** What the viewer does to a picture is not offered on a video (board 254). */
function isVideoShown(id: number): boolean {
  const row = v.row(id);
  return row !== undefined && isVideo(row);
}

/** The zoom, the turns, the flips and the grey of the full viewer's bar. */
function PictureTools(): JSX.Element {
  return (
    <>
      <ZoomTools />
      <span class="viewer__rule" />
      <LookTools />
      <Switch
        label={t("viewer.grey")}
        title={titleOf("viewer", "grey")}
        checked={v.grey.value}
        onChange={(on) => (v.grey.value = on)}
      />
      <span class="viewer__rule" />
    </>
  );
}

/** The full viewer's bar. */
function FullBar({ id, index }: OpenViewerProps): JSX.Element {
  const shown = coll.shown();
  const drawn = !isVideoShown(id);
  const folder = shown ? nameOf(shown) : (s.location.value?.dir.name ?? "");
  return (
    <div class="panel viewer__bar">
      <Button
        icon="chevron-left"
        title={titleWith(t("viewer.back", { name: folder }), "viewer", "back")}
        onClick={v.close}
      >
        {folder}
      </Button>
      <span class="viewer__name">{v.row(id)?.name}</span>
      <span class="viewer__position">{positionText(index)}</span>
      <div class="viewer__tools">
        <FavouriteToggle id={id} />
        <PickerButton label={t("action.addToCollection")} files={() => [id]} size="md" variant="plain" />
        <span class="viewer__rule" />
        {drawn ? <PictureTools /> : null}
        <Tool icon="full-screen" command="fullScreen" />
        {drawn ? <FindButton /> : null}
        <LikeButton id={id} />
        <Button onClick={() => void shellcalls.revealFile(id)}>{t("action.reveal")}</Button>
        <DeleteButton />
      </div>
    </div>
  );
}

/** Move to the recycle bin, greyed with "Switched off in Settings" while deleting is off (board 129), as Duplicates' bin; in a collection, Remove from this collection, which needs no switch: named as the browser's commands name them. */
function DeleteButton(): JSX.Element {
  const inCollection = filtering.filter.value.collection !== 0;
  const off = !allowDelete() && !inCollection;
  const label = t(inCollection ? "action.removeFromCollection" : "action.recycle");
  return (
    <Button
      disabled={off}
      {...(off ? { reason: t("dupes.copy.binOff") } : { title: titleWith(label, "viewer", "delete") })}
      onClick={v.askDelete}
    >
      {label}
    </Button>
  );
}
