// The bar at the foot of a grid of files while something is picked (boards
// 41, 83, 112, 169): how many of how many; in the browse grid first Copy
// to…, Move to… and Move to the recycle bin (greyed with its reason while
// deleting is off). With files among it: Tags; Compare in the browse grid
// (board 220); Find similar with images among them (on Layout while the
// image model cannot run, board 221); Add to favourites; Add to a
// collection; in the browse grid Make a sequence, Add to a sequence… and
// Why isn't this a sequence? (boards 117, 127, 128), Group as one file and
// Ungroup (board 257); Mark as NSFW (board 232); Suggest tags while an image
// similarity model is in use, Describe now while a description model is, and
// Write metadata files…. Then Copy path, the screen's own buttons, Show in
// Explorer for one, and Clear, plain. One view for the browse grid, Find
// similar, Palette like and a look-alike group, handed the files picked.

import * as groups from "../filegroups";
import type { ComponentChildren, JSX } from "preact";
import * as act from "../actions";
import { titleWith } from "../commandtext";
import * as cmp from "../compare";
import type { FileRow } from "../api";
import * as describing from "../describing";
import * as meta from "../metafiles";
import { t } from "../i18n";
import * as picked from "../pickedfiles";
import { size } from "../selection";
import * as seq from "../sequences";
import * as s from "../state";
import * as suggesting from "../suggesting";
import { enabled, run } from "../commands";
import { transferTo } from "../transferto";
import { Button, SelectionBar } from "../ui";
import { PickerButton } from "./CollectionPicker";
import { filesLook } from "./nsfwLines";
import { similarOffer } from "./pictureLines";

export interface FileButtonsProps {
  /** The files picked, by ID. */
  files: readonly number[];
  /** The rows of those the screen has, to tell images from other files. */
  rows: readonly FileRow[];
  onFindSimilar: () => void;
  /** Make a sequence of the files picked, in the grid's order; only the browse grid gives it (board 117). */
  onMakeSequence?: (() => void) | undefined;
  /** Compare the files picked side by side (board 220); only the browse grid gives it. */
  onCompare?: (() => void) | undefined;
}

export interface CompareButtonProps {
  files: readonly number[];
  onCompare: () => void;
}

/** Compare (board 220): offered while 2 to 4 files are picked, greyed with its reason otherwise; its key in the tooltip. */
function CompareButton({ files, onCompare }: CompareButtonProps): JSX.Element {
  const off = cmp.offReason(files.length);
  return (
    <Button
      size="sm"
      disabled={off !== undefined}
      {...(off === undefined ? { title: titleWith(t("comparePicked.button"), "browser", "compare") } : { reason: off })}
      onClick={onCompare}
    >
      {t("comparePicked.button")}
    </Button>
  );
}

export interface SimilarButtonProps {
  files: readonly number[];
  rows: readonly FileRow[];
  onFindSimilar: () => void;
}

/** Find similar or Find images like these (board 25), by the images picked: none with no image; on Layout while the image model cannot run (board 221). */
function SimilarButton({ files, rows, onFindSimilar }: SimilarButtonProps): JSX.Element | null {
  const offer = similarOffer(files, rows);
  if (!offer) return null;
  return (
    <Button size="sm" onClick={onFindSimilar}>
      {offer.label}
    </Button>
  );
}

export interface GroupButtonsProps {
  files: readonly number[];
}

/** Group as one file from two files picked, greyed with its reason, and Ungroup when every one is in a group (board 257). */
function GroupButtons({ files }: GroupButtonsProps): JSX.Element {
  const off = groups.offReason(files);
  return (
    <>
      {files.length > 1 ? (
        <Button
          size="sm"
          icon="layers"
          {...(off === undefined ? {} : { disabled: true, reason: t(`group.off.${off}`) })}
          onClick={() => groups.ask(files)}
        >
          {t("group.make")}
        </Button>
      ) : null}
      {groups.canUngroup(files) ? (
        <Button size="sm" onClick={() => void groups.ungroup(files)}>
          {t("group.ungroup")}
        </Button>
      ) : null}
    </>
  );
}

export interface SequenceButtonsProps {
  files: readonly number[];
  onMakeSequence: () => void;
}

/** Make a sequence of {count} and Why isn't this a sequence? from two pictures, Add to a sequence… from one (boards 117, 127, 128). */
function SequenceButtons({ files, onMakeSequence }: SequenceButtonsProps): JSX.Element {
  const two = files.length >= 2;
  return (
    <>
      {two ? (
        <Button size="sm" onClick={onMakeSequence}>
          {t("action.makeSequenceOf", { count: files.length })}
        </Button>
      ) : null}
      <Button size="sm" onClick={() => seq.askAdd(files)}>
        {t("sequences.addTo.menu")}
      </Button>
      {two ? (
        <Button size="sm" onClick={() => seq.explain(files)}>
          {t("sequences.explain.menu")}
        </Button>
      ) : null}
    </>
  );
}

/** Mark as NSFW, or Unmark NSFW when every file picked is marked (board 232); greyed with its reason when only their folder is. */
function NsfwButton({ files, rows }: Pick<FileButtonsProps, "files" | "rows">): JSX.Element {
  const look = filesLook(rows);
  const label = look.label ?? t("nsfw.mark");
  return (
    <Button
      size="sm"
      {...(look.reason === undefined
        ? { title: titleWith(label, "browser", "nsfw") }
        : { disabled: true, reason: look.reason })}
      onClick={() => picked.toggleNsfw(files)}
    >
      {label}
    </Button>
  );
}

/** Tags, Find similar, Add to favourites (or take out, when every one is in), Add to a collection, Make a sequence of {count}, Suggest tags (boards 27, 91), Describe now (board 83) and Write metadata files… (board 118), as the menu offers them. */
function FileButtons({ files, rows, onFindSimilar, onMakeSequence, onCompare }: FileButtonsProps): JSX.Element {
  const every = picked.allFavourite(files);
  return (
    <>
      <Button size="sm" icon="tag" onClick={() => picked.editTags(files)}>
        {t("tags.title")}
      </Button>
      {onCompare ? <CompareButton files={files} onCompare={onCompare} /> : null}
      <SimilarButton files={files} rows={rows} onFindSimilar={onFindSimilar} />
      <Button size="sm" icon={every ? "heart-filled" : "heart"} onClick={() => picked.toggleFavourite(files)}>
        {every ? t("action.unfavourite") : t("action.favourite")}
      </Button>
      <PickerButton label={t("action.addToCollection")} files={() => files} />
      {onMakeSequence ? <SequenceButtons files={files} onMakeSequence={onMakeSequence} /> : null}
      {onMakeSequence ? <GroupButtons files={files} /> : null}
      <NsfwButton files={files} rows={rows} />
      {suggesting.offered() ? (
        <Button size="sm" onClick={() => void suggesting.suggestTags(files)}>
          {t("action.suggestTags")}
        </Button>
      ) : null}
      {describing.inUse() ? (
        <Button size="sm" onClick={() => picked.describeNow(files)}>
          {t("action.describeNow")}
        </Button>
      ) : null}
      <Button size="sm" onClick={() => meta.openFiles(files)}>
        {t("metafiles.menu")}
      </Button>
    </>
  );
}

/** Copy to…, Move to… and Move to the recycle bin of what the browse grid has picked (board 169), the bin greyed with its reason while deleting is off. In a collection it is the bin too: taking files out of it is the menu's and Delete's. */
function MoveButtons(): JSX.Element {
  const binOn = enabled("browser", "recycle");
  return (
    <>
      <Button size="sm" onClick={() => void transferTo("copy", act.selectedItems())}>
        {t("selection.copyTo")}
      </Button>
      <Button size="sm" onClick={() => void transferTo("move", act.selectedItems())}>
        {t("selection.moveTo")}
      </Button>
      <Button
        size="sm"
        variant={binOn ? "danger" : "quiet"}
        icon="trash"
        {...(binOn ? {} : { disabled: true, reason: t("dupes.copy.binOff") })}
        onClick={() => run("browser", "recycle")}
      >
        {t("action.recycle")}
      </Button>
    </>
  );
}

export interface FilesBarProps {
  /** How many of how many are picked. */
  summary: string;
  "aria-label": string;
  /** The files picked, by ID; the file buttons show while there is one. */
  files: readonly number[];
  /** The rows of the files picked the screen has, to tell images from other files. */
  rows: readonly FileRow[];
  onFindSimilar: () => void;
  /** Make a sequence, from two files picked; only the browse grid gives it. */
  onMakeSequence?: (() => void) | undefined;
  /** Compare the files picked (board 220); only the browse grid gives it. */
  onCompare?: (() => void) | undefined;
  /** Copy to…, Move to… and the bin first: only the browse grid, whose items they move (board 169). */
  moving?: boolean;
  /** Show in Explorer, while one item is picked; none leaves it out. */
  onReveal?: (() => void) | undefined;
  onCopyPath: () => void;
  onClear: () => void;
  /** The screen's own buttons, before Clear: the look-alikes' Take out. */
  children?: ComponentChildren;
}

/** The bar of the files picked on any screen of files: the same buttons in the same order everywhere, Clear last. */
export function FilesBar({
  summary,
  "aria-label": ariaLabel,
  files,
  rows,
  onFindSimilar,
  onMakeSequence,
  onCompare,
  onReveal,
  onCopyPath,
  onClear,
  moving = false,
  children,
}: FilesBarProps): JSX.Element {
  return (
    <SelectionBar moreLabel={t("selection.more")} summary={summary} aria-label={ariaLabel}>
      {moving ? <MoveButtons /> : null}
      {files.length > 0 ? (
        <FileButtons
          files={files}
          rows={rows}
          onFindSimilar={onFindSimilar}
          onMakeSequence={onMakeSequence}
          onCompare={onCompare}
        />
      ) : null}
      <Button size="sm" onClick={onCopyPath}>
        {t("action.copyPath")}
      </Button>
      {onReveal ? (
        <Button size="sm" onClick={onReveal}>
          {t("action.reveal")}
        </Button>
      ) : null}
      {children}
      <Button size="sm" variant="plain" onClick={onClear}>
        {t("selection.clear")}
      </Button>
    </SelectionBar>
  );
}

/** The browse grid's bar: how many of the folder's entries are selected and what can be done with them; nothing while nothing is selected. */
export function SelectionActions(): JSX.Element | null {
  const count = size(s.selection.value);
  if (count === 0) return null;
  const asked = act.similarAsked(act.selectedFiles());
  return (
    <FilesBar
      summary={t("selection.count", { count, total: act.count() })}
      aria-label={t("selection.label")}
      files={asked.files}
      rows={asked.rows}
      onFindSimilar={act.findSimilar}
      onMakeSequence={act.makeSequence}
      onCompare={() => run("browser", "compare")}
      onReveal={count === 1 ? act.reveal : undefined}
      onCopyPath={() => void act.copyPath()}
      onClear={act.clearSelection}
      moving
    />
  );
}
